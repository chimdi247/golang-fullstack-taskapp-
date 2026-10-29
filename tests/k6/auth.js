// AUTH: registration + login + forgot-password under load. bcrypt (cost 12) is deliberately CPU-bound, so this is the
// most expensive path of the app: it tells you how many sign-ins per second the backend sustains and whether the
// per-IP rate limits behave (run with the test overlay, which lifts them).
import http from 'k6/http';
import { check, sleep } from 'k6';
import { API } from './lib/config.js';
import { login, register } from './lib/api.js';

export const options = {
  stages: [
    { duration: '1m', target: 5 },
    { duration: '3m', target: 15 },
    { duration: '1m', target: 0 },
  ],
  thresholds: { http_req_failed: ['rate<0.02'], 'http_req_duration{name:POST /auth/login}': ['p(95)<1500'] },
  tags: { test: 'auth' },
};

export default function () {
  const u = register('k6auth');
  check(u.res, { 'register 201': (r) => r.status === 201 });

  const ok = login(u.email);
  check(ok.res, { 'login 200': (r) => r.status === 200, 'token issued': () => !!ok.token });

  const bad = login(u.email, 'WrongPass123');
  check(bad.res, { 'wrong password 401': (r) => r.status === 401 });

  const forgot = http.post(`${API}/auth/forgot-password`, JSON.stringify({ email: u.email }), { headers: { 'Content-Type': 'application/json' }, tags: { name: 'POST /auth/forgot-password' } });
  check(forgot, { 'forgot 200': (r) => r.status === 200 });

  sleep(1);
}
