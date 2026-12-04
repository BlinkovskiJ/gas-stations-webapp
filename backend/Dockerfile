FROM golang:1.24-alpine AS builder
WORKDIR /src

COPY go.mod ./
COPY . .
RUN go mod tidy && go mod download

FROM builder AS test
RUN apk add --no-cache build-base
RUN CGO_ENABLED=1 go test -v -race -cover ./...

FROM builder AS build
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/gas-api ./cmd/server

FROM alpine:3.21 AS runtime
RUN apk add --no-cache ca-certificates wget tzdata \
    && addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app
COPY --from=build /out/gas-api /app/gas-api
USER appuser

EXPOSE 8080
ENTRYPOINT ["/app/gas-api"]
