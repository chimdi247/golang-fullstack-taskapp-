// STRESS: push beyond normal load in steps to find where it degrades, then check recovery (~14 min).
import { bootstrap, userJourney } from './lib/api.js';

export const options = {
  stages: [
    { duration: '2m', target: 100 },
    { duration: '3m', target: 200 },
    { duration: '3m', target: 400 },
    { duration: '3m', target: 600 },
    { duration: '3m', target: 0 },
  ],
  thresholds: { http_req_failed: ['rate<0.05'], http_req_duration: ['p(95)<1500'] },
  tags: { test: 'stress' },
};
export const setup = bootstrap;
export default (ctx) => userJourney(ctx);
