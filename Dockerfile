FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -o /taiga-market .
FROM alpine:3.22
WORKDIR /app
COPY --from=build /taiga-market ./taiga-market
COPY static ./static
EXPOSE 8080
CMD ["./taiga-market"]
