# 多阶段构建
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /campus-market ./cmd/server/

FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /campus-market /usr/local/bin/campus-market
COPY configs/config.yaml /etc/campus-market/config.yaml

EXPOSE 8080
CMD ["campus-market"]
