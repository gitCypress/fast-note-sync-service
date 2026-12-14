# FORK-OWNED(DS-004): container build definition for the standalone OAuth sidecar.
FROM node:22-alpine

ARG VERSION=3.6.1
ARG BUILD_DATE=unknown
ARG GIT_COMMIT=unknown
ARG REPO_URL=https://github.com/gitCypress/fast-note-sync-service

LABEL name="fast-note-sync-oauth" \
      version="${VERSION}" \
      description="OAuth authorization sidecar for Fast Note Sync Service" \
      org.opencontainers.image.title="Fast Note Sync OAuth Sidecar" \
      org.opencontainers.image.created="${BUILD_DATE}" \
      org.opencontainers.image.authors="gitCypress" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.description="OAuth authorization sidecar for Fast Note Sync Service" \
      org.opencontainers.image.url="${REPO_URL}" \
      org.opencontainers.image.source="${REPO_URL}" \
      org.opencontainers.image.documentation="${REPO_URL}/blob/master/oauth-sidecar/README.md" \
      org.opencontainers.image.revision="${GIT_COMMIT}" \
      org.opencontainers.image.licenses="Apache-2.0" \
      org.opencontainers.image.vendor="gitCypress"

ENV NODE_ENV=production \
    DATA_DIR=/app/data \
    LISTEN_PORT=9000

WORKDIR /app

COPY oauth-sidecar/server.js ./server.js
COPY oauth-sidecar/assets ./assets

RUN mkdir -p /app/data && chmod 0700 /app/data

EXPOSE 9000
VOLUME ["/app/data"]

CMD ["node", "server.js"]
