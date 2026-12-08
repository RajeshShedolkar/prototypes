
FROM golang:alpine

WORKDIR /app

COPY main.go .

RUN go mod init rpc-demo && go build -o rpc-demo main.go

CMD ["./rpc-demo", "server"]
