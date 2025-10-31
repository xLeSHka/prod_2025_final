FROM golang:1.24-alpine3.21 as BUILDER

RUN apk --no-cache add ca-certificates gcc g++ libc-dev
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .



RUN go build -o adverse_manager ./cmd/main/main.go

FROM alpine:3.21 as RUNNER
#RUN #apk --no-cache add ca-certificates

WORKDIR /app

COPY migrations migrations
COPY --from=BUILDER /app/adverse_manager ./

CMD ["./adverse_manager"]