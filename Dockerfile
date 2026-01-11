FROM golang:1.23-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod tidy

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o efmobtest ./cmd/efmobtest

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/efmobtest .
COPY --from=builder /app/.env .
EXPOSE 8080
CMD ["./efmobtest"]