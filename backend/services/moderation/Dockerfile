# syntax=docker/dockerfile:1
# Build from backend/: docker build -f services/moderation/Dockerfile -t parity-moderation:dev .
ARG SERVICE_PKG=./services/moderation/cmd/moderation
ARG BINARY=moderation
ARG GO_VERSION=1.26
FROM golang:${GO_VERSION}-bookworm AS build
WORKDIR /src
COPY go.work go.work.sum ./
COPY gen/go ./gen/go
COPY pkg ./pkg
COPY services ./services
COPY cmd ./cmd
ARG SERVICE_PKG
ARG BINARY
ENV CGO_ENABLED=0
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/${BINARY} ${SERVICE_PKG}

FROM gcr.io/distroless/static-debian12:nonroot
ARG BINARY
COPY --from=build /out/${BINARY} /app
USER nonroot:nonroot
EXPOSE 8080 50051
ENTRYPOINT ["/app"]
