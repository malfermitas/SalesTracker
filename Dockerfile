FROM golang:1.24-alpine AS builder

WORKDIR /src

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/salestracker ./cmd/server

FROM alpine:3.21 AS release

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /out/salestracker /app/salestracker
COPY configs /app/configs
COPY web /app/web

EXPOSE 8080

ENTRYPOINT ["/app/salestracker"]
