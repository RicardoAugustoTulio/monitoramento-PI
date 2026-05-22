module github.com/utp-pi/monitoring/apps/ingestion

go 1.23

replace github.com/utp-pi/monitoring/packages/proto => ../../packages/proto

replace github.com/utp-pi/monitoring/packages/shared => ../../packages/shared

require (
	github.com/rabbitmq/amqp091-go v1.10.0
	github.com/utp-pi/monitoring/packages/proto v0.0.0
	github.com/utp-pi/monitoring/packages/shared v0.0.0
	google.golang.org/grpc v1.67.3
	google.golang.org/protobuf v1.36.11
)

require (
	golang.org/x/net v0.28.0 // indirect
	golang.org/x/sys v0.28.0 // indirect
	golang.org/x/text v0.17.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20240814211410-ddb44dafa142 // indirect
)
