# ---- build ----
FROM golang:1.26-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ride-service ./cmd/server

# ---- run ----
FROM alpine:3.21
RUN adduser -D -u 10001 app
COPY --from=build /out/ride-service /usr/local/bin/ride-service
USER app
EXPOSE 8080
ENTRYPOINT ["ride-service"]
