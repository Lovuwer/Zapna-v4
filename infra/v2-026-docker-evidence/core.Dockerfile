FROM golang:1.26.4-alpine AS build

WORKDIR /src/services/core
COPY services/core/go.mod services/core/go.sum ./
RUN go mod download
COPY services/core ./
RUN CGO_ENABLED=0 go build -o /out/zapna-core ./cmd/core

FROM alpine:3.22
RUN apk add --no-cache ca-certificates wget
COPY --from=build /out/zapna-core /usr/local/bin/zapna-core
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/zapna-core"]
