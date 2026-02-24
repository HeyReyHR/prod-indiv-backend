# Пакет тестовых данных и сценариев демонстрации

**Base URL:** `http://localhost:80`
**Grafana:** `http://localhost:3000` (admin / admin)
**Стартовое состояние:** свежий `docker compose up -d`, БД пуста.

Сценарии выполняются **последовательно**. Значения в `{фигурных скобках}` — это
то, что нужно скопировать из ответа предыдущего шага.

---

## Формат записи

```
METHOD /path
Authorization: Bearer {TOKEN}          ← только если требуется
Params: ?key=value                     ← только если есть query-параметры

{тело запроса JSON}
```

`→ Сохранить:` — что взять из ответа для следующих шагов.

---

## Предварительная настройка (Setup)

Выполнить один раз перед всеми сценариями.

---

### Setup-1. Получить токен администратора

```
POST /auth/login

{
  "username": "Gleb",
  "password": "123"
}
```

**HTTP 200**
`→ Сохранить: TOKEN = response.access_token`

---

### Setup-2. Создать experimenter

```
POST /users
Authorization: Bearer {TOKEN}

{
  "username": "experimenter1",
  "password": "qwerty123",
  "role": "experimenter"
}
```

**HTTP 201**
`→ Сохранить: EXPERIMENTER_ID = response.id`

---

### Setup-3. Создать approver

```
POST /users
Authorization: Bearer {TOKEN}

{
  "username": "approver1",
  "password": "qwerty123",
  "role": "approver"
}
```

**HTTP 201**
`→ Сохранить: APPROVER_ID = response.id`

---

### Setup-4. Получить токен experimenter

```
POST /auth/login

{
  "username": "experimenter1",
  "password": "qwerty123"
}
```

**HTTP 200**
`→ Сохранить: TOKEN_EXP = response.access_token`

---

### Setup-5. Получить токен approver

```
POST /auth/login

{
  "username": "approver1",
  "password": "qwerty123"
}
```

**HTTP 200**
`→ Сохранить: TOKEN_APR = response.access_token`

---

### Setup-6. Назначить approver-группу для experimenter1

```
PUT /users/{EXPERIMENTER_ID}/approver-group
Authorization: Bearer {TOKEN}

{
  "approvers": ["{APPROVER_ID}"],
  "approval_threshold": 1
}
```

**HTTP 200**

---

### Setup-7. Создать событие экспозиции

```
POST /event-library
Authorization: Bearer {TOKEN}

{
  "name": "exposure",
  "description": "Пользователь увидел вариант",
  "category": "exposure",
  "requires_exposure": false
}
```

**HTTP 201**
`→ Сохранить: EXPOSURE_EVENT_ID = response.id`

---

### Setup-8. Создать событие конверсии

```
POST /event-library
Authorization: Bearer {TOKEN}

{
  "name": "purchase_completed",
  "description": "Пользователь завершил покупку",
  "category": "conversion",
  "requires_exposure": true,
  "properties": [{"name": "revenue", "type": "number"}]
}
```

**HTTP 201**
`→ Сохранить: PROPERTY_EVENT_ID = response.properties.id`

---

### Setup-9. Создать метрику

```
POST /metrics
Authorization: Bearer {TOKEN}

{
  "key": "purchase_conversion_rate",
  "name": "Purchase Conversion Rate",
  "description": "Доля пользователей, завершивших покупку",
  "metric_type": "conversion_rate",
  "event_name": "purchase_completed",
  "property_id": "{PROPERTY_EVENT_ID}",
  "value_field": "revenue",
  "direction": "increase"
}
```

**HTTP 201**

---

### Setup-10. Создать главный feature flag

```
POST /features
Authorization: Bearer {TOKEN}

{
  "key": "main_flag",
  "name": "Main Flag",
  "description": "Главный флаг для reporting/attribution/timeline",
  "value_type": "boolean",
  "default_value": false
}
```

**HTTP 201**

---

### Setup-11. Создать главный эксперимент

```
POST /experiments
Authorization: Bearer {TOKEN_EXP}

{
  "name": "Main Experiment",
  "description": "Основной эксперимент для сценариев отчётности",
  "feature_key": "main_flag",
  "hypothesis": "Включение фичи увеличивает конверсию",
  "variants": [
    {"id": "control",   "name": "Control",  "value": false, "weight": 50, "is_control": true},
    {"id": "treatment", "name": "Treatment","value": true,  "weight": 50, "is_control": false}
  ],
  "allocation_percentage": 100,
  "metrics": [{"metric_key": "purchase_conversion_rate", "role": "primary"}],
  "duration_days": 30
}
```

**HTTP 201**
`→ Сохранить: MAIN_EXP_ID = response.id`

---

### Setup-12. Submit главного эксперимента

```
POST /experiments/{MAIN_EXP_ID}/submit
Authorization: Bearer {TOKEN_EXP}
```

**HTTP 200**

---

### Setup-13. Approve главного эксперимента

```
POST /experiments/{MAIN_EXP_ID}/approve
Authorization: Bearer {TOKEN_APR}

{
  "comment": "LGTM"
}
```

**HTTP 200**

---

### Setup-14. Start главного эксперимента

```
POST /experiments/{MAIN_EXP_ID}/start
Authorization: Bearer {TOKEN}
```

**HTTP 200**

---

### Setup-15. Получить decision для 10 пользователей + отправить события

Повторить для `subject_id` = `setup-user-1` … `setup-user-10`.

