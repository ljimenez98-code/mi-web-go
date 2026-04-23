FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o mi-web .

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/mi-web .
COPY logo.png .
EXPOSE 8080
CMD ["./mi-web"]