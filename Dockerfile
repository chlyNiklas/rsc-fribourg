FROM node:24-alpine AS node-builder
WORKDIR /app

RUN corepack enable pnpm

COPY package.json pnpm-lock.yaml ./

RUN pnpm install --frozen-lockfile

COPY . .

RUN mkdir -p internal/web/js/dist

RUN pnpm run build:css && pnpm run build:js

FROM golang:1.27.5-alpine AS go-builder
WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .
COPY --from=node-builder /app/internal/web/css/output.css ./internal/web/css/
COPY --from=node-builder /app/internal/web/js/dist/ ./internal/web/js/dist/

# go generate would rerun the pnpm CSS/JS builds here, so only templ is generated.
RUN go tool templ generate
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/server ./cmd/server

FROM scratch

COPY --from=go-builder /app/server /app/server

USER 65532:65532

EXPOSE 8080

ENTRYPOINT ["/app/server"]
