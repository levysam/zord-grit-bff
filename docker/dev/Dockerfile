
FROM golang:1.24-alpine

ENV GO111MODULE=on

WORKDIR /app
RUN apk add git

COPY . .

RUN go mod download
RUN go install github.com/air-verse/air@v1.61.1
RUN go install github.com/swaggo/swag/cmd/swag@v1.16.4
RUN apk add build-base

CMD ["air", "http"]
