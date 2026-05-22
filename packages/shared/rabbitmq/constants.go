package rabbitmq

const (
	// ExchangeName topic exchange declared by ingestion (and asserted by worker).
	ExchangeName = "monitoring.topic"
)

// Routing keys mirror monitoring.v1 event types (RFC-style names).
const (
	RoutingMetrics           = "monitoring.v1.AgentMetricsCollected"
	RoutingSuspiciousProcess = "monitoring.v1.SuspiciousProcessDetected"
	RoutingForbiddenDomain   = "monitoring.v1.ForbiddenDomainDetected"
)
