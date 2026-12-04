FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags='-s -w' -o /out/shadowtwin-pro .

FROM alpine:3.21
RUN addgroup -S app && adduser -S -G app app && mkdir -p /var/data && chown -R app:app /var/data
WORKDIR /app
COPY --from=build /out/shadowtwin-pro /app/shadowtwin-pro
USER app
ENV PORT=10000 TRUST_PROXY_TLS=true
EXPOSE 10000
CMD ["/app/shadowtwin-pro", "-addr", "0.0.0.0:10000", "-data", "/var/data/state.json"]
