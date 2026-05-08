import { SharedArray } from 'k6/data';
import { login } from '../lib/functions.js';
import { Trend } from 'k6/metrics';
import exec from 'k6/execution';

const students = new SharedArray('students', function () {
  return JSON.parse(open('../data/courseRegistration/students.json'));
});

const BASE_URL = __ENV.BASE_URL;

const AUTH_BASE_URL = BASE_URL;

// Trends
const loginTrend = new Trend('login_duration_ms');
const loginSuccessTrend = new Trend('login_success_duration_ms');

export let options = {
  iterations: 25000,
  duration: '30m',
};

export default function () {
  const randomStudent = students[exec.scenario.iterationInTest % students.length];
  const randomStudentPayload = {
    email: randomStudent.user_email,
    password: randomStudent.user_password,
  };

  login(AUTH_BASE_URL, randomStudentPayload, loginTrend, loginSuccessTrend);
}
