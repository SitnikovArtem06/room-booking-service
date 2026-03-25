FROM golang:1.23.5-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/service ./cmd/service
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/loadtest ./cmd/loadtest

FROM alpine:3.20

RUN apk add --no-cache ca-certificates wget

WORKDIR /app

COPY --from=builder /out/service /app/service
COPY --from=builder /out/loadtest /app/loadtest
COPY api.yaml /app/api.yaml

EXPOSE 8080

CMD ["/app/service"]
