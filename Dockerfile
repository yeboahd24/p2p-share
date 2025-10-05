FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o p2p-server cmd/server/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/p2p-server .
COPY --from=builder /app/frontend-example.html .

EXPOSE 8080

CMD ["./p2p-server", "-port=8080"]