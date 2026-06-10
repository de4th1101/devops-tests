FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o service .

FROM gcr.io/distroless/static-debian12
COPY --from=builder /app/service /service
EXPOSE 8082
CMD ["/service"]
