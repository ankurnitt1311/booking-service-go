FROM golang:1.25 AS builder
WORKDIR /app
COPY . .
RUN go mod download

# Build a static binary (important for Alpine)
RUN CGO_ENABLED=0 go build -o booking-service ./cmd


FROM alpine
WORKDIR /app
COPY --from=builder /app/booking-service .
RUN chmod +x /app/booking-service
CMD ["./booking-service"]
