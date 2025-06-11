FROM golang:1.24-alpine AS builder

WORKDIR /build

COPY . .

RUN go build -v -o / ./...

FROM scratch

COPY --from=builder /server /server

CMD ["/server"]