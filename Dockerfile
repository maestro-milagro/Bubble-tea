FROM golang:1.26-alpine AS builder

WORKDIR build/

COPY .env go.mod go.sum ./
RUN go mod download

COPY . .

RUN TERM=xterm-256color CGO_ENABLED=0 GOOS=linux go build -o /app/main ./cmd/monitor/main.go



FROM alpine:latest

RUN apk --no-cache add ca-certificates

RUN adduser -D -g '' appuser

WORKDIR app/

COPY --from=builder app/main .

EXPOSE 8080

CMD ["./main", ".env"]