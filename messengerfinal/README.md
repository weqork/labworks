# Enigma Messenger

Go-сервер с Echo и React-интерфейсом. Аккаунты, хеши паролей и история сообщений хранятся в PostgreSQL.

## Запуск

В текущей версии для лабы 1 интерфейс обслуживает nginx. Полная подготовка и запуск описаны в [корневом README](../README.md).

1. Запустите `Start-PostgreSQL.exe`. При первом запуске он создаёт локальную базу и `.env`.
2. Запустите `Start-Messenger.exe`. Он открывает два окна API на портах 9091 и 9092, используя общую PostgreSQL.
3. Запустите nginx с конфигурацией из `../nginx/nginx.conf` и откройте [https://messenger.local](https://messenger.local).

Бэкенды запускаются без `-web`. Nginx отдаёт каталог `www` и проксирует `/api/` к существующим маршрутам Go `/users`, `/registration` и `/msg/:to`.

Для остановки бэкендов нажмите Ctrl+C в обоих окнах. Для остановки базы используйте `Stop-PostgreSQL.exe`.

## Сборка

Из этой папки в `cmd` с Go в PATH выполните:

```cmd
go build -o messenger-postgres.exe ./cmd
go build -o Start-Messenger.exe ./tools/messenger-launcher
go build -o Start-PostgreSQL.exe -ldflags "-H=windowsgui" ./tools/postgres-launcher
```

Перед пересборкой закройте соответствующие работающие программы. Генератор сертификата запускается командой `go run ./tools/certgen`.

Каталог `data`, файл `.env` и журналы создаются локально. Они исключены из Git.
