# Uma imagem só: a API em Go entrega também o site já compilado.
FROM node:22-alpine AS web
WORKDIR /web
COPY frontend/package*.json ./
RUN npm ci
COPY frontend ./
RUN npm run build

FROM golang:1.26-alpine AS api
WORKDIR /api
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /sentinel-id ./cmd/api

FROM alpine:3.22
RUN apk add --no-cache ca-certificates && adduser -D app
COPY --from=api /sentinel-id /usr/local/bin/
COPY --from=web /web/dist /web
ENV WEB_DIR=/web GIN_MODE=release
USER app
EXPOSE 8080
CMD ["sentinel-id"]
