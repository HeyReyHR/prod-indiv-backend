# Decide Flow Documentation

## Overview, ОСТАВИЛ НА ВСЯКИЙ

Decide API - это центральный механизм принятия решений в платформе
LOTTY A/B Testing. Он определяет, какой вариант feature flag
показывать пользователю на основе активных экспериментов, таргетинга,
allocation и conflict resolution.

## API Endpoint

```
POST /api/v1/decide
```

**Request:**
```json
    {
      "feature_key": "button_color",
      "subject_id": "user-123",
      "subject_attributes": {
        "country": "US",
        "platform": "mobile",
        "age": 25
      },
      "fallback_value": "green"
    }
```
**Response:**
```json
  {
    "decision_id": "dec-abc123",
    "feature_key": "button_color",
    "value": "blue",
    "variant_id": "variant-b",
    "experiment_id": "exp-101",
    "experiment_name": "Button Color Test",
    "in_experiment": true,
    "reason": "assigned_to_experiment",
    "conflict_info": null
  }
```
## Decision Flow
### Step 1: Cache Check

```
Redis Key: decision:{subject_id}:{feature_key}
TTL: 24 hours
```

Если решение уже есть в кеше - возвращаем его. Это обеспечивает
**stickiness** (пользователь не прыгает между вариантами).

**Return early if cached:**
```go
if cachedDecision != nil {
     return cachedDecision
}
```

---

### Step 2: Get Feature Flag
```sql
SELECT * FROM feature_flags WHERE key = $1
```

Если feature flag не найден:
- **Reason:** `no_active_experiment`
- **Value:** `fallback_value` или `null`