**Шаг A — decide:**

```
POST /decide

{
  "feature_key": "main_flag",
  "subject_id": "setup-user-1",
  "subject_attributes": {
    "additionalProp1": {}
  }
}
```

**HTTP 200**
`→ Сохранить: DECISION_ID = response.decision_id, VARIANT_ID = response.variant_id`

**Шаг B — exposure:**

```
POST /events

{
  "event_type": "exposure",
  "event_name": "exposure",
  "subject_id": "setup-user-1",
  "decision_id": "{DECISION_ID}",
  "experiment_id": "{MAIN_EXP_ID}",
  "variant_id": "{VARIANT_ID}",
  "timestamp": "2026-02-23T11:30:00Z",
  "idempotency_key": "setup-exp-user-1"
}
```

**HTTP 202**

**Шаг C — conversion** (для users 1–6, пропустить для 7–10):

```
POST /events

{
  "event_type": "conversion",
  "event_name": "purchase_completed",
  "subject_id": "setup-user-1",
  "decision_id": "{DECISION_ID}",
  "experiment_id": "{MAIN_EXP_ID}",
  "variant_id": "{VARIANT_ID}",
  "timestamp": "2026-02-23T11:45:00Z",
  "idempotency_key": "setup-conv-user-1"
}
```

**HTTP 202**

> Для каждого следующего пользователя менять `subject_id`,
> `idempotency_key` и `DECISION_ID`/`VARIANT_ID` из его `/decide`.

---

## Сценарий 1 — Полный жизненный цикл (Happy Path)

**Критерии:** B1-5, B2-3, B3-1, B3-2, B6-4, B6-5

Создаём отдельный эксперимент на флаге `lifecycle_flag`.

---

**1.1 Создать флаг**

```
POST /features
Authorization: Bearer {TOKEN}

{
  "key": "lifecycle_flag",
  "name": "Lifecycle Flag",
  "value_type": "string",
  "default_value": "green"
}
```

**HTTP 201**

---

**1.2 Создать эксперимент**

```
POST /experiments
Authorization: Bearer {TOKEN_EXP}

{
  "name": "Button Color Experiment",
  "feature_key": "lifecycle_flag",
  "hypothesis": "Синяя кнопка увеличит клики",
  "variants": [
    {"id": "control",   "name": "Зелёный", "value": "green", "weight": 50, "is_control": true},
    {"id": "treatment", "name": "Синий",   "value": "blue",  "weight": 50, "is_control": false}
  ],
  "allocation_percentage": 100,
  "metrics": [{"metric_key": "purchase_conversion_rate", "role": "primary"}],
  "duration_days": 7
}
```

**HTTP 201**
`→ Сохранить: LC_EXP_ID = response.id`

---

**1.3 Submit**

```
POST /experiments/{LC_EXP_ID}/submit
Authorization: Bearer {TOKEN_EXP}
```

**HTTP 200** — `GET /experiments/{LC_EXP_ID}` → `status: pending_review`

---

**1.4 Approve**

```
POST /experiments/{LC_EXP_ID}/approve
Authorization: Bearer {TOKEN_APR}

{
  "comment": "Гипотеза обоснована, запускаем"
}
```

**HTTP 200** — `GET /experiments/{LC_EXP_ID}` → `status: approved`

---

**1.5 Start**

```
POST /experiments/{LC_EXP_ID}/start
Authorization: Bearer {TOKEN}
```

**HTTP 200** — `GET /experiments/{LC_EXP_ID}` → `status: active`

---

**1.6 Decide для пользователей lc-user-1 … lc-user-6**

```
POST /decide

{
  "feature_key": "lifecycle_flag",
  "subject_id": "lc-user-1",
  "subject_attributes": {
    "additionalProp1": {}
  }
}
```

**HTTP 200**
`→ Сохранить: LC_DEC_1 = response.decision_id, LC_VAR_1 = response.variant_id`

*(повторить для lc-user-2 … lc-user-6)*

---

**1.7 Exposure для каждого пользователя**

```
POST /events

{
  "event_type": "exposure",
  "event_name": "exposure",
  "subject_id": "lc-user-1",
  "decision_id": "{LC_DEC_1}",
  "experiment_id": "{LC_EXP_ID}",
  "variant_id": "{LC_VAR_1}",
  "timestamp": "2026-02-23T11:30:00Z",
  "idempotency_key": "lc-exp-user-1"
}
```

**HTTP 202** *(повторить для каждого пользователя)*

---

**1.8 Conversion для lc-user-1 … lc-user-4**

```
POST /events

{
  "event_type": "conversion",
  "event_name": "purchase_completed",
  "subject_id": "lc-user-1",
  "decision_id": "{LC_DEC_1}",
  "experiment_id": "{LC_EXP_ID}",
  "variant_id": "{LC_VAR_1}",
  "timestamp": "2026-02-23T11:50:00Z",
  "idempotency_key": "lc-conv-user-1"
}
```

**HTTP 202** *(повторить для lc-user-2, lc-user-3, lc-user-4)*

---

**1.9 Проверить отчёт**

```
GET /experiments/{LC_EXP_ID}/report
Authorization: Bearer {TOKEN}
```

**HTTP 200**
Ожидается: два варианта с разными `value` в `primary_metrics`, ненулевой `lift_vs_control`.

---

**1.10 Stop**

```
POST /experiments/{LC_EXP_ID}/stop
Authorization: Bearer {TOKEN}
{
"reason": "stop"
}

```

