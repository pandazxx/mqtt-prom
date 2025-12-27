FROM golang:1.21-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -o /out/mqtt-prom-bridge ./cmd/bridge

FROM alpine:3.19
RUN adduser -D -g '' app
USER app
COPY --from=build /out/mqtt-prom-bridge /usr/local/bin/mqtt-prom-bridge
EXPOSE 9100
ENTRYPOINT ["/usr/local/bin/mqtt-prom-bridge"]
