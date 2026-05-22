package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

//go:embed all:web/dist
var staticAssets embed.FS

func getenv(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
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

type insightJSON struct {
	AgentID        string     `json:"agent_id"`
	CPUPercent     float64    `json:"cpu_percent"`
	MemoryUsage    float64    `json:"memory_usage"`
	NetMbpsEst     float64    `json:"net_mbps_est"`
	HeuristicScore float64    `json:"heuristic_score"`
	HeuristicAlert bool       `json:"heuristic_alert"`
	LLMModel       string     `json:"llm_model,omitempty"`
	LLMSummary     string     `json:"llm_summary,omitempty"`
	PersistedAt    time.Time  `json:"persisted_at"`
	SampleAt       *time.Time `json:"sample_at,omitempty"`
	CorrelationID  string     `json:"correlation_id,omitempty"`
}

type metricJSON struct {
	AgentID       string     `json:"agent_id"`
	CPUPercent    float64    `json:"cpu_percent"`
	MemoryUsage   float64    `json:"memory_usage"`
	NetMbpsEst    float64    `json:"net_mbps_est"`
	PersistedAt   time.Time  `json:"persisted_at"`
	SampleAt      *time.Time `json:"sample_at,omitempty"`
	CorrelationID string     `json:"correlation_id,omitempty"`
}

func asFloat(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int32:
		return float64(x)
	case int64:
		return float64(x)
	case int:
		return float64(x)
	default:
		return 0
	}
}

func coerceTime(v any) (time.Time, bool) {
	switch x := v.(type) {
	case time.Time:
		return x, true
	case primitive.DateTime:
		t := x.Time()
		return t, true
	default:
		return time.Time{}, false
	}
}

func docToMetric(raw bson.M) metricJSON {
	m := metricJSON{}
	if v, ok := raw["agent_id"].(string); ok {
		m.AgentID = v
	}
	m.CPUPercent = asFloat(raw["cpu_percent"])
	m.MemoryUsage = asFloat(raw["memory_usage"])
	m.NetMbpsEst = asFloat(raw["net_mbps_est"])
	if t, ok := coerceTime(raw["persisted_at"]); ok {
		m.PersistedAt = t.UTC()
	}
	if ts, ok := raw["sample_at"]; ok {
		if t, ok := coerceTime(ts); ok && !t.IsZero() {
			utc := t.UTC()
			m.SampleAt = &utc
		}
	}
	if v, ok := raw["correlation_id"].(string); ok && v != "" {
		m.CorrelationID = v
	}
	return m
}

func docToInsight(raw bson.M) insightJSON {
	i := insightJSON{}
	if v, ok := raw["agent_id"].(string); ok {
		i.AgentID = v
	}
	i.CPUPercent = asFloat(raw["cpu_percent"])
	i.MemoryUsage = asFloat(raw["memory_usage"])
	i.NetMbpsEst = asFloat(raw["net_mbps_est"])
	i.HeuristicScore = asFloat(raw["heuristic_score"])
	if v, ok := raw["heuristic_alert"].(bool); ok {
		i.HeuristicAlert = v
	}
	if v, ok := raw["llm_model"].(string); ok && v != "" {
		i.LLMModel = v
	}
	if v, ok := raw["llm_summary"].(string); ok && v != "" {
		i.LLMSummary = v
	}
	if t, ok := coerceTime(raw["persisted_at"]); ok {
		i.PersistedAt = t.UTC()
	}
	if ts, ok := raw["sample_at"]; ok {
		if t, ok := coerceTime(ts); ok && !t.IsZero() {
			utc := t.UTC()
			i.SampleAt = &utc
		}
	}
	if v, ok := raw["correlation_id"].(string); ok && v != "" {
		i.CorrelationID = v
	}
	return i
}

func handleInsightsRecent(coll *mongo.Collection, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		q := r.URL.Query()
		limit := int64(100)
		if s := strings.TrimSpace(q.Get("limit")); s != "" {
			if n, err := strconv.ParseInt(s, 10, 32); err == nil {
				limit = n
			}
		}
		switch {
		case limit < 1:
			limit = 1
		case limit > 500:
			limit = 500
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		opts := options.Find().SetSort(bson.D{{Key: "persisted_at", Value: -1}}).SetLimit(limit)
		cur, err := coll.Find(ctx, bson.M{}, opts)
		if err != nil {
			log.Error("insights find", "err", err)
			http.Error(w, "mongo query failed", http.StatusBadGateway)
			return
		}
		defer cur.Close(ctx)

		out := []insightJSON{}
		for cur.Next(ctx) {
			var raw bson.M
			if err := cur.Decode(&raw); err != nil {
				log.Warn("insights decode skip", "err", err)
				continue
			}
			out = append(out, docToInsight(raw))
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]any{"items": out})
	}
}

func handleRecent(coll *mongo.Collection, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		q := r.URL.Query()
		limit := int64(100)
		if s := strings.TrimSpace(q.Get("limit")); s != "" {
			if n, err := strconv.ParseInt(s, 10, 32); err == nil {
				limit = n
			}
		}
		switch {
		case limit < 1:
			limit = 1
		case limit > 500:
			limit = 500
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		opts := options.Find().SetSort(bson.D{{Key: "persisted_at", Value: -1}}).SetLimit(limit)
		cur, err := coll.Find(ctx, bson.M{}, opts)
		if err != nil {
			log.Error("metrics find", "err", err)
			http.Error(w, "mongo query failed", http.StatusBadGateway)
			return
		}
		defer cur.Close(ctx)

		out := []metricJSON{}
		for cur.Next(ctx) {
			var raw bson.M
			if err := cur.Decode(&raw); err != nil {
				log.Warn("metrics decode skip", "err", err)
				continue
			}
			out = append(out, docToMetric(raw))
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]any{"items": out})
	}
}

func spaHandler(staticRoot fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(staticRoot))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		p := strings.Trim(r.URL.Path, "/")
		if p != "" {
			if _, err := staticRoot.Open(p); err == nil {
				fileServer.ServeHTTP(w, r)
				return
			}
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/index.html"
		r2.URL.RawQuery = ""
		fileServer.ServeHTTP(w, r2)
	})
}

func main() {
	bind := getenv("DASHBOARD_BIND", "0.0.0.0:8080")
	mongoURI := getenv("MONGO_URI", "")
	dbName := getenv("MONGO_DB", "monitoring")
	collName := getenv("MONGO_METRICS_COLL", "metrics")
	insightsColl := getenv("MONGO_ANALYSIS_COLL", "metric_insights")

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	if mongoURI == "" {
		log.Error("missing MONGO_URI")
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
	insColl := mclient.Database(dbName).Collection(insightsColl)

	staticRoot, err := fs.Sub(staticAssets, "web/dist")
	if err != nil {
		log.Error("static fs", "err", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/api/metrics/recent", handleRecent(coll, log))
	mux.HandleFunc("/api/insights/recent", handleInsightsRecent(insColl, log))
	mux.Handle("/", spaHandler(staticRoot))

	log.Info("dashboard listening", "addr", bind, "mongo_db", dbName, "coll", collName, "insights_coll", insightsColl)
	if err := http.ListenAndServe(bind, mux); err != nil {
		log.Error("dashboard serve", "err", err)
		os.Exit(1)
	}
}
