FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.18

RUN apk add --no-cache ca-certificates
WORKDIR /

RUN addgroup -S appgroup && adduser -S appuser -G appgroup

COPY --from=builder /out/server /server
RUN chown appuser:appgroup /server
USER appuser

ENV PORT=8080
EXPOSE 8080

CMD ["/server"]