**HTTP 200** — `status: stopped`

---

**1.11 Conclude**

```
POST /experiments/{LC_EXP_ID}/conclude
Authorization: Bearer {TOKEN}

{
  "outcome": "rollout",
  "winning_variant_id": "treatment",
  "reasoning": "Синяя кнопка дала статистически значимый рост конверсии"
}
```

**HTTP 200** — `GET /experiments/{LC_EXP_ID}` → `status: concluded`, `reasoning` заполнен.

---

## Сценарий 2 — Нет активного эксперимента → default (B2-1)

**2.1 Создать флаг без эксперимента**

```
POST /features
Authorization: Bearer {TOKEN}

{
  "key": "no_exp_flag",
  "name": "No Experiment Flag",
  "value_type": "boolean",
  "default_value": false
}
```

**HTTP 201**

---

**2.2 Decide**

```
POST /decide

{
  "feature_key": "no_exp_flag",
  "subject_id": "s2-user",
  "subject_attributes": {
    "additionalProp1": {}
  }
}
```

**Ожидаемый ответ HTTP 200:**
```json
{
  "value": false,
  "variant_id": "default",
  "in_experiment": false,
  "reason": "no_active_experiment"
}
```

---

## Сценарий 3 — Таргетинг: пользователь вне аудитории (B2-2)

**3.1 Создать флаг**

```
POST /features
Authorization: Bearer {TOKEN}

{
  "key": "geo_flag",
  "name": "Geo Flag",
  "value_type": "boolean",
  "default_value": false
}
```

**HTTP 201**

---

**3.2 Создать эксперимент с таргетингом**

```
POST /experiments
Authorization: Bearer {TOKEN_EXP}

{
  "name": "Geo Targeting US",
  "feature_key": "geo_flag",
  "hypothesis": "Тест таргетинга по стране",
  "variants": [
    {"id": "control",   "name": "Control",  "value": false, "weight": 50, "is_control": true},
    {"id": "treatment", "name": "Treatment","value": true,  "weight": 50, "is_control": false}
  ],
  "allocation_percentage": 100,
  "targeting_expression": "country == "US"",
  "duration_days": 7
}
```

**HTTP 201**
`→ Сохранить: GEO_EXP_ID = response.id`

---

**3.3 Submit → Approve → Start**

```
POST /experiments/{GEO_EXP_ID}/submit
Authorization: Bearer {TOKEN_EXP}
```
```
POST /experiments/{GEO_EXP_ID}/approve
Authorization: Bearer {TOKEN_APR}

{ "comment": "ok" }
```
```
POST /experiments/{GEO_EXP_ID}/start
Authorization: Bearer {TOKEN}
```

---

**3.4 Decide — пользователь из России (не попадает)**

```
POST /decide

{
  "feature_key": "geo_flag",
  "subject_id": "s3-user-ru",
  "subject_attributes": {"country": "RU"}
}
```

**Ожидаемый результат:** `variant_id: "default"`, `in_experiment: false`, `reason: "targeting_not_matched"`

---

**3.5 Decide — пользователь из США (попадает)**

```
POST /decide

{
  "feature_key": "geo_flag",
  "subject_id": "s3-user-us",
  "subject_attributes": {"country": "US"}
}
```

**Ожидаемый результат:** `variant_id: "control"` или `"treatment"`, `in_experiment: true`, `reason: "assigned_to_experiment"`

---

## Сценарий 4 — Guardrail: автопауза при деградации (B5-3, B5-4, B5-5)

> После отправки событий дождаться тика `GUARDRAIL_CHECK_INTERVAL` из `.env`.

**4.1 Создать событие ошибки**

```
POST /event-library
Authorization: Bearer {TOKEN}

{
  "name": "api_error",
  "description": "API вернул ошибку",
  "category": "diagnostic",
  "requires_exposure": false,
  "properties": [{"name": "error_code", "type": "number"}]
}
```

**HTTP 201**
`→ Сохранить: ERR_PROP_ID = response.properties[0].id`

---

**4.2 Создать метрику error_rate**

```
POST /metrics
Authorization: Bearer {TOKEN}

{
  "key": "api_error_rate",
  "name": "API Error Rate",
  "metric_type": "error_rate",
  "event_name": "api_error",
  "property_id": "{ERR_PROP_ID}",
  "value_field": "error_code",
  "direction": "decrease"
}
```

**HTTP 201**

---

**4.3 Создать флаг**

```
POST /features
Authorization: Bearer {TOKEN}

{
  "key": "guardrail_flag",
  "name": "Guardrail Flag",
  "value_type": "boolean",
  "default_value": false
}
```

**HTTP 201**

---

**4.4 Создать эксперимент с guardrail**

```
POST /experiments
Authorization: Bearer {TOKEN_EXP}

{
  "name": "Guardrail Experiment",
  "feature_key": "guardrail_flag",
  "hypothesis": "Проверяем автопаузу при деградации",
  "variants": [
    {"id": "control",   "name": "Control",  "value": false, "weight": 50, "is_control": true},
    {"id": "treatment", "name": "Treatment","value": true,  "weight": 50, "is_control": false}
  ],
  "allocation_percentage": 100,
  "guardrails": [{
    "involved_metrics": ["api_error_rate"],
    "dsl_expression": "metrics.api_error_rate > 0.5",
    "window_minutes": 60
  }],
  "duration_days": 1
}
```

**HTTP 201**
`→ Сохранить: GR_EXP_ID = response.id`

