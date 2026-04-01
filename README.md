# SalesTracker

`SalesTracker` - это Go-сервис для учёта записей о продажах, доходах и расходах с CRUD-операциями, аналитикой и экспортом данных.

Проект решает задачу хранения записей в PostgreSQL и расчёта агрегатов по периоду:
- сумма;
- среднее значение;
- количество записей;
- медиана;
- 90-й перцентиль;
- группировка по дням, неделям, месяцам и категориям.

## Возможности

- CRUD для записей `items`
- фильтрация списка по периоду, типу, категории и сумме
- сортировка и пагинация
- агрегированная аналитика через SQL
- grouped analytics по `day`, `week`, `month`, `category`
- экспорт записей в CSV
- Docker-конфигурация для приложения и PostgreSQL

## Стек

- Go
- PostgreSQL
- `github.com/wb-go/wbf`
- `gin` через `github.com/wb-go/wbf/ginext`
- `validator/v10` для валидации
- `squirrel` / SQL builder для построения запросов

## Архитектура

Проект разделён на несколько слоёв:

- `cmd/server` - точка входа приложения
- `internal/config` - загрузка конфигурации
- `internal/domain` - доменные модели и типы фильтров
- `internal/repository` - контракты репозиториев
- `internal/repository/postgres` - PostgreSQL-реализации репозиториев
- `internal/service` - бизнес-логика, валидация, экспорт CSV
- `internal/delivery/http` - HTTP-роутер, хендлеры и парсинг запросов
- `db/migrations` - SQL-миграции
- `db/schema` - схема для инициализации БД в Docker
- `web` - статические frontend-файлы

Текущий поток обработки запроса:

`HTTP -> handler -> service -> repository -> PostgreSQL`

## Модель данных

Основная таблица: `items`

Поля:

- `id`
- `kind` - тип записи: `income` или `expense`
- `amount` - сумма
- `occurred_at` - дата и время события
- `category` - категория
- `description` - описание
- `created_at`
- `updated_at`

## API

### Healthcheck

- `GET /healthz`
- `GET /readyz`

### Items

- `POST /api/items`
- `GET /api/items`
- `PUT /api/items/:id`
- `DELETE /api/items/:id`
- `GET /api/items/export.csv`

### Analytics

- `GET /api/analytics`
- `GET /api/analytics/grouped`

## Примеры запросов

### Создание записи

```http
POST /api/items
Content-Type: application/json

{
  "type": "income",
  "amount": 1500.50,
  "occurred_at": "2026-04-01T12:00:00Z",
  "category": "salary",
  "description": "monthly payment"
}
```

### Получение списка

```http
GET /api/items?from=2026-04-01T00:00:00Z&to=2026-04-30T23:59:59Z&type=income&sort_by=occurred_at&order=desc&limit=100&offset=0
```

Поддерживаемые query-параметры для `GET /api/items`:

- `from`
- `to`
- `type`
- `category`
- `min_amount`
- `max_amount`
- `sort_by`
- `order`
- `limit`
- `offset`

### Сводная аналитика

```http
GET /api/analytics?from=2026-04-01T00:00:00Z&to=2026-04-30T23:59:59Z&type=income
```

Ответ содержит:

- `sum`
- `avg`
- `count`
- `median`
- `p90`

### Группированная аналитика

```http
GET /api/analytics/grouped?from=2026-04-01T00:00:00Z&to=2026-04-30T23:59:59Z&group_by=day
```

Поддерживаемые значения `group_by`:

- `day`
- `week`
- `month`
- `category`

### Экспорт CSV

```http
GET /api/items/export.csv?type=expense&from=2026-04-01T00:00:00Z&to=2026-04-30T23:59:59Z
```

## Конфигурация

Конфигурация загружается из `configs/config.yaml` и может быть переопределена через переменные окружения.

Основные параметры:

- `HTTP_ADDR`
- `POSTGRES_DSN`
- `POSTGRES_MAX_POOL_SIZE`
- `POSTGRES_CONNECTION_TIMEOUT_SECS`

Пример значений по умолчанию:

```yaml
app:
  name: salestracker
  env: dev
  http:
    addr: ":8080"
  postgres:
    dsn: "postgres://postgres:postgres@localhost:5432/salestracker?sslmode=disable"
```

## Запуск локально

Перед запуском убедись, что PostgreSQL доступен и создана база `salestracker`.

### 1. Установить зависимости

```bash
go mod tidy
```

### 2. Запустить приложение

```bash
go run ./cmd/server
```

По умолчанию приложение стартует на:

```text
http://localhost:8080
```

## Запуск через Docker

```bash
docker compose up --build
```

Будут подняты сервисы:

- `app` - приложение на `http://localhost:8080`
- `db` - PostgreSQL на `localhost:5432`

При запуске контейнера PostgreSQL схема создаётся из файла:

- `db/schema/schema.sql`

## Makefile

Доступны команды:

```bash
make run
make test
make docker-up
make docker-down
```

## SQL и аналитика

Агрегации считаются на стороне PostgreSQL.

Используются SQL-функции и агрегаты:

- `SUM`
- `AVG`
- `COUNT`
- `percentile_cont(0.5)` для медианы
- `percentile_cont(0.9)` для 90-го перцентиля
- `date_trunc(...)` для grouped analytics

## Валидация

Во входных данных проверяются:

- обязательные поля
- допустимые значения `income` / `expense`
- неотрицательная сумма
- корректные диапазоны `from/to`
- корректные диапазоны `min_amount/max_amount`
- допустимые значения `group_by`, `sort order`, `limit`, `offset`

Валидация реализована через `validator/v10`.

## Текущее состояние

Сейчас в проекте уже реализовано:

- инфраструктура приложения
- подключение PostgreSQL через `wbf`
- HTTP API на `ginext`
- PostgreSQL-репозитории
- service layer
- CSV export
- health/readiness endpoints
