import http from 'k6/http';
import { check, sleep } from 'k6';
import { uuidv4 } from 'https://jslib.k6.io/k6-utils/1.4.0/index.js';

// --- НАСТРОЙКИ НАГРУЗКИ ---

export const options = {
    stages: [
        // --- Ступень 1: 1000 VU ---
        { duration: '30s', target: 1000 },  // Разгон с 0 до 1 000
        { duration: '2m',  target: 1000 },  // Держим ровно 1 000 в течение 2 минут (Полка 1)

        // --- Ступень 2: 5000 VU ---
        { duration: '1m',  target: 5000 },  // Разгон с 1 000 до 5 000 (дал 1 минуту, чтобы не было слишком резкого спайка)
        { duration: '2m',  target: 5000 },  // Держим ровно 5 000 в течение 2 минут (Полка 2)

        // --- Завершение ---
        { duration: '30s', target: 0 },     // Плавное охлаждение до 0
    ],
    thresholds: {
        http_req_failed: ['rate<0.01'],
        http_req_duration: ['p(95)<200'],
    },
};

// --- НОВЫЕ СЛОВАРИ ДАННЫХ ---
const FEATURE_KEYS = [
    'button_text',
    'button_color',
    'discount',
    'default_language',
    'is_free'
];

const COUNTRIES = ['US', 'RU', 'KZ', 'BY', 'DE', 'GB', 'IN', 'BR'];
const PLATFORMS = ['ios', 'android', 'web', 'mobile_web'];
const APP_VERSIONS = ['1.0.0', '1.1.0', '1.1.5', '1.2.0', '2.0.0-beta'];

// --- ХЕЛПЕРЫ ---
const randomItem = (arr) => arr[Math.floor(Math.random() * arr.length)];
const randomInt = (min, max) => Math.floor(Math.random() * (max - min + 1)) + min;
const randomBool = () => Math.random() < 0.5;

const URL = 'http://localhost:80/decide';

export function setup() {
    return Array.from({ length: 10000 }, () => uuidv4());
}

export default function (users) {
    // 1. ИНИЦИАЛИЗАЦИЯ СЕССИИ (Генерируем данные юзера 1 раз на всю итерацию)
    const sessionId = randomItem(users);
    const sessionAttributes = {
        country: randomItem(COUNTRIES),
        platform: randomItem(PLATFORMS),
        app_version: randomItem(APP_VERSIONS),
        age: randomInt(14, 65),
        is_premium: randomBool()
    };

    const params = {
        headers: {
            'Content-Type': 'application/json',
        },
    };

    // 2. ИМИТАЦИЯ АКТИВНОСТИ ЮЗЕРА (Делаем от 1 до 4 запросов в рамках сессии)
    const requestsInSession = randomInt(1, 4);

    for (let i = 0; i < requestsInSession; i++) {
        const payload = JSON.stringify({
            feature_key: randomItem(FEATURE_KEYS), // Юзер может дернуть разные ключи (или тот же самый дважды)
            subject_id: sessionId,                 // ID не меняется!
            subject_attributes: sessionAttributes  // Атрибуты не меняются!
        });

        const res = http.post(URL, payload, params);

        check(res, {
            'status is 200': (r) => r.status === 200,
        });

        // Микро-пауза между запросами самого юзера (как будто страница грузит разные компоненты)
        // Если хочешь сымитировать, что SPA-приложение запрашивает все флаги разом параллельно,
        // то вместо цикла лучше использовать http.batch(). Но для начала и цикл отлично подойдет.
        sleep(randomInt(1, 3) * 0.01); // Пауза от 10ms до 30ms
    }

    // Пауза перед тем, как k6 "переродит" этого виртуального пользователя в нового
    sleep(0.05);
}