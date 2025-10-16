import http from 'k6/http';
import { check } from 'k6';
import { SharedArray } from 'k6/data';

const students = new SharedArray('students', function () {
  return JSON.parse(open('./data/login_students.json'));
});

const BASE_URL = __ENV.BASE_URL;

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
        // { target: 2000, duration: '5s' },   
        // { target: 2000, duration: '60s' },    
        // { target: 0, duration: '5s' },      
      ],
    },
  },
};

export default function () {
  const url = `${BASE_URL}/auth/login`;

  const randomStudent = students[Math.floor(Math.random() * students.length)];

  const payload = JSON.stringify(randomStudent);

  const params = {
    headers: {
      'Content-Type': 'application/json',
    },
  };

  let res = http.post(url, payload, params);

  check(res, {
    'status is 200': (r) => r.status === 200,
  });
}
