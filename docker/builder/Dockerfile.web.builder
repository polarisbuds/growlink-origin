FROM oven/bun:1.5.0
LABEL MAINTAINER="ryota.kashio"

WORKDIR /opt/web-deps
COPY frontend/package.json frontend/bun.lock* ./
RUN bun install