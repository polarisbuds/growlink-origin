FROM oven/bun:1.2.18
LABEL MAINTAINER="ryota.kashio"

WORKDIR /opt/web-deps
COPY frontend/package.json frontend/bun.lock* ./
RUN bun install