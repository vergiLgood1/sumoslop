FROM migrate/migrate:v4.18.3 AS migrate

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server

FROM alpine:3.22
RUN adduser -D -u 10001 app
COPY --from=build /out/server /server
COPY --from=migrate /usr/local/bin/migrate /usr/local/bin/migrate
COPY migrations /migrations
COPY scripts/start.sh /start.sh
RUN chmod +x /start.sh
USER app
EXPOSE 8080
ENTRYPOINT ["/start.sh"]
