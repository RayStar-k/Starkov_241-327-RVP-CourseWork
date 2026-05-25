FROM golang:1.23-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod ./
RUN go mod download || true

COPY . .
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o server ./cmd/server

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Europe/Moscow

WORKDIR /app

COPY --from=builder /app/server .

RUN mkdir -p ./uploads/avatars ./uploads/covers

EXPOSE 8080

CMD ["./server"]
