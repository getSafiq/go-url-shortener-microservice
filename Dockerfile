FROM golang:1.24-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/shortener ./cmd/server

FROM alpine:3.21
RUN adduser -D -u 10001 appuser
COPY --from=builder /out/shortener /usr/local/bin/shortener
USER appuser
EXPOSE 8080
ENTRYPOINT ["shortener"]
