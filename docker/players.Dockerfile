FROM golang:1.24 AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o /players ./cmd/players

FROM gcr.io/distroless/base-debian12

COPY --from=build /players /players

EXPOSE 50051

ENTRYPOINT ["/players"]
