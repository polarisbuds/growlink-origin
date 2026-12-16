FROM redis:8.8.0-alpine
LABEL MAINTAINER="ryota.kashio"

ENV TZ=Asia/Tokyo
EXPOSE 6379
CMD ["redis-server", "--bind", "0.0.0.0", "--protected-mode", "no"]