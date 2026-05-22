package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	amqp091 "github.com/rabbitmq/amqp091-go"
	monitoringv1 "github.com/utp-pi/monitoring/packages/proto/gen/go/monitoring/v1"
	"github.com/utp-pi/monitoring/packages/shared/rabbitmq"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"google.golang.org/protobuf/proto"
)

func getenv(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}

func getenvBool(key string, fallback bool) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if v == "" {
		return fallback
	}
	switch v {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

func getenvFloat(key string, fallback float64) float64 {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	x, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return fallback
	}
	return x
}

func getenvIntSeconds(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	x, err := strconv.Atoi(v)
	if err != nil || x < 1 {
		return fallback
	}
	return x
}

func dialRabbitWithRetry(log *slog.Logger, uri string, maxWait time.Duration) (*amqp091.Connection, error) {
	deadline := time.Now().Add(maxWait)
	var lastErr error
	backoff := time.Second
	for {
		conn, err := amqp091.Dial(uri)
		if err == nil {
			return conn, nil
		}
		lastErr = err
		log.Warn("rabbitmq dial retry", "err", err, "next_retry_in", backoff.String())
		if time.Now().After(deadline) {
			break
		}
		time.Sleep(backoff)
		if backoff < 5*time.Second {
			backoff *= 2
		}
		if backoff > 5*time.Second {
			backoff = 5 * time.Second
		}
	}
	return nil, fmt.Errorf("rabbitmq dial timeout after %s: %w", maxWait, lastErr)
}

func mongoConnectWithRetry(log *slog.Logger, uri string, maxWait time.Duration) (*mongo.Client, error) {
	deadline := time.Now().Add(maxWait)
	var lastErr error
	backoff := time.Second
	for {
		ttl := time.Until(deadline)
		if ttl <= 0 {
			break
		}
		connectTO := 30 * time.Second
		if ttl < connectTO {
			connectTO = ttl
		}
		ctx, cancel := context.WithTimeout(context.Background(), connectTO)
		cli, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
		cancel()
		if err != nil {
			lastErr = err
			log.Warn("mongo connect retry", "err", err, "next_retry_in", backoff.String())
		} else {
			pingTO := ttl
			if pingTO > 15*time.Second {
				pingTO = 15 * time.Second
			}
			pCtx, pcancel := context.WithTimeout(context.Background(), pingTO)
			pingErr := cli.Ping(pCtx, nil)
			pcancel()
			if pingErr == nil {
				return cli, nil
			}
			lastErr = pingErr
			log.Warn("mongo ping retry", "err", pingErr, "next_retry_in", backoff.String())
			_ = cli.Disconnect(context.Background())
		}
		sleep := backoff
		if rem := time.Until(deadline); rem < sleep {
			sleep = rem
		}
		if sleep > 0 {
			time.Sleep(sleep)
		}
		if backoff < 5*time.Second {
			backoff *= 2
		}
		if backoff > 5*time.Second {
			backoff = 5 * time.Second
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("timed out waiting for mongo")
	}
	return nil, fmt.Errorf("mongo connect timeout after %s: %w", maxWait, lastErr)
}

func heuristic(am *monitoringv1.AgentMetricsCollected, cpuWarn, memWarn, netWarn float64) (score float64, alert bool) {
	cpu := am.GetCpuUsage()
	mem := am.GetMemoryUsage()
	net := am.GetNetworkUsage()
	if cpu >= cpuWarn {
		score += 0.4
		alert = true
	}
	if mem >= memWarn {
		score += 0.35
		alert = true
	}
	if netWarn > 0 && net >= netWarn {
		score += 0.35
		alert = true
	}
	return score, alert
}

type ollamaGenerateReq struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type ollamaGenerateResp struct {
	Response string `json:"response"`
}

func summarizeWithOllama(ctx context.Context, client *http.Client, baseURL, model, prompt string) (string, error) {
	p := strings.TrimRight(baseURL, "/") + "/api/generate"
	body, err := json.Marshal(ollamaGenerateReq{Model: model, Prompt: prompt, Stream: false})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 256<<10))
	if err != nil {
		return "", err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", fmt.Errorf("ollama status %s: %s", res.Status, truncate(string(raw), 200))
	}
	var out ollamaGenerateResp
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.Response), nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func persistInsight(ctx context.Context, coll *mongo.Collection, ev *monitoringv1.Event, am *monitoringv1.AgentMetricsCollected,
	cpuWarn, memWarn, netWarn float64, llmModel, summary string,
) error {
	score, alert := heuristic(am, cpuWarn, memWarn, netWarn)

	doc := bson.M{
		"agent_id":          am.AgentId,
		"cpu_percent":       am.CpuUsage,
		"memory_usage":      am.MemoryUsage,
		"net_mbps_est":      am.NetworkUsage,
		"heuristic_score":   score,
		"heuristic_alert":   alert,
		"heuristic_limits": bson.M{"cpu_warn": cpuWarn, "memory_warn": memWarn, "network_warn_mbps": netWarn},
		"llm_model":         llmModel,
		"llm_summary":       summary,
		"persisted_at":      time.Now().UTC(),
	}
	if cid := strings.TrimSpace(ev.GetCorrelationId()); cid != "" {
		doc["correlation_id"] = cid
	}
	if ts := am.GetTimestamp(); ts != nil {
		doc["sample_at"] = ts.AsTime().UTC()
	}

	insertCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := coll.InsertOne(insertCtx, doc)
	return err
}

