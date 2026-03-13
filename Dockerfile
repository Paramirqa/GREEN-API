# ---------- Stage 1: build ----------
FROM golang:1.25 AS builder

WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o app main.go

# ---------- Stage 2: runtime ----------
FROM alpine:3.20

WORKDIR /app
COPY --from=builder /app/app .
COPY --from=builder /app/static ./static
EXPOSE 8080
CMD ["./app"]