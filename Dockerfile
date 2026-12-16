FROM golang:1.26-bookworm AS backend
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -buildvcs=false -o /out/qqg-api ./cmd/api && \
    CGO_ENABLED=0 go build -trimpath -buildvcs=false -o /out/qqg-setup ./cmd/setup && \
    CGO_ENABLED=0 go build -trimpath -buildvcs=false -o /out/qqg-access ./cmd/access

FROM node:24-bookworm-slim AS frontend
WORKDIR /src/web
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
COPY LICENSE ADDITIONAL_TERMS.md /src/
RUN npm run build

FROM node:24-bookworm-slim
WORKDIR /app
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*
ENV NODE_ENV=production BODY_SIZE_LIMIT=5M
COPY --from=backend /out/ /usr/local/bin/
COPY --from=frontend /src/web/build/ ./build/
COPY --from=frontend /src/web/package.json ./
COPY LICENSE ADDITIONAL_TERMS.md AUTHORS.md ./
COPY backend/internal/accounts/blocklist/LICENSE ./SECLISTS-LICENSE
USER node
CMD ["node", "build"]
