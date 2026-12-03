// k6 load test of three API endpoints: show a board (50 cards), create a
// card, move a card. Each runs alone for DURATION with VUS virtual users.
// Run through bench/run.sh, which starts the app and passes BASE and TOKEN.
import http from 'k6/http';
import { check } from 'k6';

const BASE = __ENV.BASE;
const VUS = Number(__ENV.VUS || 20);
const DURATION = __ENV.DURATION || '20s';
const gap = 5; // seconds between scenarios
const secs = parseInt(DURATION, 10);
const params = {
    headers: { Authorization: `Bearer ${__ENV.TOKEN}`, 'Content-Type': 'application/json', Accept: 'application/json' },
};

const scenario = (exec, n) => ({
    executor: 'constant-vus',
    vus: VUS,
    duration: DURATION,
    exec,
    startTime: `${n * (secs + gap)}s`,
});

export const options = {
    scenarios: { show: scenario('show', 0), create: scenario('create', 1), move: scenario('move', 2) },
    // Per-scenario thresholds make k6 report each scenario's numbers.
    thresholds: {
        'http_req_failed{scenario:show}': ['rate<0.01'],
        'http_req_failed{scenario:create}': ['rate<0.01'],
        'http_req_failed{scenario:move}': ['rate<0.01'],
        'http_req_duration{scenario:show}': ['p(95)<10000'],
        'http_req_duration{scenario:create}': ['p(95)<10000'],
        'http_req_duration{scenario:move}': ['p(95)<10000'],
        'http_reqs{scenario:show}': ['count>0'],
        'http_reqs{scenario:create}': ['count>0'],
        'http_reqs{scenario:move}': ['count>0'],
    },
    summaryTrendStats: ['med', 'p(95)', 'p(99)', 'max'],
};

export function setup() {
    const board = http.post(`${BASE}/api/boards`, JSON.stringify({ name: 'Bench' }), params).json();
    const full = http.get(`${BASE}/api/boards/${board.id}`, params).json();
    const columns = full.columns.map((c) => c.id);
    const cards = [];
    for (let i = 0; i < 50; i++) {
        const res = http.post(
            `${BASE}/api/boards/${board.id}/cards`,
            JSON.stringify({ column_id: columns[i % columns.length], title: `Seed card ${i}` }),
            params,
        );
        cards.push(res.json().id);
    }

    return { board: board.id, columns, cards };
}

const pick = (list) => list[Math.floor(Math.random() * list.length)];

export function show(data) {
    check(http.get(`${BASE}/api/boards/${data.board}`, params), { 'show 200': (r) => r.status === 200 });
}

export function create(data) {
    const body = JSON.stringify({ column_id: pick(data.columns), title: `Card ${__VU}-${__ITER}` });
    check(http.post(`${BASE}/api/boards/${data.board}/cards`, body, params), { 'create 201': (r) => r.status === 201 });
}

export function move(data) {
    const body = JSON.stringify({ column_id: pick(data.columns) });
    check(http.patch(`${BASE}/api/boards/${data.board}/cards/${pick(data.cards)}/position`, body, params), {
        'move 200': (r) => r.status === 200,
    });
}

export function handleSummary(data) {
    return { '/out/summary.json': JSON.stringify(data) };
}
