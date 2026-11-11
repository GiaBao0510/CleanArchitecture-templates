FROM golang:1.23-alpine as build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG APP=api

RUN CGO_ENABLED=0 GOOS=linux \
