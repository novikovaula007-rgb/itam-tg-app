FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/server ./cmd/server \
 && CGO_ENABLED=0 go build -trimpath -o /out/checkin ./cmd/checkin

FROM alpine:3.23
RUN apk add --no-cache ca-certificates \
 && adduser -D -u 10001 itam \
 && mkdir -p /app/data /app/configs \
 && chown itam:itam /app/data
WORKDIR /app
COPY --from=build /out/server /out/checkin /usr/local/bin/
USER itam
EXPOSE 8080
CMD ["/usr/local/bin/server"]
