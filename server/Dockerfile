FROM golang:1.23 AS builder

WORKDIR /app

ENV CGO_ENABLED 0
ENV GOOS linux
ENV GO11MODULE on

COPY ./server/ .

RUN go mod download
RUN go build -o server ./cmd/glo.bo/main.go

FROM alpine:latest

WORKDIR /usr/bin

COPY --from=builder /app/server .

CMD [ "server" ]