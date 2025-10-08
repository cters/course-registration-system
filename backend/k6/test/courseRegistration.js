import { SharedArray } from 'k6/data';
import { loginAndGetToken, searchCourseClass, registerCourseClass } from '../lib/functions.js';

const students = new SharedArray('students', function () {
  return JSON.parse(open('./data/students.json'));
});
const subjectKeywords = new SharedArray('subjectKeywords', function () {
  return JSON.parse(open('./data/subjectKeywords.json'));
});

const AUTH_BASE_URL = __ENV.AUTH_BASE_URL;
const COURSE_BASE_URL = __ENV.COURSE_BASE_URL;
const REGISTRATION_BASE_URL = __ENV.REGISTRATION_BASE_URL;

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
  const fiveRandomSubjects = subjectKeywords.slice(__VU % subjectKeywords.length, __VU % subjectKeywords.length + 5);

  const token = loginAndGetToken(AUTH_BASE_URL, randomStudent);
  for (const subject of fiveRandomSubjects) {
    const classId = searchCourseClass(COURSE_BASE_URL, token, subject);
    const success = registerCourseClass(REGISTRATION_BASE_URL, token, classId);
  }
}
