# syntax=docker/dockerfile:1
# Build from the repository root: docker build -f docker_deploy/Dockerfile -t app .
ARG NODE_VERSION=24
ARG GO_VERSION=1.27.4
ARG UBUNTU_VERSION=26.04


# Frontend assets (public/build), which the binary does not embed.
FROM node:${NODE_VERSION}-slim AS assets

WORKDIR /src

COPY package.json package-lock.json ./
RUN npm ci

COPY . ./
RUN npm run build


FROM golang:${GO_VERSION} AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . ./

# CGO disabled: a static binary that needs no C libraries at runtime.
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -buildvcs=false -ldflags="-s -w" -o /out/app .


FROM ubuntu:${UBUNTU_VERSION} AS runtime

# ca-certificates for outgoing HTTPS calls, tzdata for time zones, curl for the health check.
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates tzdata curl \
    && rm -rf /var/lib/apt/lists/*

# Run as non-root.
RUN groupadd -r app && useradd -r -g app -m -d /home/app app

WORKDIR /app

COPY --from=builder /out/app /app/app
COPY --from=assets /src/public /app/public

# The application writes sessions, logs and local uploads here.
RUN mkdir -p storage/app/private storage/app/public storage/framework/sessions storage/logs \
    && chown -R app:app storage

# Listen on every interface, so the port is reachable from outside the container.
# TLS is terminated by the reverse proxy in front: set APP_URL=https://... and TRUSTED_PROXIES at runtime.
ENV APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=7000

EXPOSE 7000

USER app

# /up answers before any middleware runs, so it needs no Host header matching APP_URL.
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD curl -fsS "http://127.0.0.1:${SERVER_PORT}/up" || exit 1

ENTRYPOINT ["/app/app"]
