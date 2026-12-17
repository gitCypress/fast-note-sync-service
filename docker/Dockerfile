# FORK-PATCH(DS-004): self-contained multi-stage Go build and gitCypress OCI metadata.
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder

ARG TARGETOS=linux
ARG TARGETARCH=amd64
ARG VERSION=3.7.0
ARG BUILD_DATE=unknown
ARG GIT_COMMIT=unknown

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build \
    -trimpath \
    -ldflags "-s -w -X github.com/haierkeys/fast-note-sync-service/internal/app.Version=${VERSION} -X github.com/haierkeys/fast-note-sync-service/internal/app.GitTag=${GIT_COMMIT} -X github.com/haierkeys/fast-note-sync-service/internal/app.BuildTime=${BUILD_DATE}" \
    -o /out/fast-note-sync-service .

FROM alpine:3.23

ARG VERSION=3.7.0
ARG BUILD_DATE=unknown
ARG GIT_COMMIT=unknown
ARG REPO_URL=https://github.com/gitCypress/fast-note-sync-service

LABEL name="fast-note-sync-service" \
      version="${VERSION}" \
      description="Fast Note Sync Service" \
      org.opencontainers.image.title="Fast Note Sync Service" \
      org.opencontainers.image.created="${BUILD_DATE}" \
      org.opencontainers.image.authors="gitCypress" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.description="Fast Note Sync Service (custom fork)" \
      org.opencontainers.image.url="${REPO_URL}" \
      org.opencontainers.image.source="${REPO_URL}" \
      org.opencontainers.image.documentation="${REPO_URL}/blob/master/README.md" \
      org.opencontainers.image.revision="${GIT_COMMIT}" \
      org.opencontainers.image.licenses="Apache-2.0" \
      org.opencontainers.image.vendor="gitCypress"

ENV TZ=Asia/Shanghai
ENV P_NAME=fast-note-sync
ENV P_BIN=fast-note-sync-service

RUN apk --no-cache add ca-certificates tzdata curl && \
    cp /usr/share/zoneinfo/${TZ} /etc/localtime && \
    echo "${TZ}" > /etc/timezone && \
    mkdir -p /${P_NAME}

EXPOSE 9000 9001
WORKDIR /${P_NAME}
VOLUME ["/${P_NAME}/config", "/${P_NAME}/storage"]

COPY --from=builder /out/fast-note-sync-service /${P_NAME}/${P_BIN}
COPY docker/entrypoint.sh /entrypoint.sh

RUN chmod 0755 /entrypoint.sh /${P_NAME}/${P_BIN}

ENTRYPOINT ["/entrypoint.sh"]
