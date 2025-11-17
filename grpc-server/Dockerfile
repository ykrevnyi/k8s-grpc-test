FROM golang:1.21-alpine AS builder

RUN apk add --no-cache git protobuf-dev protobuf

WORKDIR /build

RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.32.0 && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.3.0

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    proto/replica.proto

RUN go mod tidy

RUN CGO_ENABLED=0 GOOS=linux go build -o grpc-server .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /build/grpc-server .
EXPOSE 50051
CMD ["./grpc-server"]
