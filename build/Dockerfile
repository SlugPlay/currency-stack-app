FROM golang:1.26-alpine@sha256:c8fe9eb001d3a0ae74c71fc47fa9c2e4b4fb455b6cffeb3623ff756549f237ec as builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN /bin/sh ./build/static-curl/build.sh && \
    mv /tmp/release/curl* /tmp/release/curl

RUN CGO_ENABLED=0 GOOS=linux go build -o main ./main.go

FROM scratch

WORKDIR /app

COPY --from=builder /src/main .
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /tmp/release/curl /bin/curl

CMD ["./main"]
