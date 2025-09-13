FROM gcr.io/distroless/static-debian12 as prod

WORKDIR /app

COPY ./app /app/app
COPY config /app/config

ENTRYPOINT ["/app/app", "--config", "/app/config/config.yaml"]

FROM golang:1.24.3-alpine3.21 AS dev

RUN go install github.com/air-verse/air@latest

EXPOSE 8443