func main() {
	amqpURI := getenv("AMQP_URI", "")
	mongoURI := getenv("MONGO_URI", "")
	queue := getenv("ANALYSIS_QUEUE", "worker.analysis.v1")
	dbName := getenv("MONGO_DB", "monitoring")
	collName := getenv("MONGO_ANALYSIS_COLL", "metric_insights")

	cpuWarn := getenvFloat("ANALYSIS_CPU_WARN", 85)
	memWarn := getenvFloat("ANALYSIS_MEMORY_WARN", 90)
	netWarn := getenvFloat("ANALYSIS_NETWORK_WARN_MBPS", 500)

	ollamaURL := getenv("OLLAMA_BASE_URL", "")
	ollamaModel := getenv("OLLAMA_MODEL", "llama3.2:latest")
	llmTimeout := time.Duration(getenvIntSeconds("OLLAMA_HTTP_TIMEOUT_SEC", 25)) * time.Second

	llmOn := getenvBool("LLM_ENABLED", false)

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	httpClient := &http.Client{
		Timeout: llmTimeout + time.Second,
	}

	if llmOn && ollamaURL == "" {
		log.Warn("LLM_ENABLED but OLLAMA_BASE_URL empty; LLM calls disabled")
		llmOn = false
	}
	if llmOn {
		log.Info("llm enabled", "model", ollamaModel, "endpoint", strings.TrimRight(ollamaURL, "/")+"/api/generate")
	} else {
		log.Info("llm disabled; heuristic-only insights")
	}

	if amqpURI == "" || mongoURI == "" {
		log.Error("missing AMQP_URI or MONGO_URI")
		os.Exit(1)
	}

	mclient, err := mongoConnectWithRetry(log, mongoURI, 2*time.Minute)
	if err != nil {
		log.Error("mongo connect", "err", err)
		os.Exit(1)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = mclient.Disconnect(ctx)
	}()

	coll := mclient.Database(dbName).Collection(collName)

	conn, err := dialRabbitWithRetry(log, amqpURI, 2*time.Minute)
	if err != nil {
		log.Error("rabbit dial", "err", err)
		os.Exit(1)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Error("rabbit channel", "err", err)
		os.Exit(1)
	}
	defer ch.Close()

	if err := ch.ExchangeDeclare(
		rabbitmq.ExchangeName,
		amqp091.ExchangeTopic,
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		log.Error("exchange declare", "err", err)
		os.Exit(1)
	}

	if _, err := ch.QueueDeclare(
		queue,
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		log.Error("queue declare", "err", err)
		os.Exit(1)
	}

	if err := ch.QueueBind(
		queue,
		rabbitmq.RoutingMetrics,
		rabbitmq.ExchangeName,
		false,
		nil,
	); err != nil {
		log.Error("queue bind", "err", err)
		os.Exit(1)
	}

	if err := ch.Qos(16, 0, false); err != nil {
		log.Error("qos", "err", err)
		os.Exit(1)
	}

	msgs, err := ch.Consume(queue, "", false, false, false, false, nil)
	if err != nil {
		log.Error("consume", "err", err)
		os.Exit(1)
	}

	log.Info(
		"analysis ready",
		"queue", queue,
		"routing", rabbitmq.RoutingMetrics,
		"mongo_coll", dbName+"."+collName,
		"rabbitmq.exchange", rabbitmq.ExchangeName,
	)

	baseCtx := context.Background()
	for delivery := range msgs {
		ev := monitoringv1.Event{}
		if err := proto.Unmarshal(delivery.Body, &ev); err != nil {
			log.Error("unmarshal protobuf", "err", err)
			_ = delivery.Nack(false, false)
			continue
		}
		am := ev.GetAgentMetricsCollected()
		if delivery.RoutingKey != rabbitmq.RoutingMetrics || am == nil {
			log.Warn("drop unexpected envelope", "rk", delivery.RoutingKey)
			_ = delivery.Nack(false, false)
			continue
		}

		llmModelUsed := ""
		summary := ""
		if llmOn {
			prompt := fmt.Sprintf(
				"Responde em português numa única frase curta (máx. 40 palavras). "+
					"É operador de NOC. Agente %q: CPU %.1f%%, memória %.1f%%, rede estimada %.3f Mbps. "+
					"Indica se parece normal ou suspeito e porquê.",
				am.GetAgentId(), am.GetCpuUsage(), am.GetMemoryUsage(), am.GetNetworkUsage(),
			)
			llmCtx, cancel := context.WithTimeout(baseCtx, llmTimeout)
			s, err := summarizeWithOllama(llmCtx, httpClient, ollamaURL, ollamaModel, prompt)
			cancel()
			if err != nil {
				log.Warn("ollama generate failed", "err", err)
			} else {
				summary = s
				llmModelUsed = ollamaModel
			}
		}

		if err := persistInsight(baseCtx, coll, &ev, am, cpuWarn, memWarn, netWarn, llmModelUsed, summary); err != nil {
			log.Error("persist insight", "err", err)
			_ = delivery.Nack(false, true)
			continue
		}

		log.Info("insight stored", "agent_id", am.GetAgentId(), "corr", ev.GetCorrelationId(), "llm", summary != "")

		if err := delivery.Ack(false); err != nil {
			log.Error("ack", "err", err)
		}
	}
}
