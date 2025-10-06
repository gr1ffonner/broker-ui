FROM registry.prod.o2.pro/docker-hubproxy/golang:1.24-alpine3.21 AS builder

WORKDIR /app

COPY ./go.mod ./go.sum ./
RUN go mod download

COPY ./ ./

# Install swag and build the application
RUN go install github.com/swaggo/swag/cmd/swag@v1.16.3 && \
    swag fmt && swag init --pdl=1 -g cmd/app/main.go -o api/ && \
    CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/app && \

FROM registry.prod.o2.pro/docker-hubproxy/golang:1.24-alpine3.21

WORKDIR /app

COPY --from=builder /app/main .
COPY --from=builder /app/api ./api

EXPOSE 8080

CMD ["./main"]
