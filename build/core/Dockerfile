# Build context is the repository root:
#   docker build -f build/core/Dockerfile -t rodritv-core .
FROM golang:1.27-alpine AS builder

ARG TARGETARCH

WORKDIR /build

# Dependencies first, so this layer is cached until go.mod/go.sum change
COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /out/startup ./cmd/core

FROM alpine:3.24

RUN addgroup -g 1000 -S rodritv \
    && adduser -u 1000 -S -G rodritv -h /home/rodritv rodritv \
    && mkdir -p /home/rodritv/.cache \
    && chown rodritv:rodritv /home/rodritv/.cache \
    && chmod 700 /home/rodritv/.cache

WORKDIR /home/rodritv

# Owned by root: the service user can run this file but not modify it
COPY --from=builder /out/startup bin/startup

USER 1000:1000

EXPOSE 9291

HEALTHCHECK --interval=30s --timeout=3s --start-period=15s --retries=3 \
    CMD wget -q -O /dev/null http://127.0.0.1:9291/healthz || exit 1

ENTRYPOINT ["/home/rodritv/bin/startup"]
