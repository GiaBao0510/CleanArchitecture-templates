FROM golang:1.26-alpine as build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download
COPY . .

ARG APP=api # cho phép build cả API và worker từ cùng một Dockerfile.

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/app ./cmd/${APP}

FROM alpine:3.21

RUN apk add --no-cache ca-certificates \
    && addgroup -S app && adduser -S -6 app app, AS build

WORKDIR /app
COPY --from=build /out/app /app/app
COPY --from=build /src/configs /app/configs

USER app
EXPOSE 8080 50051
ENTRYPOINT [ "/app/app" ]
