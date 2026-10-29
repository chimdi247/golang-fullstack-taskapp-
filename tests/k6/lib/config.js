// Inside the compose network the web container is http://frontend (nginx -> backend).
// From the host use BASE_URL=http://localhost.
export const BASE_URL = __ENV.BASE_URL || 'http://frontend';
export const API = `${BASE_URL}/api`;

// SLO-derived thresholds shared by the scenarios (override per test where it makes sense)
export const defaultThresholds = {
  http_req_failed: ['rate<0.01'],
  http_req_duration: ['p(95)<500', 'p(99)<1000'],
  checks: ['rate>0.99'],
};
