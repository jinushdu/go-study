#Docker 部署项目
#构建阶段
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o campus-market ./cmd/server

#运行阶段
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/campus-market .
COPY config ./configs
COPY uploads ./uploads
EXPOSE 8080
CMD ["./campus-market"]