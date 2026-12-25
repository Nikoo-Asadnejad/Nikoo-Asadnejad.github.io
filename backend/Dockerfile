FROM golang:1.24.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go mod tidy && CGO_ENABLED=0 go build -trimpath -o /out/api ./cmd/api && CGO_ENABLED=0 go build -trimpath -o /out/seed ./cmd/seed && CGO_ENABLED=0 go build -trimpath -o /out/migrate ./cmd/migrate && CGO_ENABLED=0 go build -trimpath -o /out/bootstrap-admin ./cmd/bootstrap-admin
FROM alpine:3.22 AS initialize
RUN apk add --no-cache ca-certificates openssl postgresql-client
WORKDIR /app
COPY --from=build /out/ /usr/local/bin/
COPY migrations ./migrations
COPY seed ./seed
COPY docker/initialize-local.sh ./docker/initialize-local.sh
CMD ["sh", "/app/docker/initialize-local.sh"]

FROM alpine:3.22 AS runtime
RUN apk add --no-cache ca-certificates && addgroup -S app && adduser -S -G app app && mkdir -p /var/lib/portfolio-assets && chown app:app /var/lib/portfolio-assets
WORKDIR /app
COPY --from=build /out/ /usr/local/bin/
COPY migrations ./migrations
COPY seed ./seed
COPY docker/run-local-api.sh ./docker/run-local-api.sh
USER app
EXPOSE 8080
CMD ["api"]