---

  ### Step 3: Get Active Experiment
  ```sql
  SELECT id, status FROM experiments
  WHERE feature_key = $1 AND status = 'active'
  ```
  (1 активный эксперимент на feature key)
  Если эксперимент не активен или не найден:
  - **Reason:** `no_active_experiment`
  - **Value:** `feature_flag.default_value` или `fallback_value`

  ---

  ### Step 4: Fatigue Protection
  ```
  Redis Key: user_experiments:{subject_id}
  TTL: 7 days
  Type: SET
  ```

  Проверяем количество активных экспериментов пользователя:

  ```go
  activeExperiments := redis.SMEMBERS("user_experiments:{subject_id}")
  if len(activeExperiments) >= s.fatigueProtectionCap {
    return s.createDefaultDecision(ctx, req, model.DecisionReasonCapExceeded, featureFlag.DefaultValue)
  }
  ```

  **Config:** `FATIGUE_PROTECTION_CAP=5`

  Если лимит превышен - возвращаем дефолтное значение.

  **Цель:** Защита пользователей от постоянного участия в экспериментах.

  ---

  ### Step 5: Conflict Resolution (Jump Hash)
  ```sql
  SELECT * FROM experiments
  WHERE conflict_domain = $1 AND status = 'active'
  ```

  Если у эксперимента задан `conflict_domain` и есть несколько активных
  экспериментов в той же domain:

  ```go
  winnerIndex := JumpHash(conflict_domain + subject_id,
  len(conflictExperiments))
  winner := conflictExperiments[winnerIndex]

  if winner.Id != experiment.Id {
      // Этот эксперимент проиграл в conflict resolution
      return Decision{
          Reason: "conflict_lost",
          Value: default_value,
          ConflictInfo: {
              ConflictDomain: conflict_domain,
              WinningExperimentId: winner.Id
          }
      }
  }
  ```

  **Algorithm:** Google's Jump Consistent Hash
  - Детерминистический (один user всегда попадает в тот же эксперимент)
  - Равномерное распределение между конфликтующими экспериментами
  - Минимум перераспределений при добавлении/удалении экспериментов

  ---

  ### Step 6: Targeting (DSL Evaluation)
  ```go
  if experiment.TargetingExpression != nil {
      matched := dsl.Evaluate("targeting", expression,
  subject_attributes)
      if !matched {
          return Decision{
              Reason: "targeting_not_matched",
              Value: default_value
          }
      }
  }
  ```

  **Example Expression:**
  ```
  country IN ['US', 'CA'] && platform == 'mobile' && age >= 18
  ```

  **Available Variables:**
  - `country` (string)
  - `platform` (string)
  - `app_version` (string)
  - `age` (int)
  - `is_premium` (bool)

  Если пользователь не прошел таргетинг:
  - **Reason:** `targeting_not_matched`
  - **Value:** `default_value`

  ---

  ### Step 7: Allocation Check
  ```go
  allocationHash := Hash(subject_id + experiment.Id) // Returns 0-99
  if allocationHash >= experiment.AllocationPercentage {
      return Decision{
          Reason: "not_in_allocation_sample",
          Value: default_value
      }
  }
  ```

  **Algorithm:** FNV-1a hash % 100
  - Детерминистический
  - Равномерное распределение
  - Если `allocation_percentage = 20`, то 20% пользователей попадут в
  эксперимент

  ---

  ### Step 8: Variant Selection
  ```go
  // Build cumulative intervals
  // Example: weights [10, 30, 60] -> intervals [(0,10), (10,40),
  (40,100)]
  intervals := BuildVariantIntervals(variants)

  // Hash with experiment seed for consistency
  variantHash := HashWithSeed(subject_id, experiment.Id) // Returns 0-99

  // Select variant based on hash value
  selectedVariantId := SelectVariant(variantHash, intervals)
  ```

  **Example:**
  - Variant A: weight=10 → [0, 10)
  - Variant B: weight=30 → [10, 40)
  - Variant C: weight=60 → [40, 100)

  If `variantHash = 45` → selected Variant C

  ---

  ### Step 9: Store Decision & Add to User Experiments
  ```go
  // Store decision in cache
  redis.SET("decision:{subject_id}:{feature_key}", decision, TTL=24h)

  // Add experiment to user's active list
  redis.SADD("user_experiments:{subject_id}", experiment.Id)
  redis.EXPIRE("user_experiments:{subject_id}", TTL=7days)

  return Decision{
      DecisionId: uuid.NewString(),
      Value: selectedVariant.Value,
      VariantId: selectedVariant.Id,
      ExperimentId: experiment.Id,
      ExperimentName: experiment.Name,
      InExperiment: true,
      Reason: "assigned_to_experiment"
  }
  ```

  ---

  ## Decision Reasons

  | Reason | Description | Value Returned               |
  |--------|-------------|------------------------------|
  | `assigned_to_experiment` | User successfully assigned to experiment               | Variant value |
  | `maximum_experiments_per_user_reached` | User has maximum experiments attached to him| Default value or fallback    |
  | `no_active_experiment` | No active experiment for feature key | Default value or fallback    |
  | `targeting_not_matched` | User doesn't match targeting rules | Default value                |
  | `not_in_allocation_sample` | User outside allocation percentage | Default value                |
  | `conflict_lost` | Experiment lost in conflict resolution | Default value + conflict_info |

  ---

  ## Determinism & Stickiness

  ### Determinism
  Все hash функции детерминистичны:
  ```
  Hash(same_input) → same_output
  ```

  Это гарантирует:
  - Один пользователь всегда получает один результат (при неизменной
  конфигурации)
  - Воспроизводимость для отладки
  - Предсказуемый UI

  ### Stickiness
  Решения кешируются на **24 часа** в Redis:
  ```
  Key: decision:{subject_id}:{feature_key}
  TTL: 24h
  ```

  Пользователь не "прыгает" между вариантами в течение этого времени,
  даже если конфигурация эксперимента изменилась.

  ---

  ## Fatigue Protection

  ### Цель
  Предотвратить ситуацию, когда пользователь постоянно участвует в
  экспериментах.

  ### Механизм
  ```
  Redis SET: user_experiments:{subject_id}
  Max Size: FATIGUE_PROTECTION_CAP (default: 5)
  TTL: 7 days
  ```

  Если пользователь уже участвует в 5+ экспериментах:
  - fallback или flag default value с решением`maximum_experiments_per_user_reached`

  ### Cleanup
  Эксперименты автоматически удаляются через 7 дней (TTL).

  ---

  ## Conflict Resolution

  ### Проблема
  Два эксперимента могут влиять на одну вещь (например, 1 меняет размер кнопки
   а другой цвет кнопки).

  ### Решение
  ```go
  conflict_domain = "button"

  Experiment A: conflict_domain = "button"
  Experiment B: conflict_domain = "button"

  // Only ONE experiment wins per user
  winnerIndex := JumpHash(domain + user_id, 2)
  ```

  ### Преимущества Jump Hash
  - Детерминизм (один user → один winner)
  - Равномерное распределение
  - Минимум перемещений при изменении количества экспериментов (даже если добавят еще 1 активный эксперимент на домен количество пользователей перейдет на новый эксперемент не ≈33% а ≈16%)

  ---

  ## Performance Considerations

  ### Redis Operations
  1. **GET** decision (Step 1) - O(1)
  2. **SMEMBERS** user_experiments (Step 4) - O(N), N ≤ 5
  3. **SET** decision (Step 9) - O(1)
  4. **SADD** user_experiment (Step 9) - O(1)

  **Total:** O(1) если cached, O(N) + DB queries если нет

  ### Database Queries
  - Get feature flag: 1 query
  - Get active experiment: 1 query
  - Get conflict experiments: 1 query (conditional)

  ### Optimization
  - Кеширование на 24h снижает load на 99%+
  - DSL evaluation происходит только при новых решениях

  ---

  ## Configuration

  ### Environment Variables
  ```bash
  # Cache TTL
  DECISION_CACHE_TTL=24h
  USER_ACTIVE_EXPERIMENTS_CACHE_TTL=168h  # 7 days

  # Fatigue Protection
  FATIGUE_PROTECTION_CAP=5
  ```

  ### Redis Keys Schema
  ```
  decision:{subject_id}:{feature_key}          → Decision JSON (TTL:
  24h)
  user_experiments:{subject_id}                → SET of experiment IDs
  (TTL: 7d)
  ```

  ---

  ## Error Handling

  ### Fatigue Protection Exceeded

  Returns decision with `maximum_experiments_per_user_reached` reason and fallback
  value.

  ### Feature Flag Not Found
  Returns decision with `no_active_experiment` reason and fallback
  value.

  ### Experiment Not Active
  Returns decision with `no_active_experiment` reason and default value.

  ---

  ## Example Scenarios

  ### Scenario 1: New User, Active Experiment
  ```
  1. Cache: MISS
  2. Feature: FOUND (button_color)
  3. Experiment: FOUND (status=active)
  4. Fatigue: 0/5 experiments ✓
  5. Conflict: No conflict domain ✓
  6. Targeting: country='US' ✓
  7. Allocation: hash=15, percentage=20 ✓
  8. Variant: hash=45 → Variant B
  9. Store & Return: variant_b
  ```

  ### Scenario 2: Returning User (Cached)
  ```
  1. Cache: HIT → Return cached decision immediately
  ```

  ### Scenario 3: Conflict Resolution
  ```
  1-4. Same as Scenario 1
  5. Conflict: domain='checkout', 3 active experiments
     JumpHash('checkout' + 'user-123', 3) = 1
     Winner = Experiment B
     Current = Experiment A
     → Return default value, reason='conflict_lost'
  ```

  ### Scenario 4: Targeting Failure
  ```
  1-5. Same as Scenario 1
  6. Targeting: country='RU' but expression requires 'US' or 'CA'
     → Return default value, reason='targeting_not_matched'
  ```

  ### Scenario 5: Fatigue Protection
  ```
  1-3. Same as Scenario 1
  4. Fatigue: User in 5 experiments already
     → Return HTTP 400, error='fatigue_protection_exceeded'
  ```

  ---

  ## Testing

  ### Unit Tests
  - Hash determinism
  - Variant selection distribution
  - Conflict resolution fairness

  ### Integration Tests
  - Cache hit/miss scenarios
  - DSL evaluation with various attributes
  - Fatigue protection enforcement

  ### Load Tests
  - Cache effectiveness (99%+ hit rate expected)
  - Redis performance under load
  - Decision latency (p50, p95, p99)
