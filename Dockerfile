FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY main.go .

RUN go mod init banking-api

RUN CGO_ENABLED=0 GOOS=linux go build -o payment-service main.go

FROM scratch

COPY --from=builder /app/payment-service /payment-service

EXPOSE 8080

ENTRYPOINT ["/payment-service"]
