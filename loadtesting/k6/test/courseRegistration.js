import { SharedArray } from 'k6/data';
import * as lib from '../lib/functions.js';
import { cookieJar } from 'k6/http';
import exec from 'k6/execution';
import { Trend } from 'k6/metrics';

const students = new SharedArray('students', function () {
  return JSON.parse(open('../data/courseRegistration/students.json'));
});
const subjectKeywords = new SharedArray('subjectKeywords', function () {
  return JSON.parse(open('../data/courseRegistration/subjectKeywords.json'));
});

const BASE_URL = __ENV.BASE_URL;
const LISTEN_SSE = (__ENV.LISTEN_SSE || 'false') === 'true';
const VUS        = parseInt(__ENV.VUS        || '200');
const ITERATIONS = parseInt(__ENV.ITERATIONS || '25000');
const DURATION   = __ENV.DURATION || '30m';

const AUTH_BASE_URL = BASE_URL;
const COURSE_BASE_URL = BASE_URL;
const REGISTRATION_BASE_URL = BASE_URL;

// Trends
const loginTrend = new Trend('login_duration_ms');
const loginSuccessTrend = new Trend('login_success_duration_ms');
const registrationPeriodTrend = new Trend('get_registration_period_duration_ms');
const registrationPeriodSuccessTrend = new Trend('get_registration_period_success_duration_ms');
const searchCourseTrend = new Trend('search_course_duration_ms');
const searchCourseSuccessTrend = new Trend('search_course_success_duration_ms');
const getCourseClassesTrend = new Trend('get_course_classes_duration_ms');
const getCourseClassesSuccessTrend = new Trend('get_course_classes_success_duration_ms');
const registerCourseClassTrend = new Trend('register_course_class_duration_ms');
const registerCourseClassSuccessTrend = new Trend('register_course_class_success_duration_ms');
const registrationEventTrend = new Trend('registration_event_listen_duration_ms');
const registrationEventSuccessTrend = new Trend('registration_event_listen_success_duration_ms');

export let options = {
  scenarios: {
    default: {
      executor: 'shared-iterations',
      vus: VUS,
      iterations: ITERATIONS,
      maxDuration: DURATION,
      gracefulStop: '10s',
    },
  },
};

export default function () {
  // ── Student assignment ────────────────────────────────────────────
  // Partition students by VU to avoid session rotation collisions.
  // Each VU "owns" a slice of the student pool and cycles within it
  // across iterations, so two VUs never login as the same student
  // simultaneously (which would trigger Redis session rotation → 401).
  const vuIndex   = __VU - 1;                                     // 0-based
  const vuCount   = exec.instance.vusActive || 1;
  const sliceSize = Math.floor(students.length / vuCount) || 1;
  const sliceStart = vuIndex * sliceSize;
  const localIter  = exec.scenario.iterationInInstance;           // per-VU counter
  const studentIdx = sliceStart + (localIter % sliceSize);
  const randomStudent = students[studentIdx];

  const randomStudentPayload = {
    email: randomStudent.user_email,
    password: randomStudent.user_password,
  };

  const fiveRandomSubjectIndices = [];
  for (let i = 0; i < 5; i++) {
    fiveRandomSubjectIndices.push((exec.scenario.iterationInTest + i) % subjectKeywords.length);
  }

  const student = lib.login(AUTH_BASE_URL, randomStudentPayload, loginTrend, loginSuccessTrend);
  const token = student.token;

  cookieJar().set(COURSE_BASE_URL, 'auth_token', token);
  cookieJar().set(REGISTRATION_BASE_URL, 'auth_token', token);

  const registrationPeriods = lib.getRegistrationPeriods(REGISTRATION_BASE_URL, token, registrationPeriodTrend, registrationPeriodSuccessTrend);

  // Prefer an active period; fall back to the first one
  const activePeriod = registrationPeriods.find(p => p.is_active) || registrationPeriods[0];

  for (const index of fiveRandomSubjectIndices) {

    const courses = lib.searchCourse(COURSE_BASE_URL, token, subjectKeywords[index].keyword, activePeriod.semester_id, searchCourseTrend, searchCourseSuccessTrend);

    const classes = lib.getCourseClasses(COURSE_BASE_URL, token, courses.courses[0].course_id, getCourseClassesTrend, getCourseClassesSuccessTrend);
    const idx = __VU % classes.length;
   
    const registered = lib.registerCourseClass(
      REGISTRATION_BASE_URL, 
      token, 
      classes[idx].class_id, 
      classes[idx].course_id, 
      classes[idx].group_class, 
      false,
      activePeriod.period_id,
      "2025-07-01T01:02:03Z",
      randomStudent.student_id,
      registerCourseClassTrend,
      registerCourseClassSuccessTrend,
    );

    // Only listen for SSE events when explicitly enabled (LISTEN_SSE=true).
    // SSE has no client-side timeout, so under load VUs can hang indefinitely
    // waiting for an event that never arrives (e.g. async processing failure).
    if (LISTEN_SSE && registered) {
      lib.listenToRegistrationEvents(
        REGISTRATION_BASE_URL, 
        token,
        registrationEventTrend,
        registrationEventSuccessTrend,
      );
    }

  }
}
