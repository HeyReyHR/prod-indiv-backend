# Архитектура платформы

## C4 Уровень 1 — Системный контекст
## C4 Уровень 2 — Контейнеры
## C4 Уровень 3 — Компоненты (API, критический путь) 
Все лежит в excalidraw файле, откройте его на сайте excalidraw
---

## Карта репозитория

### Точки входа

| Путь | Назначение |
|---|---|
| `cmd/app/main.go` | Точка входа бинарника |
| `internal/app/app.go` | Инициализация приложения: HTTP сервер, воркер гардрейлов, создание admin-пользователя |
| `internal/app/di.go` | DI-контейнер — граф зависимостей |
| `api/lotty/v1/openapi.yaml` | Спецификация API (источник истины) |
| `api/lotty/v1/gen/` | Авто-сгенерированный код сервера (ogen) — не редактировать вручную |
| `deploy/docker-compose.yaml` | Инфраструктура: Postgres, Redis, ClickHouse, Grafana, App |
| `deploy/.env` | Переменные окружения (порты, учётные данные, параметры) |
| `migrations/` | Миграции PostgreSQL (goose) |
| `migrations/clickhouse/` | DDL-миграции ClickHouse |

### Критический путь: `POST /decide`

```
internal/api/lotty/v1/decisions.go      ← HTTP обработчик
internal/service/decisions/decide.go    ← логика оркестрации
internal/repository/decisions/          ← Redis кэш (get/store решение, активные эксп.)
internal/repository/features/           ← поиск feature flag в PG
internal/repository/experiments/        ← поиск эксперимента в PG
platform/hash/                          ← FNV хэш, Jump Hash, выбор варианта
platform/dsl/cel/                       ← вычислитель CEL-выражений таргетинга
```

### Критический путь: `POST /events`

```
internal/api/lotty/v1/events.go         ← HTTP обработчик
internal/service/events/send.go         ← валидация, идемпотентность, маршрутизация
internal/repository/events/insert.go    ← вставка в ClickHouse
internal/repository/idempotency/        ← дедупликация через Redis
internal/repository/event_library/      ← проверка библиотеки событий в PG
```

### Критический путь: Отчётность

```
internal/api/lotty/v1/reporting.go                    ← HTTP обработчик
internal/service/reporting/                           ← сервисный слой
internal/repository/reporting/get_metric_results.go   ← агрегация метрик в ClickHouse
internal/repository/reporting/get_variants_summary.go ← счётчики экспозиций в ClickHouse
internal/repository/reporting/get_timeline.go         ← временные ряды в ClickHouse
```

### Критический путь: Гардрейлы (фоновый воркер)

```
internal/service/guardrails/guardrail.go              ← cron-воркер, вычисление DSL
internal/repository/guardrails/get_metric_value.go    ← запрос скользящего окна в ClickHouse
internal/repository/guardrails/insert_breach.go       ← запись нарушения в ClickHouse
```

### Ключевые ограничения и упрощения

| Ограничение                                                                    | Где проявляется                                                                         |
|--------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------|
| Максимум 1 активный эксперимент на feature key одновременно                    | Уникальный частичный индекс в `migrations/0217262_create_experiments.sql`               |
| Редактирование эксперимента доступно только в статусе `draft`                  | `internal/service/experiments/update.go`                                                |
| Стикинесс решений: Redis TTL 24ч                                               | `internal/config/env/cache_ttl.go`, переменная `DECISION_CACHE_TTL`                     |
| Защита от усталости: по умолчанию 5 одновременных экспериментов на пользователя | Переменная окружения `FATIGUE_PROTECTION_CAP`                                           |
| Минимальный порог событий до срабатывания гардрейла                            | Переменная окружения `GUARDRAIL_EVENT_AMOUNT`                                           |
| Интервал проверки гардрейлов                                                   | Переменная окружения `GUARDRAIL_CHECK_INTERVAL`                                         |
| Properties и variant имеют типы bool string и int                              | Request body variant для создания/обновления experiments, /decide, /events в properties |
| ID вариантов — snake-case строки, задаются клиентом                            | Поле `variants[].id` в `CreateExperimentRequest`                                        |
| Используется CEL синтаксис                                                     | DSL выражения                                                                           |
| Нету priority для разруливания конфликтов                                      | Поле `priority` в `CreateExperimentRequest`                                             |

## СПРАВКА ПО DSL CEL СИНТАКСИСУ
Базовые конструкции
Литералы:
Логические: true, false
Целые: 0, 1, 42
Вещественные: 1.0, 3.14
Строки: "text"

Переменные: идентификаторы вида name, resource, request.auth.claims.group (доступ к полям через .)._

### Операторы
Арифметика: +, -, *, /, %.
Сравнение: ==, !=, <, <=, >, >=.
Логика: !a, a && b, a || b
Унарный минус: -x.
Оператор in: x in list или key in map.
Условный оператор: cond ? if_true : if_false.

Пример:
text
age >= 18 && country == "DE"
### Функции и методы
#### Функции вызываются как fn(arg1, arg2).
#### Любая функция может быть вызвана как метод: obj.fn(arg) эквивалентно fn(obj, arg).
Типичные string-функции (зависят от окружения, но общий стиль такой):
x.contains(y)
x.startsWith(y)
x.endsWith(y)
x.matches(pattern).

Пример:
text
request.path.startsWith("/api/") && request.method == "GET"
### Макросы (итерация по коллекциям)
#### CEL поддерживает макросы для работы со списками и картами: has, all, exists, exists_one, map, filter.

has(obj.field) — проверка, задано ли поле (особенно актуально для protobuf).
list.all(x, x > 0) — все элементы удовлетворяют предикату.
list.exists(x, x == 10) — есть хотя бы один элемент.
list.exists_one(x, x == 10) — ровно один элемент.
list.map(x, x * 2) — проекция списка.
list.filter(x, x > 0) — фильтрация списка