# MixClaw Sandbox - PHP 运行时镜像 (Alpine 精简版)
FROM php:8.2-cli-alpine

LABEL maintainer="mixclaw"
LABEL description="MixClaw Sandbox PHP Runtime Image (Alpine)"

WORKDIR /workspace

RUN apk add --no-cache \
    git \
    curl \
    unzip \
    libzip-dev \
    libxml2-dev \
    && docker-php-ext-install zip xml pdo pdo_mysql pdo_pgsql

RUN curl -sS https://getcomposer.org/installer | php -- --install-dir=/usr/local/bin --filename=composer

RUN adduser -D -s /bin/sh sandbox && \
    chown -R sandbox:sandbox /workspace

USER sandbox

RUN mkdir -p /workspace/.sandbox && \
    echo "MixClaw Sandbox PHP (Alpine) v1.0.0" > /workspace/.sandbox/version

CMD ["tail", "-f", "/dev/null"]
