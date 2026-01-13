FROM golang:1.22-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . ./

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/oo-api ./cmd

FROM gcr.io/distroless/static:nonroot

WORKDIR /
COPY --from=builder /bin/oo-api /oo-api

EXPOSE 8080
USER nonroot:nonroot

ENTRYPOINT ["/oo-api"]