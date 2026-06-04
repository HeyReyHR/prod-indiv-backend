# PROD 2026 - Backend


# `/decide` — Load Test Report & Optimization History

## Сервис

**ab-service** — A/B тестирование, ручка `/decide`.  
Принимает `subject_id` + `feature_key` + атрибуты, возвращает решение (какой вариант эксперимента показать юзеру).

**Стек:** Go · PostgreSQL · Redis · Docker Compose  
**Инфра (локально):** app `2 CPU / 1GB`, postgres `3 CPU / 4GB`, redis `1 CPU / 4GB`

---

## Pipeline `/decide`

| Шаг | Описание |
|-----|----------|
| 1 | `check_cache` — проверка Redis на готовое решение |
| 2 | `fetch_config` — получение контекста эксперимента |
| 3 | `fatigue_protection` — лимит активных экспериментов на юзера |
| 4 | `conflict_resolution` — jump hash по conflict domain |
| 5 | `targeting_evaluation` — CEL expression |
| 6 | `selection_logic` — allocation + variant selection |
| 7 | `store_results` — async fire & forget в Redis |

---

## Оптимизации

### 1. Схлопывание N PostgreSQL запросов → 1

**До:** шаги 2–4 делали отдельные запросы в постгрес — feature flag, experiment, conflict domain IDs.

**После:** один большой JOIN-запрос возвращает всё необходимое для расчёта:

```sql
SELECT f.key, f.default_value,
       e.id, e.name, e.allocation_percentage,
       e.targeting_expression, e.conflict_domain,
       jsonb_agg(variants) AS variants_json,
       array_agg(conflict_experiments.id) AS conflict_domain_ids
FROM feature_flags f
LEFT JOIN experiments e ON e.feature_key = f.key AND e.status = $1
WHERE f.key = $2
```

**Результат:** с ~200ms на постгрес → единственный запрос за ~2мс.

---

### 2. In-Memory кеш для `GetEvaluationContext`

**Проблема:** контекст эксперимента (`EvaluationContext`) — это данные платформы, одинаковые для всех юзеров. Каждый запрос ходил в постгрес.

**Решение:** `map[string]*EvaluationContext` + `sync.RWMutex` на уровне репозитория.

```go
type repository struct {
    // ...
    contextCache   map[string]*model.EvaluationContext
    contextCacheMu sync.RWMutex
}
```

`RWMutex` выбран вместо `sync.Map` потому что:
- ключей мало (= количество feature flags)
- reads >> writes
- инвалидация редкая

Инвалидация точечная — при изменении эксперимента/фичи через `InvalidateContext(featureKey)`.

**Результат:** `fetch_config` из ~2мс → **микросекунды**. Постгрес под нагрузкой вообще не задействован.

---

### 3. Redis Pipeline для `store_results`

**До:** 4–5 отдельных Redis команд на каждое сохранение решения.

**После:** все операции в одном pipeline через единый коннект:

```go
r.asyncCache.Pipeline(ctx, func(p cache.Pipeliner) error {
    p.SetWithTTL(decisionKey, data, r.decisionTTL)
    p.SAdd(indexKey, decisionKey)
    p.Expire(indexKey, r.decisionTTL)
    p.SAdd(userKey, experimentId)
    p.Expire(userKey, r.userExperimentsTTL)
    return nil
})
```

Store вынесен в `go func()` — fire & forget, не блокирует ответ.

---

### 4. Исправление load test — пул юзеров

**Проблема:** изначально каждая итерация генерировала новый `uuidv4()` → Redis hit rate ~29%, тест гонял cache miss сценарий.

**После:** пул из 10 000 юзеров генерируется один раз в `setup()`:

```javascript
export function setup() {
    return Array.from({ length: 10000 }, () => uuidv4());
}
```

**Результат:** Redis hit rate вырос с **29% → 99.3%**.

---

## Результаты нагрузочного тестирования

### Конфигурация теста (k6)

```
Stage 1: 0 → 1000 VU за 30s, держим 2m
Stage 2: 1000 → 5000 VU за 1m, держим 2m
Cooldown: 5000 → 0 за 30s
```

Каждый VU делает **1–4 запроса** на итерацию с паузами 10–30ms между ними.  
Реальный RPS на сервис: **~11 800 req/s** при 5 000 VU.

### Итоговые метрики

| Метрика | Значение |
|---------|----------|
| Всего запросов | 4 262 697 |
| RPS | **11 804 req/s** |
| Успешных | **99.94%** |
| Ошибок | 0.05% (2 199) |
| avg latency | 191.64ms |
| median latency | 216.08ms |
| p90 | 341.45ms |
| p95 | **362.87ms** |
| max | 818.08ms |
| Данные получено | 1.6 GB |
| Данные отправлено | 1.4 GB |

### Thresholds

| Threshold | Результат |
|-----------|-----------|
| `http_req_failed < 1%` | ✅ 0.05% |
| `p(95) < 200ms` | ❌ 362.87ms |

---

## Текущий bottleneck

`decide.check_cache` при `cache.hit = true` показывает **368ms** под нагрузкой.  
Redis отвечает мгновенно, но горутины ждут свободный коннект из пула (`Wait: true`).

```
decide.check_cache  duration=368ms  cache.hit=true
```

Redis stats под нагрузкой:
```
keyspace_hits:   9 598 088   (99.3%)
keyspace_misses:    71 222   (0.7%)
eventloop_duration_cmd_sum: 26ms из 112ms — Redis не перегружен
```

Redis **не является** CPU bottleneck — проблема в конкуренции за коннекты пула при ~13k ops/sec.

---

## Дальнейшие направления

**Отказаться от Redis полностью:**  
Решения детерминированы через хеш (`Hash(subjectId + experimentId)`) — один и тот же юзер всегда получит один и тот же вариант на любом инстансе. Redis для кеша решений не нужен, а под нагрузкой пул коннектов становится bottleneck даже при `cache.hit = true` (368ms на ожидание коннекта).

**Пересмотреть fatigue protection:**  
Единственная причина держать Redis — shared state для счётчика активных экспериментов юзера между инстансами. Текущая реализация через Redis async pipeline не гарантирует консистентность (fire & forget — запись может не произойти). Варианты:
- Перенести в PostgreSQL как source of truth с acceptable погрешностью
- Пересмотреть архитектуру с учётом того что небольшой оверкап (±1-2 эксперимента) допустим для бизнеса

**Ожидаемый результат:** `decide.check_cache` исчезает из hot path полностью, p95 должен упасть ниже 200ms.