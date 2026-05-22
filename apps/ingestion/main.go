package main

import (
	"crypto/subtle"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	amqp091 "github.com/rabbitmq/amqp091-go"
	monitoringv1 "github.com/utp-pi/monitoring/packages/proto/gen/go/monitoring/v1"
	"github.com/utp-pi/monitoring/packages/shared/rabbitmq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

type server struct {
	monitoringv1.UnimplementedIngestionServiceServer
	log       *slog.Logger
	ch        *amqp091.Channel
	tokenWant string
	mu        sync.Mutex
	ready     bool
}

func (s *server) ensureExchange() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ready {
		return nil
	}
	if err := s.ch.ExchangeDeclare(
		rabbitmq.ExchangeName,
		amqp091.ExchangeTopic,
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return err
	}
	s.ready = true
	return nil
}

func bearerFromMD(md metadata.MD) string {
	v := md.Get("authorization")
	if len(v) == 0 {
		return ""
	}
	parts := strings.SplitN(strings.TrimSpace(v[0]), " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}

func routingFor(ev *monitoringv1.Event) string {
	switch ev.GetPayload().(type) {
	case *monitoringv1.Event_AgentMetricsCollected:
		return rabbitmq.RoutingMetrics
	case *monitoringv1.Event_SuspiciousProcessDetected:
		return rabbitmq.RoutingSuspiciousProcess
	case *monitoringv1.Event_ForbiddenDomainDetected:
		return rabbitmq.RoutingForbiddenDomain
	default:
		return ""
	}
}

func (s *server) Ingest(stream grpc.ClientStreamingServer[monitoringv1.Event, monitoringv1.Ack]) error {
	if err := s.ensureExchange(); err != nil {
		return status.Errorf(codes.Internal, "rabbitmq topology: %v", err)
	}

	md, _ := metadata.FromIncomingContext(stream.Context())
	if tw := strings.TrimSpace(s.tokenWant); tw != "" {
		got := bearerFromMD(md)
		if subtle.ConstantTimeCompare([]byte(got), []byte(tw)) != 1 {
			return status.Errorf(codes.Unauthenticated, "invalid bearer token")
		}
	}

	var corr string
	for {
		ev, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return stream.SendAndClose(&monitoringv1.Ack{Accepted: true, CorrelationId: proto.String(corr)})
		}
		if err != nil {
			return err
		}
		if cid := ev.GetCorrelationId(); cid != "" {
			corr = cid
		}
		if ev.GetPayload() == nil {
			return stream.SendAndClose(&monitoringv1.Ack{
				Accepted:      false,
				CorrelationId: proto.String(corr),
				ErrorMessage:  proto.String("empty event payload"),
			})
		}
		raw, err := proto.Marshal(ev)
		if err != nil {
			return stream.SendAndClose(&monitoringv1.Ack{
				Accepted:      false,
				CorrelationId: proto.String(corr),
				ErrorMessage:  proto.String(fmt.Sprintf("marshal: %v", err)),
			})
		}
		key := routingFor(ev)
		if key == "" {
			return stream.SendAndClose(&monitoringv1.Ack{
				Accepted:      false,
				CorrelationId: proto.String(corr),
				ErrorMessage:  proto.String("unknown routing key"),
			})
		}

		s.mu.Lock()
		pubErr := s.ch.Publish(
			rabbitmq.ExchangeName,
			key,
			false,
			false,
			amqp091.Publishing{
				DeliveryMode: amqp091.Persistent,
				Timestamp:    time.Now(),
				ContentType:  "application/x-protobuf",
				Body:         raw,
			},
		)
		s.mu.Unlock()
		if pubErr != nil {
			return stream.SendAndClose(&monitoringv1.Ack{
				Accepted:      false,
				CorrelationId: proto.String(corr),
				ErrorMessage:  proto.String(pubErr.Error()),
			})
		}
		s.log.Debug("published", "routing_key", key, "bytes", len(raw))
	}
}

func getenv(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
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

func main() {
	flagBind := flag.String("bind", getenv("INGEST_BIND", "0.0.0.0:50051"), "gRPC listen address")
	amqpURI := flag.String("amqp", getenv("AMQP_URI", ""), "RabbitMQ URI (required)")
	token := flag.String("token", getenv("AGENT_INGEST_TOKEN", "TESTESENHA123"), "Bearer token expectation (optional if empty disables auth)")
	flag.Parse()

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	if *amqpURI == "" {
		log.Error("missing AMQP_URI")
		os.Exit(1)
	}

	connMQ, err := dialRabbitWithRetry(log, *amqpURI, 2*time.Minute)
	if err != nil {
		log.Error("rabbitmq dial", "err", err)
		os.Exit(1)
	}
	defer connMQ.Close()

	ch, err := connMQ.Channel()
	if err != nil {
		log.Error("rabbitmq channel", "err", err)
		os.Exit(1)
	}
	defer ch.Close()

	lis, err := net.Listen("tcp", *flagBind)
	if err != nil {
		log.Error("listen", "err", err)
		os.Exit(1)
	}

	grpcSrv := grpc.NewServer()
	s := &server{log: log, ch: ch, tokenWant: strings.TrimSpace(*token)}
	monitoringv1.RegisterIngestionServiceServer(grpcSrv, s)

	auth := "disabled"
	if s.tokenWant != "" {
		auth = "enabled"
	}
	log.Info("ingestion grpc listening", "addr", lis.Addr().String(), "exchange", rabbitmq.ExchangeName, "auth", auth)
	if err := grpcSrv.Serve(lis); err != nil {
		log.Error("serve", "err", err)
		os.Exit(1)
	}
}
