# Образ всего приложения (ADR-0004): Go-сервис отдаёт API на /api и собранный фронтенд на остальных путях.
# Собирается без аргументов: docker build .
# HTTP-порт берётся из PORT (затем HTTP_PORT, затем 8080), gRPC остаётся внутренним на GRPC_PORT.
#
# Версии инструментов по умолчанию равны версиям из mise.toml — исключение из правила
# «версии только в mise.toml» (AGENTS.md): mise run check:docker падает, если они разошлись.
ARG GO_VERSION=1.27.4
ARG NODE_VERSION=24.22.3
ARG PNPM_VERSION=12.24.0

FROM node:${NODE_VERSION}-trixie-slim AS web
ARG PNPM_VERSION
RUN npm install --global "pnpm@${PNPM_VERSION}"
WORKDIR /src
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm exec vite build

FROM golang:${GO_VERSION}-trixie AS server
WORKDIR /src
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# Runtime-образ закреплён по digest.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=server /out/api /api
COPY --from=web /src/dist /web
ENV WEB_DIR=/web GRPC_PORT=9090
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/api"]
