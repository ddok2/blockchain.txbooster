FROM golang:1.16-alpine

MAINTAINER Sungyub NA <syna@nuritelecom.com>
WORKDIR /go/src/blockchain.txbooster

COPY . .
COPY .env.example .env

RUN CGO_ENABLED=0 go build cmd/main.go
EXPOSE 8080

CMD ["./main"]
