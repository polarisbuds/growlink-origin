FROM golang:1.27.4 AS builder
LABEL MAINTAINER="ryota.kashio"

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o /app/dist/growlink ./cmd/app/main.go

FROM gcr.io/distroless/static-debian13:nonroot
WORKDIR /app

COPY --from=builder /app/dist/growlink /app/growlink
COPY static /app/static
COPY templates /app/templates
COPY favicon.ico /app/favicon.ico

ENTRYPOINT ["/app/growlink"]