---

**4.5 Submit → Approve → Start**

```
POST /experiments/{GR_EXP_ID}/submit
Authorization: Bearer {TOKEN_EXP}
```
```
POST /experiments/{GR_EXP_ID}/approve
Authorization: Bearer {TOKEN_APR}

{ "comment": "ok" }
```
```
POST /experiments/{GR_EXP_ID}/start
Authorization: Bearer {TOKEN}
```

---

**4.6 Decide для 15 субъектов**

Повторить для `subject_id` = `s4-subj-1` … `s4-subj-15`:

```
POST /decide

{
  "feature_key": "guardrail_flag",
  "subject_id": "s4-subj-1",
  "subject_attributes": {
    "additionalProp1": {}
  }
}
```

`→ Сохранить: S4_DEC_N, S4_VAR_N для каждого субъекта`

---

**4.7 Отправить 15 событий-экспозиций и 15 событий-диагностик** (> `GUARDRAIL_EVENT_AMOUNT` из `.env`)

> Использовать текущее время в поле `timestamp` — guardrail считает rate за
> скользящее окно `window_minutes=60` от момента проверки.
> `error_rate = distinct subjects с api_error / distinct subjects с exposure`

**Шаг A — exposure** (повторить для s4-subj-1…15):

```
POST /events

{
  "event_type": "exposure",
  "event_name": "exposure",
  "subject_id": "s4-subj-1",
  "decision_id": "{S4_DEC_1}",
  "experiment_id": "{GR_EXP_ID}",
  "variant_id": "{S4_VAR_1}",
  "timestamp": "<текущее время ISO8601>",
  "idempotency_key": "s4-exp-1"
}
```

**HTTP 202**

**Шаг B — diagnostic error** (повторить для s4-subj-1…15, уникальный `idempotency_key` каждый раз):

```
POST /events

{
  "event_type": "diagnostic",
  "event_name": "api_error",
  "subject_id": "s4-subj-1",
  "decision_id": "{S4_DEC_1}",
  "experiment_id": "{GR_EXP_ID}",
  "variant_id": "{S4_VAR_1}",
  "timestamp": "<текущее время ISO8601>",
  "idempotency_key": "s4-err-1",
  "properties": {"error_code": 1}
}
```

**HTTP 202**

---

**4.8 Проверить после тика таймера (также можно увидеть в логах контейнера app)**

```
GET /experiments/{GR_EXP_ID}/guardrail-status
Authorization: Bearer {TOKEN}
```
**Ожидаемый результат:** `triggered: true`

```
GET /experiments/{GR_EXP_ID}
Authorization: Bearer {TOKEN}
```
**Ожидаемый результат:** `status: "paused"`

```
GET /guardrails/breaches
Authorization: Bearer {TOKEN}
```
**Ожидаемый результат:** запись с `experiment_id`, `dsl_expression`, временем срабатывания.

---

## Сценарий 5 — Fatigue Protection Cap (B5-6)

> `FATIGUE_PROTECTION_CAP=5` из `.env`, можно заменить на 1-2 и не создавать 6 флагов

**5.1 Создать 6 флагов** (повторить для `i` = 1…6)

```
POST /features
Authorization: Bearer {TOKEN}

{
  "key": "fatigue_flag_1",
  "name": "Fatigue Flag 1",
  "value_type": "boolean",
  "default_value": false
}
```

**HTTP 201** *(аналогично для fatigue_flag_2 … fatigue_flag_6)*

---

**5.2 Создать 6 экспериментов и запустить каждый** (повторить для i=1…6)

```
POST /experiments
Authorization: Bearer {TOKEN_EXP}

{
  "name": "Fatigue Exp 1",
  "feature_key": "fatigue_flag_1",
  "hypothesis": "fatigue test",
  "variants": [
    {"id": "control",   "name": "Control",  "value": false, "weight": 50, "is_control": true},
    {"id": "treatment", "name": "Treatment","value": true,  "weight": 50, "is_control": false}
  ],
  "allocation_percentage": 100,
  "duration_days": 1
}
```

Затем для каждого: `submit` → `approve` (TOKEN_APR) → `start` (TOKEN).

---

**5.3 Decide запросы 1–5 для одного субъекта**

```
POST /decide

{
  "feature_key": "fatigue_flag_1",
  "subject_id": "s5-user",
  "subject_attributes": {
    "additionalProp1": {}
  }
}
```

**Ожидаемый результат:** `in_experiment: true`, `reason: "assigned_to_experiment"`
*(повторить для fatigue_flag_2 … fatigue_flag_5)*

---

**5.4 Decide 6-й — cap exceeded**

```
POST /decide

{
  "feature_key": "fatigue_flag_6",
  "subject_id": "s5-user",
  "subject_attributes": {
    "additionalProp1": {}
  }
}
```

**Ожидаемый результат:** `in_experiment: false`, `reason: "cap_exceeded"`

---

## Сценарий 6 — Конфликт домена (B2 / FX)

### 6a. Конфликт на поверхности (разные флаги, один домен) (ТУТ не факт что случится как задумывается, HASH может сделать наоборот, это будет являтся нормальным поведением)

**6.1 Создать два флага**

```
POST /features
Authorization: Bearer {TOKEN}

{ "key": "checkout_flag_a", "name": "Checkout Flag A", "value_type": "boolean", "default_value": false }
```
```
POST /features
Authorization: Bearer {TOKEN}

{ "key": "checkout_flag_b", "name": "Checkout Flag B", "value_type": "boolean", "default_value": false }
```

