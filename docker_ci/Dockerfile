# syntax=docker/dockerfile:1
# Toolchain image the CI jobs run in: Go, Node.js and golangci-lint, no application code.
# Build from the repository root: docker build -f docker_ci/Dockerfile -t app-build .
ARG GO_VERSION=1.27.4
ARG NODE_VERSION=24

FROM node:${NODE_VERSION}-slim AS node

FROM golang:${GO_VERSION}

ARG GOLANGCI_LINT_VERSION=v2.15.0

# Node.js and npm from the official image; both images are Debian, so the binaries run as they are.
COPY --from=node /usr/local/bin/node /usr/local/bin/node
COPY --from=node /usr/local/lib/node_modules /usr/local/lib/node_modules
RUN ln -s ../lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm \
    && ln -s ../lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx

RUN curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b /usr/local/bin "${GOLANGCI_LINT_VERSION}"

RUN go version && node --version && npm --version && golangci-lint version
