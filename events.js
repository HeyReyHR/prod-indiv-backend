import http from 'k6/http';
import { check, sleep } from 'k6';
import { uuidv4 } from 'https://jslib.k6.io/k6-utils/1.4.0/index.js';

// --- НАСТРОЙКИ НАГРУЗКИ ---
export const options = {
    stages: [
        // --- Ступень 1: 1000 VU ---
        { duration: '30s', target: 1000 },
        { duration: '2m',  target: 1000 },

        // --- Ступень 2: 5000 VU ---
        { duration: '1m',  target: 5000 },
        { duration: '2m',  target: 5000 },

        // --- Завершение ---
        { duration: '30s', target: 0 },
    ],
    thresholds: {
        http_req_failed: ['rate<0.01'],
        http_req_duration: ['p(95)<200'],
    },
};

// --- СЛОВАРИ ДАННЫХ ---
const EVENT_TYPES = ['exposure', 'conversion', 'diagnostic'];

const CONVERSION_NAMES  = ['purchase', 'signup', 'checkout_complete', 'trial_started', 'upgrade'];
const EXPOSURE_NAMES    = ['banner_shown', 'modal_opened', 'feature_seen', 'onboarding_step'];
const DIAGNOSTIC_NAMES  = ['error_occurred', 'timeout', 'fallback_used', 'sdk_init'];

const EXPERIMENT_IDS = ['exp_checkout_v2', 'exp_onboarding_flow', 'exp_pricing_page', 'exp_banner_cta', 'exp_dark_mode'];
const VARIANT_IDS    = ['control', 'variant_a', 'variant_b', 'variant_c'];
const PLATFORMS      = ['ios', 'android', 'web', 'mobile_web'];
const COUNTRIES      = ['US', 'RU', 'KZ', 'BY', 'DE', 'GB', 'IN', 'BR'];
const APP_VERSIONS   = ['1.0.0', '1.1.0', '1.1.5', '1.2.0', '2.0.0-beta'];

// --- ХЕЛПЕРЫ ---
const randomItem   = (arr) => arr[Math.floor(Math.random() * arr.length)];
const randomInt    = (min, max) => Math.floor(Math.random() * (max - min + 1)) + min;
const randomBool   = () => Math.random() < 0.5;
const randomFloat  = (min, max) => parseFloat((Math.random() * (max - min) + min).toFixed(2));
const nowISO       = () => new Date().toISOString();

const EVENT_NAME_BY_TYPE = {
    exposure:    EXPOSURE_NAMES,
    conversion:  CONVERSION_NAMES,
    diagnostic:  DIAGNOSTIC_NAMES,
};

// Генерим реалистичные properties в зависимости от типа события
function buildProperties(eventType, eventName) {
    const base = {
        platform:    randomItem(PLATFORMS),
        country:     randomItem(COUNTRIES),
        app_version: randomItem(APP_VERSIONS),
    };

    if (eventType === 'conversion') {
        return {
            ...base,
            revenue:      randomFloat(0.99, 299.99),
            currency:     randomItem(['USD', 'EUR', 'RUB']),
            is_first_buy: randomBool(),
        };
    }

    if (eventType === 'exposure') {
        return {
            ...base,
            viewport_width:  randomInt(320, 2560),
            is_above_fold:   randomBool(),
        };
    }

    // diagnostic
    return {
        ...base,
        error_code:    randomInt(400, 599),
        retry_count:   randomInt(0, 3),
        is_fatal:      randomBool(),
    };
}

const URL = 'http://localhost:80/events';

const params = {
    headers: { 'Content-Type': 'application/json' },
};

// --- СЦЕНАРИЙ ---
export default function () {
    // Инициализация сессии — данные юзера фиксируем на всю итерацию
    const subjectId     = uuidv4();
    const experimentId  = randomItem(EXPERIMENT_IDS);
    const variantId     = randomItem(VARIANT_IDS);
    const decisionId    = uuidv4(); // одно decision на сессию (одно назначение в эксперимент)

    // Юзер генерит от 1 до 4 событий в рамках одной сессии
    const eventsInSession = randomInt(1, 4);

    for (let i = 0; i < eventsInSession; i++) {
        const eventType = randomItem(EVENT_TYPES);
        const eventName = randomItem(EVENT_NAME_BY_TYPE[eventType]);

        const payload = JSON.stringify({
            event_type:      eventType,
            event_name:      eventName,
            subject_id:      subjectId,       // не меняется внутри сессии
            decision_id:     decisionId,      // не меняется внутри сессии
            experiment_id:   experimentId,    // не меняется внутри сессии
            variant_id:      variantId,       // не меняется внутри сессии
            timestamp:       nowISO(),
            idempotency_key: uuidv4(),        // уникален для каждого события — защита от 409
            properties:      buildProperties(eventType, eventName),
        });

        const res = http.post(URL, payload, params);

        check(res, {
            'status is 202': (r) => r.status === 202,
            'has event_id':  (r) => {
                try { return JSON.parse(r.body).event_id !== undefined; }
                catch { return false; }
            },
        });

        // Микро-пауза между событиями одного юзера (10–30ms)
        sleep(randomInt(1, 3) * 0.01);
    }

    // Пауза между итерациями VU
    sleep(0.05);
}