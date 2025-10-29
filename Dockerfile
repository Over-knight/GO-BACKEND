# Multi-stage build for smaller image
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o /bin/server ./cmd/server

FROM alpine:latest
COPY --from=builder /bin/server /bin/server
EXPOSE 8080
CMD ["/bin/server"]
