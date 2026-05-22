module github.com/utp-pi/monitoring/apps/analysis

go 1.23

replace github.com/utp-pi/monitoring/packages/proto => ../../packages/proto

replace github.com/utp-pi/monitoring/packages/shared => ../../packages/shared

require (
	github.com/rabbitmq/amqp091-go v1.10.0
	github.com/utp-pi/monitoring/packages/proto v0.0.0
	github.com/utp-pi/monitoring/packages/shared v0.0.0
	go.mongodb.org/mongo-driver v1.17.9
	google.golang.org/protobuf v1.36.11
)

require (
	github.com/golang/snappy v0.0.4 // indirect
	github.com/klauspost/compress v1.16.7 // indirect
	github.com/montanaflynn/stats v0.7.1 // indirect
	github.com/xdg-go/pbkdf2 v1.0.0 // indirect
	github.com/xdg-go/scram v1.1.2 // indirect
	github.com/xdg-go/stringprep v1.0.4 // indirect
	github.com/youmark/pkcs8 v0.0.0-20240726163527-a2c0da244d78 // indirect
	golang.org/x/crypto v0.26.0 // indirect
	golang.org/x/net v0.28.0 // indirect
	golang.org/x/sync v0.8.0 // indirect
	golang.org/x/sys v0.28.0 // indirect
	golang.org/x/text v0.17.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20240814211410-ddb44dafa142 // indirect
	google.golang.org/grpc v1.67.3 // indirect
)