---

**6.2 Создать и запустить Exp A** (`conflict_domain: "checkout"`)

```
POST /experiments
Authorization: Bearer {TOKEN_EXP}

{
  "name": "Checkout Exp A",
  "feature_key": "checkout_flag_a",
  "hypothesis": "test A",
  "variants": [
    {"id": "control",   "name": "Control",  "value": false, "weight": 50, "is_control": true},
    {"id": "treatment", "name": "Treatment","value": true,  "weight": 50, "is_control": false}
  ],
  "allocation_percentage": 100,
  "conflict_domain": "checkout",
  "duration_days": 1
}
```

`→ Сохранить: CF_A_ID = response.id`

Submit → Approve → Start.

---

**6.3 Создать и запустить Exp B** (тот же `conflict_domain`)

```
POST /experiments
Authorization: Bearer {TOKEN_EXP}

{
  "name": "Checkout Exp B",
  "feature_key": "checkout_flag_b",
  "hypothesis": "test B",
  "variants": [
    {"id": "control",   "name": "Control",  "value": false, "weight": 50, "is_control": true},
    {"id": "treatment", "name": "Treatment","value": true,  "weight": 50, "is_control": false}
  ],
  "allocation_percentage": 100,
  "conflict_domain": "checkout",
  "duration_days": 1
}
```

`→ Сохранить: CF_B_ID = response.id`

Submit → Approve → Start.

---

**6.4 Decide — Flag A**

```
POST /decide

{
  "feature_key": "checkout_flag_a",
  "subject_id": "s6-user",
  "subject_attributes": {
    "additionalProp1": {}
  }
}
```

**Ожидаемый результат:** `in_experiment: true`, `reason: "assigned_to_experiment"`

---

**6.5 Decide — Flag B (конфликт)**

```
POST /decide

{
  "feature_key": "checkout_flag_b",
  "subject_id": "s6-user",
  "subject_attributes": {
    "additionalProp1": {}
  }
}
```

**Ожидаемый результат:** `in_experiment: false`, `reason: "conflict_domain"`

---

### 6b. Разрешение конфликта

**6.6 Остановить Exp A**

```
POST /experiments/{CF_A_ID}/stop
Authorization: Bearer {TOKEN}
{
  "reason": "stop"
}

```

**HTTP 200**

---

**6.7 Decide — Flag B снова (конфликт снят)**

```
POST /decide

{
  "feature_key": "checkout_flag_b",
  "subject_id": "s6-user",
  "subject_attributes": {
    "additionalProp1": {}
  }
}
```

**Ожидаемый результат:** `in_experiment: true`, `reason: "assigned_to_experiment"`

---

## Сценарий 7 — Дедупликация событий (B4-3)

**7.1 Decide**

```
POST /decide

{
  "feature_key": "main_flag",
  "subject_id": "s7-idem-user",
  "subject_attributes": {
    "additionalProp1": {}
  }
}
```

`→ Сохранить: S7_DEC = response.decision_id, S7_VAR = response.variant_id`

---

**7.2 Exposure**

```
POST /events

{
  "event_type": "exposure",
  "event_name": "exposure",
  "subject_id": "s7-idem-user",
  "decision_id": "{S7_DEC}",
  "experiment_id": "{MAIN_EXP_ID}",
  "variant_id": "{S7_VAR}",
  "timestamp": "2026-02-23T11:30:00Z",
  "idempotency_key": "s7-exp-idem-user"
}
```

**HTTP 202**

---

**7.3 Первая конверсия**

```
POST /events

{
  "event_type": "conversion",
  "event_name": "purchase_completed",
  "subject_id": "s7-idem-user",
  "decision_id": "{S7_DEC}",
  "experiment_id": "{MAIN_EXP_ID}",
  "variant_id": "{S7_VAR}",
  "timestamp": "2026-02-23T11:45:00Z",
  "idempotency_key": "s7-idem-key-001"
}
```

**HTTP 202**

---

**7.4 Дубликат (тот же `idempotency_key`)**

```
POST /events

{
  "event_type": "conversion",
  "event_name": "purchase_completed",
  "subject_id": "s7-idem-user",
  "decision_id": "{S7_DEC}",
  "experiment_id": "{MAIN_EXP_ID}",
  "variant_id": "{S7_VAR}",
  "timestamp": "2026-02-23T11:45:00Z",
  "idempotency_key": "s7-idem-key-001"
}
```

**Ожидаемый результат: HTTP 409** — `{"error": "duplicate_event"}`

---

## Сценарий 8 — Конверсия без экспозиции не попадает в отчёт (B4-5)

**8.1 Decide**

```
POST /decide

{
  "feature_key": "main_flag",
  "subject_id": "s8-no-exp-user",
  "subject_attributes": {
    "additionalProp1": {}
  }
}
```

`→ Сохранить: S8_DEC, S8_VAR`

---

**8.2 Конверсия без предшествующей экспозиции**

```
POST /events

{
  "event_type": "conversion",
  "event_name": "purchase_completed",
  "subject_id": "s8-no-exp-user",
  "decision_id": "{S8_DEC}",
  "experiment_id": "{MAIN_EXP_ID}",
  "variant_id": "{S8_VAR}",
  "timestamp": "2026-02-23T11:45:00Z",
  "idempotency_key": "s8-no-exp-conv"
}
```

