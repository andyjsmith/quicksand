FROM golang:1.24-alpine AS builder

WORKDIR /build

# pre-copy/cache go.mod for pre-downloading dependencies and only redownloading them in subsequent builds if they change
COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .
RUN go build -v -o / ./...

FROM scratch

COPY --from=builder /server /server

CMD ["/server"]