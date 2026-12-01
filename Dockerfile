FROM golang:1.23-alpine as build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG APP=api # cho phép build cả API và worker từ cùng một Dockerfile.

RUN CGO_ENABLED=0 GOOS=linux \
    go build -trimpath \
    -ldflag="-s -w" \
    -o /out/app ./cmd/${APP}

FROM alpine:3.21

RUN apk add --no-cache ca-certificates \
    && addgroup -S app \
    && adduser -S -6 app

WORKDIR /app

COPY --from=builder /out/app /app/app
COPY --from=builder /src/configs /app/configs

USER app

ENTRYPOINT [ "/app/app" ]
