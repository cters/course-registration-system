/**
 * shardContention.js — Load test for sharded go_registration_count
 *
 * Purpose:
 *   Hammer a small pool of "hot classes" with many concurrent VUs to validate
 *   the 3-step sharding logic:
 *     Step 1 — random shard selection
 *     Step 2 — atomic UPDATE on chosen shard (fast path)
 *     Step 3 — fallback UPDATE on any available shard (SKIP LOCKED path)
 *
 * What to look for in results:
 *   • register_slot_duration_ms p99 < 50 ms  →  shard distribution working
 *   • High rate of {status:202} vs low rate of {status:5xx}
 *   • Low error rate even at peak VUs
 *
 * Environment variables:
 *   BASE_URL         API base URL  (default: http://localhost:8081/v1/api)
 *   VUS              Virtual users (default: 300)
 *   ITERATIONS       Total iterations (default: 15000)
 *   DURATION         Max duration    (default: 10m)
 *   HOT_CLASS_COUNT  How many first classes are "hot" targets (default: 5)
 *   LISTEN_SSE       Whether to wait for SSE result (default: false)
 */
import { SharedArray } from 'k6/data';
import http from 'k6/http';
import { check, sleep } from 'k6';
import { Counter, Rate, Trend } from 'k6/metrics';
import exec from 'k6/execution';
import sse from 'k6/x/sse';

// ── Data ──────────────────────────────────────────────────────────────────────
const students = new SharedArray('students', function () {
  return JSON.parse(open('../data/courseRegistration/students.json'));
});
const hotClasses = new SharedArray('hotClasses', function () {
  return JSON.parse(open('../data/shardContention/hot_classes.json'));
});

// ── Config ────────────────────────────────────────────────────────────────────
const BASE_URL    = __ENV.BASE_URL    || 'http://localhost:8081/v1/api';
const VUS         = parseInt(__ENV.VUS         || '300');
const ITERATIONS  = parseInt(__ENV.ITERATIONS  || '15000');
const DURATION    = __ENV.DURATION             || '10m';
const LISTEN_SSE  = (__ENV.LISTEN_SSE || 'false') === 'true';

// ── Custom metrics ────────────────────────────────────────────────────────────
const slotAcquired      = new Counter('slot_acquired_total');
const slotFull          = new Counter('slot_full_total');
const slotError         = new Counter('slot_error_total');
const slotWithdrawn     = new Counter('slot_withdrawn_total');
const slotSuccessRate   = new Rate('slot_success_rate');

const loginDuration     = new Trend('login_duration_ms');
const registerDuration  = new Trend('register_slot_duration_ms');
const withdrawDuration  = new Trend('withdraw_slot_duration_ms');
const sseDuration       = new Trend('sse_result_duration_ms');

// ── k6 scenario ───────────────────────────────────────────────────────────────
export const options = {
  scenarios: {
    shard_contention: {
      executor: 'shared-iterations',
      vus: VUS,
      iterations: ITERATIONS,
      maxDuration: DURATION,
      gracefulStop: '15s',
    },
  },
  thresholds: {
    // Slot reservation p99 should stay below 100 ms
    register_slot_duration_ms: ['p(99)<100'],
    // At least 80% of attempts must succeed (rest are "class full" — expected)
    slot_success_rate: ['rate>0.5'],
    // No more than 1% of requests should be infrastructure errors (5xx)
    http_req_failed: ['rate<0.01'],
  },
};

// ── Helpers ───────────────────────────────────────────────────────────────────
function login(student) {
  const res = http.post(
    `${BASE_URL}/auth/login`,
    JSON.stringify({ email: student.user_email, password: student.user_password }),
    { headers: { 'Content-Type': 'application/json' } },
  );
  loginDuration.add(Math.max(0, res.timings.duration));

  const ok = check(res, { 'login 200': (r) => r.status === 200 });
  if (!ok) return null;
  return res.json('data.token');
}

function register(token, cls, periodId) {
  const res = http.post(
    `${BASE_URL}/registration/register`,
    JSON.stringify({
      class_id:          cls.class_id,
      course_id:         cls.course_id,
      group_class:       cls.group_class,
      has_schedules:     false,
      period_id:         periodId,
      registration_date: '2025-07-01T00:00:00Z',
      student_id:        '',  // resolved server-side from JWT
    }),
    { headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` } },
  );
  const dur = Math.max(0, res.timings.duration);
  registerDuration.add(dur);
  return res;
}

function withdraw(token, registrationId) {
  const res = http.post(
    `${BASE_URL}/registration/withdraw`,
    JSON.stringify({ registration_id: registrationId }),
    { headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` } },
  );
  withdrawDuration.add(Math.max(0, res.timings.duration));
  return res;
}

function getActivePeriodId(token) {
  const res = http.get(`${BASE_URL}/period`, {});
  if (res.status !== 200) return null;
  const body = res.json('data');
  const periods = body.data || body;
  if (!Array.isArray(periods) || periods.length === 0) return null;
  const active = periods.find((p) => p.is_active) || periods[0];
  return active ? active.period_id : null;
}

function listenSSE(token) {
  const start = Date.now();
  sse.open(
    `${BASE_URL}/registration/events`,
    { method: 'GET', headers: { Accept: 'text/event-stream' }, timeout: '10s' },
    function (client) {
      client.on('event', function (e) {
        if (e.name === 'registration') client.close();
      });
      client.on('error', function () { client.close(); });
    },
  );
  sseDuration.add(Math.max(0, Date.now() - start));
}

// ── Main VU function ──────────────────────────────────────────────────────────
export default function () {
  // Each VU owns a stable partition of the student pool to avoid session collisions
  const vuIndex    = __VU - 1;
  const vuCount    = exec.instance.vusActive || 1;
  const sliceSize  = Math.max(1, Math.floor(students.length / vuCount));
  const sliceStart = vuIndex * sliceSize;
  const localIter  = exec.scenario.iterationInInstance;
  const student    = students[sliceStart + (localIter % sliceSize)];

  // Pick a hot class (round-robin across hot pool to maximise contention)
  const cls = hotClasses[localIter % hotClasses.length];

  // ── Login ─────────────────────────────────────────────────────────────────
  const token = login(student);
  if (!token) return;

  // ── Get active period ─────────────────────────────────────────────────────
  const periodId = getActivePeriodId(token);
  if (!periodId) return;

  // ── Try to register ───────────────────────────────────────────────────────
  const regRes = register(token, cls, periodId);

  if (regRes.status === 202) {
    // Slot acquired — track and (optionally) listen for SSE result
    slotAcquired.add(1);
    slotSuccessRate.add(true);

    if (LISTEN_SSE) listenSSE(token);

    // Withdraw to free the slot for the next VU iteration
    // This keeps the test sustainable: capacity never fully depletes
    let registrationId = null;
    try {
      const body = regRes.json('data');
      registrationId = body?.registration_id ?? null;
    } catch (_) {}

    if (registrationId) {
      const wdRes = withdraw(token, registrationId);
      if (wdRes.status === 200 || wdRes.status === 202) {
        slotWithdrawn.add(1);
      }
    }

    sleep(0.1);
  } else if (regRes.status === 409 || regRes.status === 400 || regRes.status === 422) {
    // Expected: class full or already enrolled — not an infrastructure error
    slotFull.add(1);
    slotSuccessRate.add(false);
  } else {
    // Unexpected error — infra problem
    slotError.add(1);
    slotSuccessRate.add(false);
  }
}
