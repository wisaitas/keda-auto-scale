FROM golang:1.25-alpine AS builder 

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download && go mod verify

COPY . .
    
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o appv2 cmd/appv2/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/appv2 .

CMD ["./appv2"]