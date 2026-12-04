FROM node:26-alpine AS front-base
WORKDIR /app
# Corepack is no longer bundled with Node.js starting from Node 25.
RUN npm install --global corepack && corepack enable pnpm

# Install dependencies only when needed
FROM front-base AS front-builder
RUN apk add --no-cache gcompat
ENV CI=true
ENV NODE_OPTIONS="--max-old-space-size=4096"
COPY . .
RUN pnpm i && pnpm --filter=015-front build

FROM golang:1.27.2 AS backend-builder
WORKDIR /app
# Workspace and module manifests for cache
COPY go.work go.work.sum ./
COPY backend/ ./backend/
COPY worker/ ./worker/
COPY pkg/ ./pkg/
RUN go env -w GO111MODULE=on && go env -w GOPROXY=https://goproxy.cn,direct && \
    go mod download
# Build from workspace root so pkg/utils, pkg/models, pkg/services resolve
RUN CGO_ENABLED=0 GOOS=linux go build -o backend-bin ./backend


FROM front-base AS runner
ARG VERSION
ARG BUILD_TIME
RUN apk add --no-cache curl openssl caddy
ENV NODE_ENV production
ENV CLIENT_IP_HEADERS=CF-Connecting-IP
ENV TRUSTED_PROXY_IPS="172.17.0.0/24 173.245.48.0/20 103.21.244.0/22 103.22.200.0/22 103.31.4.0/22 141.101.64.0/18 108.162.192.0/18 190.93.240.0/20 188.114.96.0/20 197.234.240.0/22 198.41.128.0/17 162.158.0.0/15 104.16.0.0/13 104.24.0.0/14 172.64.0.0/13 131.0.72.0/22 2400:cb00::/32 2606:4700::/32 2803:f800::/32 2405:b500::/32 2405:8100::/32 2a06:98c0::/29 2c0f:f248::/32"
COPY Caddyfile /etc/caddy/Caddyfile
RUN addgroup --system --gid 1001 nodejs
RUN adduser --system --uid 1001 nuxtjs

# Only `.output` folder is needed from the build stage
COPY --from=front-builder --chown=nuxtjs:nodejs /app/front/.output/ ./
COPY --from=backend-builder /app/backend-bin /bin/backend
COPY 015.sh /app/015.sh

# Change the port and host
ENV PORT=5000 HOST=0.0.0.0
ENV VERSION=${VERSION}
ENV BUILD_TIME=${BUILD_TIME}

EXPOSE 80
HEALTHCHECK --interval=30s --timeout=5s --start-period=60s --retries=3 \
    CMD curl --fail --silent http://127.0.0.1/healthz || exit 1

CMD ["/bin/sh", "/app/015.sh"]
