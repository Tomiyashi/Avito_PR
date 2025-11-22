FROM golang:1.25.1 AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o pvz ./cmd/server

FROM gcr.io/distroless/base-debian12

WORKDIR /app
COPY --from=build /app/pvz ./pvz

ENV HTTP_PORT=8080
EXPOSE 8080

ENTRYPOINT ["./pvz"]

