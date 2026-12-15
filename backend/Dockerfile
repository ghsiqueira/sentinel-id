FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /main ./cmd/api

FROM alpine:3.22
RUN apk add --no-cache ca-certificates && adduser -D app && install -d -o app /keys
COPY --from=builder /main /usr/local/bin/sentinel-api
USER app
EXPOSE 8080
CMD ["sentinel-api"]
