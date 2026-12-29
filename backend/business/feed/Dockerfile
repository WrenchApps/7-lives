FROM golang:1.25-alpine AS build
WORKDIR /src
RUN apk add --no-cache git
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go test ./... && CGO_ENABLED=0 go build -o /feed ./cmd/api && mkdir -p /media-feed/objects
FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build --chown=65532:65532 /media-feed /media-feed
COPY --from=build /feed /feed
USER 65532
ENTRYPOINT ["/feed"]
