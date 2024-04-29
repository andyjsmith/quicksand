FROM golang:1.22-alpine

WORKDIR /build

# COPY ca.crt /etc/ssl/certs/ca-cert-yourca.pem
# RUN update-ca-certificates

# # pre-copy/cache go.mod for pre-downloading dependencies and only redownloading them in subsequent builds if they change
# COPY go.mod go.sum ./
# RUN go mod download && go mod verify && mkdir -p /dashboard

# COPY . .
# RUN go build -v -o /dashboard ./...

# CMD ["/dashboard/dashboard-api"]

CMD sleep infinity