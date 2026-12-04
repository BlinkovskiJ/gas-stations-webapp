# gas-stations-webapp — Интерактивная карта газозаправочных станций

Веб-приложение с интерактивной картой Google Maps, сервисом на Go, клиентским приложением на React JS, веб-сервером Nginx и базой данных MySQL 8.4 в Docker Compose.

## Сервисы

- `web` — веб-сервер Nginx (порт `8080`), раздача интерфейса и проксирование `/api/`
- `frontend` — клиентское SPA-приложение на React JS + Vite + Leaflet (слои Google Maps)
- `backend` — REST API на Go (`net/http`, DI-контейнер, Event Bus, слой репозиториев)
- `db` — СУБД MySQL 8.4 с таблицами `gas_stations` и `station_events`

## Настройка окружения и запуск

Перед первым запуском скопируйте шаблон переменных окружения и задайте свои пароли в `.env`:

```powershell
Copy-Item .env.example .env
docker compose up -d --build
```

Приложение доступно по адресу `http://localhost:8080`.

## Тестирование модулей

```powershell
docker build --target test -t gas-backend-test ./backend
docker build --target test -t gas-frontend-test ./frontend
```
