FROM golang:1.24.5-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN go mod tidy && CGO_ENABLED=0 go build -trimpath -o /out/api ./cmd/api && CGO_ENABLED=0 go build -trimpath -o /out/seed ./cmd/seed && CGO_ENABLED=0 go build -trimpath -o /out/migrate ./cmd/migrate
FROM alpine:3.22
RUN apk add --no-cache ca-certificates && addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=build /out/ /usr/local/bin/
COPY migrations ./migrations
COPY seed ./seed
USER app
EXPOSE 8080
CMD ["api"]
