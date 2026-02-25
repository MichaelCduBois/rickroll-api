# stage
FROM golang:1.26.0-alpine3.23 AS base
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

# development image
FROM golang:1.26.0-alpine3.23 AS dev
WORKDIR /app
COPY --from=base /go/pkg/mod /go/pkg/mod
RUN go install github.com/air-verse/air@latest
EXPOSE 6565

# build production binary
FROM golang:1.26.0-alpine3.23 AS builder
WORKDIR /app
COPY ./ ./
COPY --from=base /go/pkg/mod /go/pkg/mod
RUN CGO_ENABLED=0 GOOS=linux go build -o ./rickrollapi ./cmd/rickrollapi.go

# production image
FROM gcr.io/distroless/static-debian11 AS release
COPY --from=builder /rickrollapi /rickrollapi
EXPOSE 6565
ENTRYPOINT ["/rickrollapi"]
