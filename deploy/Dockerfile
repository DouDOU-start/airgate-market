FROM node:22-alpine AS web-builder
WORKDIR /src/web
RUN corepack enable
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

FROM golang:1.25-alpine AS go-builder
WORKDIR /src/backend
RUN apk add --no-cache ca-certificates git
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN rm -rf internal/web/webdist/*
COPY --from=web-builder /src/web/dist/ ./internal/web/webdist/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/airgate-market ./cmd/server

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S -G app app \
    && mkdir -p /var/lib/airgate-market/product-images \
    && chown -R app:app /var/lib/airgate-market
WORKDIR /app
COPY --from=go-builder /out/airgate-market /usr/local/bin/airgate-market
USER app
EXPOSE 9520
ENTRYPOINT ["airgate-market"]
