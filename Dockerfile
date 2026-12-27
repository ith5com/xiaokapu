FROM --platform=$BUILDPLATFORM node:22-alpine AS web
WORKDIR /src
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-fund --no-audit
COPY web/ ./
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.26.12-alpine AS server
WORKDIR /src
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
COPY --from=web /src/dist ./static
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /xiaokapu . && mkdir /data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=server /xiaokapu /xiaokapu
COPY --from=server --chown=65532:65532 /data /data
ENV ADDR=:8080 DATA_DIR=/data TZ=Asia/Shanghai
VOLUME /data
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s CMD ["/xiaokapu", "healthcheck"]
ENTRYPOINT ["/xiaokapu"]
