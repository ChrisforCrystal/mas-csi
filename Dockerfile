# Build Stage
FROM golang:1.25 AS builder
WORKDIR /app

# Copy dependency files first for caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY cmd cmd
COPY pkg pkg

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /mascsi-go cmd/mascsi-go/main.go

# Runtime Stage
FROM alpine:3.18
RUN apk add --no-cache ca-certificates mount
COPY --from=builder /mascsi-go /mascsi-go
ENTRYPOINT ["/mascsi-go"]
