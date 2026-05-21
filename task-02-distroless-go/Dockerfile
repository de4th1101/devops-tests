# TODO: This builds and runs fine but uses a full golang image as final — ~800MB.
# Your job: produce the smallest, most secure final image possible.
# Hint: Go can compile to a single self-contained binary — no runtime needed.

FROM golang:1.22-alpine

WORKDIR /app

COPY . .

# TODO: look up what CGO_ENABLED and GOOS flags do for Go compilation
RUN go build -o server .

EXPOSE 8080

CMD ["/app/server"]

# Questions to answer before you start:
# 1. What is a distroless image and where do you find them?
# 2. What does a static binary mean and why does it matter here?
# 3. After building, how do you prove there is no shell in the final image?