**HTTP 202** (принято, но не учитывается в отчёте)

---

**8.3 Проверить отчёт**

```
GET /experiments/{MAIN_EXP_ID}/report
Authorization: Bearer {TOKEN}
```

**Ожидаемый результат:** `s8-no-exp-user` не увеличил `sample_size` ни в одном варианте.

---

## Сценарий 9 — Невалидный тип в properties (B4-1)

```
POST /events

{
  "event_type": "conversion",
  "event_name": "purchase_completed",
  "subject_id": "s9-bad-user",
  "decision_id": "00000000-0000-0000-0000-000000000001",
  "experiment_id": "00000000-0000-0000-0000-000000000002",
  "variant_id": "control",
  "timestamp": "2026-02-23T12:00:00Z",
  "idempotency_key": "s9-neg-type-001",
  "properties": {"tags": [1, 2, 3]}
}
```

**Ожидаемый результат: HTTP 400**
Допустимы только `string`, `number`, `boolean` в `properties`.

---

## Сценарий 10 — Отсутствует обязательное поле (B4-2)

```
POST /events

{
  "event_type": "conversion",
  "event_name": "purchase_completed",
  "subject_id": "s10-bad-user",
  "experiment_id": "00000000-0000-0000-0000-000000000002",
  "variant_id": "control",
  "timestamp": "2026-02-23T12:00:00Z",
  "idempotency_key": "s10-missing-dec-001"
}
```

**Ожидаемый результат: HTTP 400** — отсутствует `decision_id`.

---

## Сценарий 11 — Детерминизм decide (B2-4)

Отправить 10 одинаковых запросов:

```
POST /decide

{
  "feature_key": "main_flag",
  "subject_id": "s11-stable-user",
  "subject_attributes": {
     "additionalProp1": {}
  }
}
```

**Ожидаемый результат:** все 10 ответов содержат одинаковый `variant_id`.

---

## Сценарий 12 — Распределение по весам (B2-5)

**12.1 Создать флаг**

```
POST /features
Authorization: Bearer {TOKEN}

{
  "key": "weighted_flag",
  "name": "Weighted Flag 50/30/20",
  "value_type": "string",
  "default_value": "none"
}
```

---

**12.2 Создать эксперимент 50/30/20**

```
POST /experiments
Authorization: Bearer {TOKEN_EXP}

{
  "name": "Weighted Experiment",
  "feature_key": "weighted_flag",
  "hypothesis": "Проверка весового распределения",
  "variants": [
    {"id": "a", "name": "A", "value": "a", "weight": 50, "is_control": true},
    {"id": "b", "name": "B", "value": "b", "weight": 30, "is_control": false},
    {"id": "c", "name": "C", "value": "c", "weight": 20, "is_control": false}
  ],
  "allocation_percentage": 100,
  "duration_days": 1
}
```

Submit → Approve → Start.

---

**12.3 Запустить скрипт** — сохранить как `s12_weights.py`,
подставить реальный `W_EXP_ID` из шага 12.2, затем `python3 s12_weights.py`.

```python
import urllib.request, json, datetime

BASE   = "http://localhost:80"
EXP_ID = "<W_EXP_ID из шага 12.2>" # ТУТ ЗАМЕНИТЬ
FLAG   = "weighted_flag"

def post(path, body):
    data = json.dumps(body).encode()
    req  = urllib.request.Request(
        BASE + path, data=data,
        headers={"Content-Type": "application/json"}
    )
    try:
        with urllib.request.urlopen(req) as r:
            return json.loads(r.read())
    except urllib.error.HTTPError as e:
        # Читаем, что именно не понравилось серверу
        error_message = e.read().decode('utf-8')
        print(f"\n[ОШИБКА 400] на эндпоинте {path}")
        print(f"Отправлено: {json.dumps(body, indent=2)}")
        print(f"Ответ сервера: {error_message}\n")
        raise

counts = {}
for i in range(300):
    resp = post("/decide", {
    "feature_key": FLAG,
    "subject_id": f"w-subj-{i}",
    "subject_attributes": {
        "additionalProp1": {}
    }
    })
    print(resp)
    v = resp.get("variant_id", "no_exp")
    d = resp.get("decision_id", "")
    counts[v] = counts.get(v, 0) + 1

    ts = datetime.datetime.now(datetime.timezone.utc).strftime(
        "%Y-%m-%dT%H:%M:%SZ"
    )
    post("/events", {
        "event_type": "exposure",
        "event_name": "exposure",
        "subject_id": f"w-subj-{i}",
        "decision_id": d,
        "experiment_id": EXP_ID,
        "variant_id": v,
        "timestamp": ts,
        "idempotency_key": f"w-exp-{i}"
    })

total = sum(counts.values())
print(f"\nРаспределение ({total} subjects):")
for variant, expected in [("a", 50), ("b", 30), ("c", 20)]:
    n   = counts.get(variant, 0)
    pct = n / total * 100
    ok  = "OK" if abs(pct - expected) <= 5 else "FAIL"
    print(f"  {variant}: {n:3d} ({pct:.1f}%) — ожидается {expected}% [{ok}]")

```

**Ожидаемый вывод скрипта** (пример):
```
Распределение (300 subjects):
  a: 150 (50.0%) — ожидается 50% [OK]
  b:  89 (29.7%) — ожидается 30% [OK]
  c:  61 (20.3%) — ожидается 20% [OK]
```

---

**12.4 Проверить через отчёт**

