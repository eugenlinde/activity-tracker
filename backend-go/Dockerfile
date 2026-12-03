FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -tags timetzdata -ldflags="-s -w" -o /out/tracker .

FROM alpine:3.22
LABEL org.opencontainers.image.source=https://github.com/eugenlinde/activity-tracker
RUN apk add --no-cache ca-certificates \
    && addgroup -S app && adduser -S -G app app \
    && mkdir -p /data/media \
    && chown app:app /data/media
COPY --from=build /out/tracker /usr/local/bin/tracker
ENV STORAGE_ROOT_PATH=/data/media
USER app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/tracker"]
