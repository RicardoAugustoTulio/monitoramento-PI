package main

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	pscpu "github.com/shirou/gopsutil/v3/cpu"
	psmem "github.com/shirou/gopsutil/v3/mem"
	psnet "github.com/shirou/gopsutil/v3/net"
	monitoringv1 "github.com/utp-pi/monitoring/packages/proto/gen/go/monitoring/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func getenv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

type netSampler struct {
	prevRx uint64
	prevTx uint64
	prevAt time.Time
}

func newNetSampler() (*netSampler, error) {
	c, err := psnet.IOCounters(false)
	if err != nil || len(c) == 0 {
		return &netSampler{prevAt: time.Now()}, nil
	}
	c0 := c[0]
	return &netSampler{prevRx: c0.BytesRecv, prevTx: c0.BytesSent, prevAt: time.Now()}, nil
}

func (n *netSampler) mbPerSec() float64 {
	c, err := psnet.IOCounters(false)
	if err != nil || len(c) == 0 {
		return 0
	}
	c0 := c[0]
	now := time.Now()
	deltaT := now.Sub(n.prevAt).Seconds()
	if deltaT <= 0 {
		return 0
	}
	bytesDelta := float64((c0.BytesRecv + c0.BytesSent) - (n.prevRx + n.prevTx))
	n.prevRx, n.prevTx, n.prevAt = c0.BytesRecv, c0.BytesSent, now
	mbPerSec := (bytesDelta / (1024 * 1024)) / deltaT
	if mbPerSec < 0 {
		return 0
	}
	return mbPerSec
}

func main() {
	addr := getenv("INGEST_GRPC_ADDR", "127.0.0.1:50051")
	intervalStr := getenv("METRICS_INTERVAL", "5s")
	token := getenv("AGENT_INGEST_TOKEN", "TESTESENHA123")
	agentID := getenv("AGENT_ID", getenv("HOSTNAME", "anonymous-host"))

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	interval, err := time.ParseDuration(intervalStr)
	if err != nil || interval <= 0 {
		log.Error("METRICS_INTERVAL parse", "err", err)
		os.Exit(1)
	}

	netS, err := newNetSampler()
	if err != nil {
		log.Error("netsampler init", "err", err)
		os.Exit(1)
	}

	for {
		if err := runOnce(context.Background(), log, addr, token, agentID, netS); err != nil {
			log.Warn("tick failed — retry later", "err", err.Error())
		}
		time.Sleep(interval)
	}
}

func runOnce(ctx context.Context, log *slog.Logger, ingestAddr string, bearer string, agentID string, nets *netSampler) error {
	ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+bearer)

	conn, err := grpc.NewClient(ingestAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()

	cpu, err := pscpu.Percent(time.Second, false)
	if err != nil || len(cpu) == 0 {
		return err
	}
	vm, err := psmem.VirtualMemory()
	if err != nil {
		return err
	}

	sample := &monitoringv1.AgentMetricsCollected{
		AgentId:      agentID,
		Timestamp:    timestamppb.Now(),
		CpuUsage:     cpu[0],
		MemoryUsage:  vm.UsedPercent,
		NetworkUsage: nets.mbPerSec(),
	}

	cid := uuid.NewString()

	ev := &monitoringv1.Event{
		CorrelationId: proto.String(cid),
		Payload:       &monitoringv1.Event_AgentMetricsCollected{AgentMetricsCollected: sample},
	}

	client := monitoringv1.NewIngestionServiceClient(conn)
	stream, err := client.Ingest(ctx)
	if err != nil {
		return err
	}
	if err := stream.Send(ev); err != nil {
		return err
	}
	if err := stream.CloseSend(); err != nil {
		return err
	}

	ack, err := stream.CloseAndRecv()
	if err != nil {
		return err
	}
	log.Info("ingested batch", "correlation_id", cid, "accepted", ack.Accepted)
	return nil
}
