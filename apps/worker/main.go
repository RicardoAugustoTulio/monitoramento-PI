package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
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

func persistMetrics(coll *mongo.Collection, ev *monitoringv1.Event) error {
	am := ev.GetAgentMetricsCollected()
	if am == nil {
		return fmt.Errorf("unexpected payload (expected AgentMetricsCollected)")
	}
	doc := bson.M{
		"agent_id":     am.AgentId,
		"cpu_percent":  am.CpuUsage,
		"memory_usage": am.MemoryUsage,
		"net_mbps_est": am.NetworkUsage,
		"persisted_at": time.Now().UTC(),
	}
	if cid := ev.GetCorrelationId(); cid != "" {
		doc["correlation_id"] = cid
	}
	if ts := am.GetTimestamp(); ts != nil {
		doc["sample_at"] = ts.AsTime().UTC()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := coll.InsertOne(ctx, doc)
	return err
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

func main() {
	amqpURI := getenv("AMQP_URI", "")
	mongoURI := getenv("MONGO_URI", "")
	queue := getenv("WORKER_QUEUE", "worker.metrics.v1")

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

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

	dbName := getenv("MONGO_DB", "monitoring")
	db := mclient.Database(dbName)
	coll := db.Collection("metrics")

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

	if err := ch.Qos(32, 0, false); err != nil {
		log.Error("qos", "err", err)
		os.Exit(1)
	}

	msgs, err := ch.Consume(queue, "", false, false, false, false, nil)
	if err != nil {
		log.Error("consume", "err", err)
		os.Exit(1)
	}

	log.Info("worker ready", "queue", queue, "exchange", rabbitmq.ExchangeName, "mongo_db", dbName)

	for delivery := range msgs {
		ev := monitoringv1.Event{}
		if err := proto.Unmarshal(delivery.Body, &ev); err != nil {
			log.Error("unmarshal protobuf", "err", err)
			_ = delivery.Nack(false, false)
			continue
		}

		am := ev.GetAgentMetricsCollected()
		if delivery.RoutingKey == rabbitmq.RoutingMetrics && am == nil {
			log.Error("invalid metrics envelope")
			_ = delivery.Nack(false, false)
			continue
		}

		switch delivery.RoutingKey {
		case rabbitmq.RoutingMetrics:
			if err := persistMetrics(coll, &ev); err != nil {
				log.Error("persist", "err", err)
				_ = delivery.Nack(false, true)
				continue
			}
			log.Info("persisted metric", "agent_id", ev.GetAgentMetricsCollected().GetAgentId(), "corr", ev.GetCorrelationId())
		default:
			log.Warn("unhandled routing key — dropping", "key", delivery.RoutingKey)
		}

		if err := delivery.Ack(false); err != nil {
			log.Error("ack", "err", err)
			continue
		}
	}
}
