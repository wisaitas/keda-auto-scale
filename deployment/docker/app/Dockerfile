FROM golang:1.25-alpine AS builder 

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download && go mod verify

COPY . .

RUN go build -o main main.go

FROM alpine:latest