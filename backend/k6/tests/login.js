import { SharedArray } from 'k6/data';
import { loginAndGetToken } from '../lib/functions.js';

const students = new SharedArray('students', function () {
  return JSON.parse(open('../data/login/students.json'));
});

const AUTH_BASE_URL = __ENV.AUTH_BASE_URL;

export let options = {
  scenarios: {
    ramp_up_1krps: {
      executor: 'ramping-arrival-rate',
      startRate: 0,         
      timeUnit: '1s',
      preAllocatedVUs: 50,
      maxVUs: 300,           // Allow k6 to allocate more VUs as needed
      stages: [
        { target: 3000, duration: '100s' },   
        { target: 3000, duration: '400s' },    
        { target: 0, duration: '100s' },      
      ],
    },
  },
};

export default function () {
  const randomStudent = students[__VU % students.length];
  loginAndGetToken(AUTH_BASE_URL, randomStudent);
}
