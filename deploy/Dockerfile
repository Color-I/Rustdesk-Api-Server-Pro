# Rustdesk Api Server Pro 运行时镜像
# 直接使用已编译的 Linux 静态二进制，无需在服务器上编译源码
# 建议用 BuildKit 构建：DOCKER_BUILDKIT=1 docker build -t raspro:latest .
FROM alpine:3.20

WORKDIR /app

COPY raspro /app/raspro

RUN chmod +x /app/raspro \
    && apk add --no-cache ca-certificates tzdata \
    && cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime \
    && echo "Asia/Shanghai" > /etc/timezone

ENTRYPOINT ["/app/raspro", "-config", "/app/config.yaml"]
