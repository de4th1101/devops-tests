# TODO: apply everything you learned in tasks 01 and 02.
# This must be a multi-stage build with a minimal final image.
# The final image must not run as root.

FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# TODO: add the correct build flags for a static binary
RUN go build -o api .

# TODO: choose a secure final base image
FROM alpine:3.19

WORKDIR /app

COPY --from=builder /app/api .

# TODO: run as non-root

EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --retries=3 \
  CMD wget -qO- http://localhost:8080/health || exit 1

CMD ["./api"]
