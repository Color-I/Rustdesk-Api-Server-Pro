# 多阶段构建：阶段一用官方 Go 镜像编译（前端已预构建到 web/dist 并嵌入），
# 阶段二仅拷贝单个二进制，最终镜像不含编译工具链。
# 前端如需改动：先在 web/ 目录执行 npm install && npm run build，再 docker build。
FROM golang:1.23-alpine AS builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/raspro .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S raspro && adduser -S raspro -G raspro
WORKDIR /app
COPY --from=builder /out/raspro /app/raspro
RUN mkdir -p /app/data && chown -R raspro:raspro /app
USER raspro
ENV RASPRO_DB_PATH=/app/data/raspro.db \
    RASPRO_SERVER_PORT=21114 \
    TZ=Asia/Shanghai
EXPOSE 21114
VOLUME ["/app/data"]
ENTRYPOINT ["/app/raspro"]
CMD ["-config", "/app/config.yaml"]
