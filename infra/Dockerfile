FROM docker.io/library/golang:1.27.5-alpine AS builder

# The content of VERSION, passed by `make image`
ARG VERSION

RUN apk add --no-cache build-base=0.5-r4

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

# internal/database comes from `make deps`
COPY cmd/ ./cmd/
COPY internal/ ./internal/
# Embedded in the binary, which applies them with -migrate
COPY infra/migrations/ ./infra/migrations/

RUN CGO_ENABLED=1 go build -ldflags="-s -w -X main.version=${VERSION:?}" -o main ./cmd/...

FROM docker.io/library/alpine:3.25.1

# Security patches on top of the pinned base. The build date makes the cache expire daily.
ARG BUILD_DATE
RUN apk upgrade --no-cache

WORKDIR /server

ENV TZ=UTC

COPY --from=builder /app/main ./main

USER 1001

ENTRYPOINT ["/server/main"]
