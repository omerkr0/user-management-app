# One service: build the real Next.js UI, then serve it and REST API in Go.
FROM node:24-bookworm-slim AS frontend-build
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/next.config.js frontend/tsconfig.json frontend/tailwind.config.ts frontend/postcss.config.js frontend/eslint.config.mjs ./
COPY frontend/public ./public
COPY frontend/src ./src
COPY frontend/scripts/build-hosted.cjs ./scripts/build-hosted.cjs
RUN npm run build:hosted

FROM golang:1.26-trixie AS backend-build
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/main.go ./
COPY backend/database ./database
COPY backend/handlers ./handlers
COPY backend/publicapp ./publicapp
RUN CGO_ENABLED=1 GOMAXPROCS=2 go build -trimpath -ldflags="-s -w" -o /out/directory .

FROM debian:trixie-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates util-linux && rm -rf /var/lib/apt/lists/* \
    && groupadd --gid 10001 directory && useradd --uid 10001 --gid 10001 --no-create-home --shell /usr/sbin/nologin directory \
    && mkdir -p /app/public /data
WORKDIR /app
COPY --from=backend-build /out/directory /app/directory
COPY --from=frontend-build /src/frontend/out/ /app/public/
COPY deploy/start-hosted.sh /usr/local/bin/start-hosted
RUN chmod 0555 /usr/local/bin/start-hosted /app/directory
# SQLite mode requires an actual mounted /data; explicit Turso mode requires a remote DB token.
# A short root startup adjusts only the mounted directory then drops privileges.
ENV PUBLIC_STORAGE=sqlite DIRECTORY_MODE=public PUBLIC_BIND_HOST=0.0.0.0 PUBLIC_STATIC_DIR=/app/public PUBLIC_DATA_DIR=/data GOMAXPROCS=2 GOMEMLIMIT=80MiB
ENTRYPOINT ["/usr/local/bin/start-hosted"]
