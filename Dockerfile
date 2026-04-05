FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o booking-app ./internal/cmd/main.go

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/booking-app .

EXPOSE 8080

CMD ["./booking-app"]
