# Room Booking Service

Сервис бронирования переговорок на Go + Postgres.

Что есть в проекте:
- обязательные API из [`api.yaml`](api.yaml)
- логирование запуска и HTTP-запросов через `slog`
- `docker-compose` для сервиса и БД
- отдельная PostgreSQL БД для e2e-тестов
- доп. auth: `/register` и `/login`
- мок-конференц-сервис для `createConferenceLink`
- `Makefile`
- swagger-аннотации и сгенерированные файлы в `docs/swagger`
- CLI для нагрузочного теста

## Запуск

Запуск выполняется через `docker-compose.yaml` (сервис доступен на `http://localhost:8080`).

```bash
make up
```

## .env и переменные окружения

Запуск не требует дополнительных переменных окружения: в `docker-compose.yaml` везде используются дефолтные значения.

При желании можно переопределить настройки, скопировав `.env.example` в `.env`.

## Тесты

Для e2e используется отдельная БД:
- основная БД: `localhost:5432 / room_booking`
- e2e БД: `localhost:5433 / room_booking_e2e`

Миграции поднимаются самим Docker через shell-скрипт из `scripts/init-db.sh`.

## Swagger

Swagger-аннотации добавлены в handlers. Swagger-документация лежит в `docs/swagger/`:
- `docs/swagger/swagger.yaml`
- `docs/swagger/swagger.json`

Swagger UI доступен после запуска сервиса по адресу: `http://localhost:8080/swagger/`.

Чтобы сгенерировать/обновить swagger-документацию:
1. Установить `swag`:
   ```bash
   go install github.com/swaggo/swag/cmd/swag@latest
   ```
2. Запустить генерацию из корня репозитория:
   ```bash
   swag init -g cmd/service/main.go -o docs/swagger
   ```

В результате обновятся следующие файлы:
- `docs/swagger/docs.go`
- `docs/swagger/swagger.yaml`
- `docs/swagger/swagger.json`

## Нагрузочное тестирование

CLI:

```bash
go run ./cmd/loadtest --base-url http://localhost:8080 --room-id <ROOM_ID> --date <YYYY-MM-DD> --token <JWT>
```

Краткий отчёт лежит в `docs/loadtest-report.md`.

## Принятые решения

### Генерация слотов
Слоты формируются системой **по расписанию при запросе списка доступных слотов**: `GET /rooms/{roomId}/slots/list?date=YYYY-MM-DD`. Генерация выполняется лениво и только для запрошенной даты, что соответствует нагруженному эндпоинту и не требует предварительного создания всех слотов на будущее.

`slotId` стабилен: для одной комнаты и интервала слота есть уникальность в БД `(room_id, start_at, end_at)`, а при повторной генерации используется `ON CONFLICT DO NOTHING`, поэтому один и тот же интервал получает один и тот же UUID и его можно стабильно бронировать.

Conference link создаётся только если пользователь передал `createConferenceLink=true`. В проекте используется детерминированный mock provider: он не делает реальный внешний HTTP-вызов, но сохраняет поведение отдельного внешнего сервиса через выделенный интерфейс. Если mock provider вернёт ошибку, бронь не создаётся.
