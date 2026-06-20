FROM golang:1.26.4-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /app/forma ./cmd/forma/main.go

FROM alpine:3.23.4 AS runner
RUN apk add --no-cache tzdata
WORKDIR /app
COPY --from=builder /app/forma .
ENV PROJECT_ROOT=/app
CMD ["./forma"]