FROM golang:1.22-bookworm AS build
WORKDIR /workspace

ENV GOTOOLCHAIN=auto
ENV GOPROXY=https://proxy.golang.org,direct

COPY . .
WORKDIR /workspace/apps/ingestion
RUN go build -o /out/ingestion .

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates netcat-openbsd \
	&& rm -rf /var/lib/apt/lists/*
COPY --from=build /out/ingestion /usr/local/bin/ingestion
EXPOSE 50051
ENTRYPOINT ["/usr/local/bin/ingestion"]
