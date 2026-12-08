# shop

Стартовый шаблон к документу «ТЗ на интернет магазин». Это этап 2: процесс читает `.env` и отвечает на `GET /health`. Подключения к Postgres и Redis в коде ещё нет, их добавляет ученик по ТЗ.

```
cp .env.example .env
go run ./cmd/api
```

В другом терминале:

```
curl -sS http://localhost:8080/health
```

Ожидается `{"status":"ok"}`. Остановка сервера — Ctrl+C.

Postgres и Redis из `docker-compose.yml` понадобятся со следующего этапа:

```
docker compose up -d
```
