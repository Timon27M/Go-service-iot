# ---------- build stage ----------
FROM golang:1.27-alpine AS builder

WORKDIR /src

# кэшируем зависимости
COPY go.mod go.sum ./
RUN go mod download

# копируем исходники и собираем статический бинарь
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# ---------- runtime stage ----------
FROM alpine:3.20

RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=builder /out/server /app/server

EXPOSE 8080

ENTRYPOINT ["/app/server"]