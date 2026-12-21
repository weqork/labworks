#!/usr/bin/env bash
# Проверки лабы 1. Запускать через Git Bash при работающих nginx и двух бэкендах.
set -u
set -o pipefail

CERT="${CERT:-/f/nginx-1.31.11/conf/certs/messenger.crt}"
ADMIN_USER="${ADMIN_USER:-admin}"
FAILED=0
TEMP_DIR="$(mktemp -d)" || exit 1
trap 'rm -rf -- "$TEMP_DIR"' EXIT

if [[ ! -f "$CERT" ]]; then
    printf 'Не найден сертификат: %s\n' "$CERT"
    exit 1
fi

# Выполняет GET и сохраняет заголовки и тело для последующих проверок.
request() {
    local expected="$1"
    local url="$2"
    shift 2
    STATUS="$(curl --noproxy '*' --cacert "$CERT" --connect-timeout 3 --max-time 10 \
        -sS -D "$TEMP_DIR/headers" -o "$TEMP_DIR/body" -w '%{http_code}' "$@" "$url")"
    local result=$?
    printf '%s -> %s (ожидается %s)\n' "$url" "$STATUS" "$expected"
    if (( result != 0 )) || [[ "$STATUS" != "$expected" ]]; then
        FAILED=$((FAILED + 1))
        return 1
    fi
}

# Проверяет содержимое ответа и печатает подтверждение для отчёта.
require_text() {
    local file="$1"
    local expected="$2"
    local description="${3:-Найден ожидаемый текст}"

    if ! grep -Fq -- "$expected" "$file"; then
        printf 'ОШИБКА: не найден текст %s\n' "$expected"
        FAILED=$((FAILED + 1))
        return 1
    fi

    printf 'ПОДТВЕРЖДЕНО: %s\n' "$description"
    printf '  %s\n' "$expected"
}

# Извлекает идентификатор бэкенда из последнего ответа.
backend() {
    awk 'tolower($1) == "x-backend:" {gsub("\r", "", $2); print $2}' "$TEMP_DIR/headers"
}

printf '\nHTTP -> HTTPS\n'
request 301 'http://messenger.local/api/users?check=redirect'
tr -d '\r' < "$TEMP_DIR/headers" > "$TEMP_DIR/headers-clean"
require_text "$TEMP_DIR/headers-clean" 'Location: https://messenger.local/api/users?check=redirect' 'Редирект ведёт на HTTPS и сохраняет путь и параметры'

printf '\nВиртуальные хосты и статические файлы\n'
request 200 'https://messenger.local/'
require_text "$TEMP_DIR/body" '<div id="root"></div>' 'messenger.local отдаёт HTML React-приложения'
request 200 'https://docs.local/'
require_text "$TEMP_DIR/body" 'Это отдельный виртуальный хост docs.local.' 'docs.local отдаёт страницу документации'
request 404 'https://docs.local/assets/index-7c63cab9.js'
request 404 'https://docs.local/api/users'
request 200 'https://messenger.local/login'

printf '\nAlias /docs/\n'
request 200 'https://messenger.local/docs/guide.html'
require_text "$TEMP_DIR/body" 'Руководство пользователя'
request 200 'https://messenger.local/docs/'
require_text "$TEMP_DIR/body" 'Руководство пользователя'

printf '\nСобственная страница 404\n'
for host in messenger.local docs.local; do
    request 404 "https://$host/missing-lab-page"
    require_text "$TEMP_DIR/body" '202 × 2 — Not Found' "Сайт $host отдаёт собственную страницу ошибки"
done

printf '\nЗащита /admin без пароля\n'
for path in /admin /admin/ /admin/index.html; do
    request 401 "https://messenger.local$path"
    require_text "$TEMP_DIR/headers" 'WWW-Authenticate: Basic realm="Enigma Messenger Admin"'
done
printf '\nПроверка с паролем. Введи пароль %s по запросу curl.\n' "$ADMIN_USER"
request 200 'https://messenger.local/admin' --user "$ADMIN_USER"
require_text "$TEMP_DIR/body" 'Панель администратора'

printf '\nБалансировка: оба бэкенда должны быть запущены. Закрой вкладку мессенджера.\n'
sleep 12
seen_first=0
seen_second=0
for attempt in 1 2 3 4 5 6; do
    request 200 'https://messenger.local/api/users'
    id="$(backend)"
    printf 'X-Backend: %s\n' "$id"
    case "$id" in
        127.0.0.1:9091) seen_first=1 ;;
        127.0.0.1:9092) seen_second=1 ;;
        *) FAILED=$((FAILED + 1)) ;;
    esac
    sleep 1
done
if (( seen_first == 0 || seen_second == 0 )); then
    printf 'ОШИБКА: ответы получены не от обоих бэкендов.\n'
    FAILED=$((FAILED + 1))
fi

printf '\nОграничение частоты: 60 запросов, до 30 одновременно\n'
sleep 3
if ! curl --noproxy '*' --cacert "$CERT" --connect-timeout 3 --max-time 10 \
    --parallel --parallel-max 30 -sS -o "$TEMP_DIR/rate-#1.body" \
    -w '%{http_code}\n' 'https://messenger.local/api/users?test=[1-60]' > "$TEMP_DIR/rate-codes"; then
    FAILED=$((FAILED + 1))
fi
sort "$TEMP_DIR/rate-codes" | uniq -c
require_text "$TEMP_DIR/rate-codes" '429'
if grep -Ev '^(200|429)$' "$TEMP_DIR/rate-codes"; then
    printf 'ОШИБКА: при нагрузке появились неожиданные статусы.\n'
    FAILED=$((FAILED + 1))
fi

printf '\nОтказоустойчивость\n'
printf 'Останови только бэкенд 9091 через Ctrl+C. Оставь 9092 и PostgreSQL работающими.\n'
read -r -p 'Нажми Enter после остановки 9091: ' _
if curl --noproxy '*' --connect-timeout 2 --max-time 3 -sS \
    -o /dev/null 'http://127.0.0.1:9091/users'; then
    printf 'ОШИБКА: порт 9091 всё ещё отвечает.\n'
    FAILED=$((FAILED + 1))
else
    printf 'Прямое обращение к 9091 недоступно, как и ожидалось.\n'
fi
# Даём восстановиться лимиту после нагрузочной проверки.
sleep 3
for attempt in 1 2 3 4; do
    request 200 'https://messenger.local/api/users'
    id="$(backend)"
    printf 'X-Backend: %s\n' "$id"
    if [[ "$id" != '127.0.0.1:9092' ]]; then
        FAILED=$((FAILED + 1))
    fi
    sleep 1
done

printf '\nПроверки завершены. Число ошибок: %s\n' "$FAILED"
printf 'Для восстановления двух экземпляров останови 9092 и снова запусти лаунчер.\n'
if (( FAILED > 0 )); then
    exit 1
fi
