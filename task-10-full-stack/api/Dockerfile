# TODO: apply everything you learned in tasks 01 and 02.
# This must be a multi-stage build with a minimal final image.
# The final image must not run as root.

FROM golang:1.22-alpine AS builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# TODO: add the correct build flags for a static binary
RUN CGO_ENABLED=0 go build -o api .
RUN CGO_ENABLED=0 go build -o /build/healthcheck ./healthcheck

# TODO: choose a secure final base image
FROM gcr.io/distroless/static-debian13

WORKDIR /app

COPY --from=builder /build/api /app/api
COPY --from=builder /build/healthcheck /app

# TODO: run as non-root

EXPOSE 8080

USER nonroot:nonroot

HEALTHCHECK --interval=10s --timeout=3s --retries=3 \
  CMD ["./healthcheck"]

CMD ["./api"]
