// SPIKE: sudden surge then immediate drop (a post / newsletter sends everybody to the app at once). Watch p95 and the
// recovery afterwards (~5 min).
import { bootstrap, userJourney } from './lib/api.js';

export const options = {
  stages: [
    { duration: '30s', target: 20 },
    { duration: '10s', target: 800 },
    { duration: '1m', target: 800 },
    { duration: '10s', target: 20 },
    { duration: '2m', target: 20 },
    { duration: '10s', target: 0 },
  ],
  thresholds: { http_req_failed: ['rate<0.10'], http_req_duration: ['p(95)<3000'] },
  tags: { test: 'spike' },
};
export const setup = bootstrap;
export default (ctx) => userJourney(ctx);
