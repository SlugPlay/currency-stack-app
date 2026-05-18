FROM golang:1.26-alpine@sha256:c2a1f7b2095d046ae14b286b18413a05bb82c9bca9b25fe7ff5efef0f0826166 as builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN /bin/sh ./build/static-curl/build.sh && \
    mv /tmp/release/curl* /tmp/release/curl

RUN CGO_ENABLED=0 GOOS=linux go build -o main ./main.go

FROM alpine:3.22

WORKDIR /app

COPY --from=builder /src/main .
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /tmp/release/curl /bin/curl

CMD ["./main"]