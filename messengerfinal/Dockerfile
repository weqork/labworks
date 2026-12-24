# Стадия сборки: здесь находятся компилятор и зависимости Go.
FROM golang:1.27.5-bookworm AS builder

WORKDIR /src

# Пока go.mod и go.sum не изменились, слой зависимостей берётся из кеша.
COPY go.mod go.sum ./
RUN go mod download

# Для HTTP-бэкенда нужны только эти исходники.
COPY cmd/ ./cmd/
COPY internal/ ./internal/

# Статический Linux-бинарник работает без библиотек сборочного образа.
RUN CGO_ENABLED=0 go build -o /out/messenger ./cmd

# Исправление 1: в конечной стадии остаются Alpine и готовый бинарник.
FROM alpine:3.25.1

WORKDIR /app

# Исправление 2: создаём обычного пользователя с постоянным UID.
RUN addgroup -S -g 10001 messenger     && adduser -S -D -H -u 10001 -G messenger messenger

COPY --from=builder /out/messenger /app/messenger

USER messenger

EXPOSE 9090

# Исправление 3: проверяем HTTP-ответ и доступ бэкенда к базе через /users.
# wget уже входит в BusyBox базового образа Alpine.
HEALTHCHECK --interval=10s --timeout=5s --start-period=20s --retries=3     CMD wget -q -T 3 -O /dev/null http://127.0.0.1:9090/users || exit 1

CMD ["/app/messenger", "-addr", "0.0.0.0:9090"]
