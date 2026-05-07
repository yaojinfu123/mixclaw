# MixClaw Sandbox - C++ 运行时镜像 (Alpine 精简版)
FROM alpine:3.19

LABEL maintainer="mixclaw"
LABEL description="MixClaw Sandbox C++ Runtime Image (Alpine)"

WORKDIR /workspace

RUN apk add --no-cache \
    g++ \
    gcc \
    libc-dev \
    cmake \
    make \
    gdb \
    valgrind \
    boost-dev \
    git \
    curl

RUN adduser -D -s /bin/sh sandbox && \
    chown -R sandbox:sandbox /workspace

USER sandbox

RUN mkdir -p /workspace/.sandbox && \
    echo "MixClaw Sandbox C++ (Alpine) v1.0.0" > /workspace/.sandbox/version

CMD ["tail", "-f", "/dev/null"]
