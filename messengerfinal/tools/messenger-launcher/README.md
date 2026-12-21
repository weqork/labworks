# Лаунчер Messenger

Исходник `main.go` хранится отдельно от HTTP-бэкенда (`cmd/`) и лаунчера PostgreSQL (`tools/postgres-launcher/`). Готовый `Start-Messenger.exe` остаётся в корне `messengerfinal`.

## Сборка

Из папки `messengerfinal`, после остановки старых экземпляров:

```powershell
go build -o messenger-postgres.exe ./cmd
go build -o Start-Messenger.exe ./tools/messenger-launcher
```

## Запуск

1. Дважды щёлкнуть `Start-PostgreSQL.exe` и подтвердить успешный запуск общей базы.
2. Дважды щёлкнуть `Start-Messenger.exe`. Он загружает параметры PostgreSQL из `.env`, запускает два экземпляра `messenger-postgres.exe` на `127.0.0.1:9091` и `127.0.0.1:9092`, проверяет HTTP 200 и их заголовки `X-Backend`.
3. Оставить оба окна открытыми. Nginx должен быть запущен отдельно и отдавать статику из `www`, а API проксировать к этим двум адресам.
4. Для проверки отказоустойчивости остановить один бэкенд через Ctrl+C в его окне (или закрыть соответствующее окно) и выполнить запрос через nginx.

Не добавляйте `.env`, каталог данных PostgreSQL и журналы в Git.
