FROM golang:1.27-bookworm AS builder
WORKDIR /app
COPY go.mod go.su[m] ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o worker ./cmd/process-worker

FROM alpine:latest
RUN apk add --no-cache ca-certificates tzdata
RUN apk add --no-cache libwebp-tools # install cwebp

COPY --from=builder /app/worker /worker
RUN adduser -D appuser
USER appuser

EXPOSE 8080
ENTRYPOINT ["/worker"]