```
GET /experiments/{W_EXP_ID}/report
Authorization: Bearer {TOKEN}
```

**Ожидаемый результат:** в `variants_summary` три варианта,
`subjects_exposed` ≈ 150 / 90 / 60 (50%/30%/20% от 300).

---

## Сценарий 13 — Фильтр периода в отчёте (B6-1)

**13.1 Все данные**

```
GET /experiments/{MAIN_EXP_ID}/report
Authorization: Bearer {TOKEN}
```

**Ожидаемый результат:** `subjects_exposed > 0`

---

**13.2 Пустое окно в будущем**

```
GET /experiments/{MAIN_EXP_ID}/report
Authorization: Bearer {TOKEN}
Params: ?start_date=2030-01-01T00:00:00Z&end_date=2030-01-02T00:00:00Z
```

**Ожидаемый результат:** `subjects_exposed = 0`

---

## Сценарий 14 — Timeline по гранулярности (B6)

```
GET /experiments/{MAIN_EXP_ID}/timeline
Authorization: Bearer {TOKEN}
Params: ?granularity=hour&metric_key=purchase_conversion_rate
```

```
GET /experiments/{MAIN_EXP_ID}/timeline
Authorization: Bearer {TOKEN}
Params: ?granularity=day&metric_key=purchase_conversion_rate
```

```
GET /experiments/{MAIN_EXP_ID}/timeline
Authorization: Bearer {TOKEN}
Params: ?granularity=week&metric_key=purchase_conversion_rate
```

**Ожидаемый результат:** `data_points` не пустой, `timestamp` выровнен по
началу соответствующего периода.

---

## Сценарий 15 — Attribution (B4-4)

```
GET /experiments/{MAIN_EXP_ID}/attribution
Authorization: Bearer {TOKEN}
```

**Ожидаемый результат:**
- `with_attribution + without_attribution == total_decisions`
- `with_attribution > 0`

---

## Сценарий 16 — Запрещённый переход статуса (B3-4)

`MAIN_EXP_ID` сейчас `active` — следующие переходы запрещены:

```
POST /experiments/{MAIN_EXP_ID}/submit
Authorization: Bearer {TOKEN_EXP}
```

**Ожидаемый результат: HTTP 400**

```
POST /experiments/{MAIN_EXP_ID}/approve
Authorization: Bearer {TOKEN_APR}

{ "comment": "нельзя" }
```

**Ожидаемый результат: HTTP 400**

---

## Сценарий 17 — Аппрув от пользователя вне группы (B3-5)

**17.1 Создать пользователя вне любой approver-группы**

```
POST /users
Authorization: Bearer {TOKEN}

{
  "username": "outsider_approver",
  "password": "qwerty123",
  "role": "approver"
}
```

**HTTP 201**

---

**17.2 Получить токен**

```
POST /auth/login

{
  "username": "outsider_approver",
  "password": "qwerty123"
}
```

`→ Сохранить: TOKEN_OUT = response.access_token`

---

**17.3 Создать флаг + эксперимент в `pending_review`**

```
POST /features
Authorization: Bearer {TOKEN}

{ "key": "outsider_flag", "name": "Outsider Flag", "value_type": "boolean", "default_value": false }
```

```
POST /experiments
Authorization: Bearer {TOKEN_EXP}

{
  "name": "Outsider Approve Test",
  "feature_key": "outsider_flag",
  "hypothesis": "test outsider",
  "variants": [
    {"id": "control",   "name": "Control",  "value": false, "weight": 50, "is_control": true},
    {"id": "treatment", "name": "Treatment","value": true,  "weight": 50, "is_control": false}
  ],
  "allocation_percentage": 100,
  "duration_days": 1
}
```

`→ Сохранить: OUT_EXP_ID = response.id`

```
POST /experiments/{OUT_EXP_ID}/submit
Authorization: Bearer {TOKEN_EXP}
```

---

**17.4 Outsider пытается аппрувнуть**

```
POST /experiments/{OUT_EXP_ID}/approve
Authorization: Bearer {TOKEN_OUT}

{ "comment": "я тоже хочу" }
```

**Ожидаемый результат: HTTP 403**

---

## Сценарий 18 — Reject → Reopen → Approve → Start (B3)

**18.1 Создать флаг + эксперимент**

```
POST /features
Authorization: Bearer {TOKEN}

{ "key": "reopen_flag", "name": "Reopen Flag", "value_type": "boolean", "default_value": false }
```

```
POST /experiments
Authorization: Bearer {TOKEN_EXP}

{
  "name": "Reject Reopen Experiment",
  "feature_key": "reopen_flag",
  "hypothesis": "Тест альтернативного жизненного цикла",
  "variants": [
    {"id": "control",   "name": "Control",  "value": false, "weight": 50, "is_control": true},
    {"id": "treatment", "name": "Treatment","value": true,  "weight": 50, "is_control": false}
  ],
  "allocation_percentage": 100,
  "duration_days": 1
}
```

`→ Сохранить: RO_EXP_ID = response.id`

---

**18.2 Submit**

```
POST /experiments/{RO_EXP_ID}/submit
Authorization: Bearer {TOKEN_EXP}
```

`GET /experiments/{RO_EXP_ID}` → `status: "pending_review"`

---

**18.3 Reject**

```
POST /experiments/{RO_EXP_ID}/reject
Authorization: Bearer {TOKEN_APR}

{ "reason": "нужно пересмотреть гипотезу" }
```

