FROM golang:latest AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o main ./cmd/

FROM debian:latest

WORKDIR /app

COPY --from=builder /app/main .
COPY --from=builder /app/config_docker.yaml .

CMD ["./main"]
#docker build . -t "jordenndev/saxsspot-scattering-calculation-service"