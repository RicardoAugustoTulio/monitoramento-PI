FROM node:22-bookworm AS ui
WORKDIR /workspace/apps/dashboard-ui
COPY apps/dashboard-ui/package.json apps/dashboard-ui/package-lock.json ./
RUN npm ci
COPY apps/dashboard-ui/ ./
RUN npm run build

FROM golang:1.22-bookworm AS build
WORKDIR /workspace

ENV GOTOOLCHAIN=auto
ENV GOPROXY=https://proxy.golang.org,direct

COPY . .
COPY --from=ui /workspace/apps/dashboard-ui/dist ./apps/dashboard/web/dist
WORKDIR /workspace/apps/dashboard
RUN go build -o /out/dashboard .

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*
COPY --from=build /out/dashboard /usr/local/bin/dashboard
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/dashboard"]
