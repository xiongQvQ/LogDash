FROM node:22-alpine AS frontend
WORKDIR /src
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.24-alpine AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /src/dist ./web/dist
RUN CGO_ENABLED=0 go build -ldflags="-s -w -X main.version=$(git describe --tags --always 2>/dev/null || echo 'dev')" -o /logdash ./cmd/logdash

FROM alpine:3.21
RUN adduser -D -h /data logdash && apk add --no-cache ca-certificates tzdata
COPY --from=backend /logdash /usr/local/bin/logdash
USER logdash
WORKDIR /data
VOLUME /data
EXPOSE 8080
ENV LOGDASH_DB_PATH=/data/logdash.db
ENV LOGDASH_LISTEN_ADDR=:8080
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://localhost:8080/api/v1/health || exit 1
ENTRYPOINT ["/usr/local/bin/logdash"]
