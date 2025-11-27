FROM golang:1.24 AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o /score ./cmd/score

FROM gcr.io/distroless/base-debian12

COPY --from=build /score /score

EXPOSE 50052

ENTRYPOINT ["/score"]
