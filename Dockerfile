FROM golang:1.25-alpine AS build

WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o stress-test /app/cmd/stress-test/main.go

FROM scratch
WORKDIR /app

COPY --from=build /app/stress-test .
ENTRYPOINT ["./stress-test"]