`GET /experiments/{RO_EXP_ID}` → `status: "rejected"`

---

**18.4 Reopen**

```
POST /experiments/{RO_EXP_ID}/reopen
Authorization: Bearer {TOKEN_EXP}
```

`GET /experiments/{RO_EXP_ID}` → `status: "draft"`

---

**18.5 Submit → Approve → Start**

```
POST /experiments/{RO_EXP_ID}/submit
Authorization: Bearer {TOKEN_EXP}
```
```
POST /experiments/{RO_EXP_ID}/approve
Authorization: Bearer {TOKEN_APR}

{ "comment": "теперь ок" }
```
```
POST /experiments/{RO_EXP_ID}/start
Authorization: Bearer {TOKEN}
```

`GET /experiments/{RO_EXP_ID}` → `status: "active"`

**Полный путь:** `draft → pending_review → rejected → draft → pending_review → approved → active`

---

## Сценарий 19 — Bulk decide (B2)

```
POST /decide/bulk

{
  "subject_id": "s19-bulk-user",
  "subject_attributes": {"country": "US"},
  "feature_keys": [
    "main_flag",
    "geo_flag",
    "no_exp_flag"
  ]
}
```

**Ожидаемый результат: HTTP 200** — три решения в одном ответе.

---

## Сценарий 20 — Health / Ready (B1-4)

```
GET /health
```

**Ожидаемый результат: HTTP 200**

```
GET /ready
```

**Ожидаемый результат: HTTP 200**

---

## Сценарий 21 — Audit log (B3)

```
GET /audit
Authorization: Bearer {TOKEN}
Params: ?limit=10
```

**Ожидаемый результат:** записи с полями `from_status`, `to_status`,
`changed_by`, `changed_at`.

---

## Сценарий 22 — Запуск без достаточного числа аппрувалов (B3-3)

**22.1 Создать флаг + эксперимент**

```
POST /features
Authorization: Bearer {TOKEN}

{ "key": "no_approve_flag", "name": "No Approve Flag", "value_type": "boolean", "default_value": false }
```

```
POST /experiments
Authorization: Bearer {TOKEN_EXP}

{
  "name": "No Approvals Experiment",
  "feature_key": "no_approve_flag",
  "hypothesis": "должен блокироваться при старте",
  "variants": [
    {"id": "control",   "name": "Control",  "value": false, "weight": 50, "is_control": true},
    {"id": "treatment", "name": "Treatment","value": true,  "weight": 50, "is_control": false}
  ],
  "allocation_percentage": 100,
  "duration_days": 1
}
```

`→ Сохранить: NA_EXP_ID = response.id`

---

**22.2 Установить threshold=2**

```
PUT /users/{EXPERIMENTER_ID}/approver-group
Authorization: Bearer {TOKEN}

{
  "approvers": ["{APPROVER_ID}"],
  "approval_threshold": 2
}
```

---

**22.3 Submit**

```
POST /experiments/{NA_EXP_ID}/submit
Authorization: Bearer {TOKEN_EXP}
```

---

**22.4 Один аппрув (недостаточно)**

```
POST /experiments/{NA_EXP_ID}/approve
Authorization: Bearer {TOKEN_APR}

{ "comment": "один аппрув" }
```

---

**22.5 Попытка старта**

```
POST /experiments/{NA_EXP_ID}/start
Authorization: Bearer {TOKEN}
```

**Ожидаемый результат: HTTP 400** — эксперимент остаётся `pending_review`.

---

**22.6 Вернуть threshold=1** (чтобы не ломать последующие сценарии)

```
PUT /users/{EXPERIMENTER_ID}/approver-group
Authorization: Bearer {TOKEN}

{
  "approvers": ["{APPROVER_ID}"],
  "approval_threshold": 1
}
```

---

## Сводная таблица ожидаемых HTTP-кодов

| № | Метод + эндпоинт | HTTP-код |
|---|---|---|
| Setup | `POST /users` | `201` |
| Setup | `POST /experiments/{id}/start` | `200` |
| Setup | `POST /events` | `202` |
| 1 | `POST /experiments/{id}/conclude` | `200` |
| 2 | `POST /decide` (нет эксперимента) | `200` (`variant_id: "default"`) |
| 3 | `POST /decide` (RU) | `200` (`in_experiment: false`) |
| 3 | `POST /decide` (US) | `200` (`in_experiment: true`) |
| 4 | `GET /experiments/{id}` после guardrail | `200` (`status: "paused"`) |
| 5 | `POST /decide` (6-й) | `200` (`reason: "cap_exceeded"`) |
| 6a | `POST /decide` (conflict_domain) | `200` (`in_experiment: false`) |
| 6b | `POST /decide` после снятия конфликта | `200` (`in_experiment: true`) |
| 7 | `POST /events` (первый) | `202` |
| 7 | `POST /events` (дубликат) | `409` |
| 8 | `POST /events` (нет exposure) | `202` (не в отчёте) |
| 9 | `POST /events` (неверный тип) | `400` |
| 10 | `POST /events` (нет `decision_id`) | `400` |
| 11 | `POST /decide` × 10 | `200` (одинаковый `variant_id`) |
| 16 | `POST /experiments/{id}/submit` (active) | `400` |
| 17 | `POST /experiments/{id}/approve` (outsider) | `403` |
| 20 | `GET /health` | `200` |
| 20 | `GET /ready` | `200` |
| 22 | `POST /experiments/{id}/start` (1 из 2 аппрув) | `400` |
