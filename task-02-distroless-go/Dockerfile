# TODO: This builds and runs fine but uses a full golang image as final — ~800MB.
# Your job: produce the smallest, most secure final image possible.
# Hint: Go can compile to a single self-contained binary — no runtime needed.

FROM golang:1.22-alpine AS builder

WORKDIR /build

COPY go.mod ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o server .

# TODO: look up what CGO_ENABLED and GOOS flags do for Go compilation

FROM gcr.io/distroless/static-debian12

WORKDIR /app

COPY --from=builder /build /app

EXPOSE 8080

#HEALTHCHECK --interval=30s --timeout=3s \
#  CMD ["/healthcheck", "http:localhost:8080/health"]

CMD ["/app/server"]

# Questions to answer before you start:
# 1. What is a distroless image and where do you find them?
# 2. What does a static binary mean and why does it matter here?
# 3. After building, how do you prove there is no shell in the final image?
