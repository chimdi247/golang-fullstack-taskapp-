import http from 'k6/http';
import { check, group, sleep } from 'k6';
import { API } from './config.js';

const PASSWORD = 'Passw0rd123';
const JSON_HEADERS = { 'Content-Type': 'application/json' };

const params = (token, name) => {
  const headers = { ...JSON_HEADERS };
  if (token) headers.Authorization = `Bearer ${token}`;
  return { headers, tags: { name } }; // `name` tag keeps metric cardinality low (no ids in labels)
};
const json = (res, path) => { try { return res.json(path); } catch (_) { return undefined; } };
const rand = () => `${Date.now().toString(36)}${Math.floor(Math.random() * 1e9).toString(36)}`;

export function register(prefix = 'k6') {
  const email = `${prefix}-${rand()}@example.com`;
  const res = http.post(`${API}/auth/register`, JSON.stringify({ name: 'k6 user', email, password: PASSWORD }), params(null, 'POST /auth/register'));
  return { res, email, password: PASSWORD, token: json(res, 'token') };
}

export function login(email, password = PASSWORD) {
  const res = http.post(`${API}/auth/login`, JSON.stringify({ email, password }), params(null, 'POST /auth/login'));
  return { res, token: json(res, 'token') };
}

/**
 * Runs once: creates the accounts the VUs share. Every VU uses a JWT (like a real browser session) - bcrypt on every
 * iteration would make the test measure password hashing instead of the task API (see auth.js for that).
 * Two users are created so the load also exercises per-user scoping.
 */
export function bootstrap() {
  const users = [register('k6a'), register('k6b')];
  users.forEach((u) => {
    if (u.res.status !== 201) {
      throw new Error(`register failed: ${u.res.status} ${u.res.body} (apply tests/docker-compose.tests.yml to lift rate limits)`);
    }
  });
  return { tokens: users.map((u) => u.token) };
}

/** One realistic iteration: 50% list, 30% add, 10% complete, 10% delete (always on the caller's own tasks). */
export function userJourney({ tokens }) {
  const token = tokens[(__VU - 1) % tokens.length];
  const roll = Math.random();

  if (roll < 0.5) {
    group('list tasks', () => {
      const res = http.get(`${API}/todos`, params(token, 'GET /todos'));
      check(res, { 'list 200': (r) => r.status === 200, 'list is an array': (r) => Array.isArray(json(r)) });
    });
  } else if (roll < 0.8) {
    group('add task', () => {
      const res = http.post(`${API}/todos`, JSON.stringify({ body: `load test task ${rand()}` }), params(token, 'POST /todos'));
      check(res, { 'add 201': (r) => r.status === 201, 'has id': (r) => !!json(r, '_id') });
    });
  } else {
    group('complete / delete task', () => {
      const list = http.get(`${API}/todos`, params(token, 'GET /todos'));
      const id = json(list, '0._id');
      if (!id) return;
      if (roll < 0.9) {
        check(http.patch(`${API}/todos/${id}`, null, params(token, 'PATCH /todos/:id')), { 'complete 200': (r) => r.status === 200 });
      } else {
        check(http.del(`${API}/todos/${id}`, null, params(token, 'DELETE /todos/:id')), { 'delete 200': (r) => r.status === 200 });
      }
    });
  }
  sleep(Math.random() * 1.5 + 0.5); // think time
}
