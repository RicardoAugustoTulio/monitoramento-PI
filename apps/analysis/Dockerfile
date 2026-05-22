FROM golang:1.22-bookworm AS build
WORKDIR /workspace

ENV GOTOOLCHAIN=auto
ENV GOPROXY=https://proxy.golang.org,direct

COPY . .
WORKDIR /workspace/apps/analysis
RUN go build -o /out/analysis .

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*
COPY --from=build /out/analysis /usr/local/bin/analysis
ENTRYPOINT ["/usr/local/bin/analysis"]
