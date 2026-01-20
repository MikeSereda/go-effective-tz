FROM golang:1.25.5-alpine3.23

WORKDIR /app

COPY go.mod go.sum ./
# COPY vendor ./vendor
RUN go mod download
RUN mkdir -p /logs
COPY . .
RUN go build -o app ./cmd/api
# RUN go build -mod=vendor -o app ./cmd/api

EXPOSE 8080

CMD ["./app"]
