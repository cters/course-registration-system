import { SharedArray } from 'k6/data';
import * as lib from '../lib/functions.js';
import { fail } from 'k6';
import { cookieJar } from 'k6/http';
import exec from 'k6/execution';

const students = new SharedArray('students', function () {
  return JSON.parse(open('../data/courseRegistration/students.json'));
});
const subjectKeywords = new SharedArray('subjectKeywords', function () {
  return JSON.parse(open('../data/courseRegistration/subjectKeywords.json'));
});

const BASE_URL = __ENV.BASE_URL;

const AUTH_BASE_URL = BASE_URL;
const COURSE_BASE_URL = BASE_URL;
const REGISTRATION_BASE_URL = BASE_URL;

// const AUTH_BASE_URL = "http://localhost:9091/v1/api"
// const COURSE_BASE_URL = "http://localhost:9092/v1/api"
// const REGISTRATION_BASE_URL = "http://localhost:9093/v1/api"

export let options = {
  iterations: 25000,
};

export default function () {
  const randomStudent = students[exec.scenario.iterationInTest % students.length];
  const randomStudentPayload = {
    email: randomStudent.user_email,
    password: randomStudent.user_password,
  };

  const fiveRandomSubjectIndices = [];
  for (let i = 0; i < 5; i++) {
    fiveRandomSubjectIndices.push((exec.scenario.iterationInTest + i) % subjectKeywords.length);
  }

  const student = lib.login(AUTH_BASE_URL, randomStudentPayload);
  const token = student.token;

  cookieJar().set(COURSE_BASE_URL, 'auth_token', token);
  cookieJar().set(REGISTRATION_BASE_URL, 'auth_token', token);

  const registrationPeriods = lib.getRegistrationPeriods(REGISTRATION_BASE_URL, token);

  for (const index of fiveRandomSubjectIndices) {

    const courses = lib.searchCourse(COURSE_BASE_URL, token, subjectKeywords[index].keyword, registrationPeriods[0].semester_id);

    const classes = lib.getCourseClasses(COURSE_BASE_URL, token, courses[0].course_id);
    const idx = __VU % classes.length;
   
    lib.registerCourseClass(
      REGISTRATION_BASE_URL, 
      token, 
      classes[idx].class_id, 
      classes[idx].course_id, 
      classes[idx].group_class, 
      false,
      registrationPeriods[0].period_id,
      "2025-07-01T01:02:03Z",
      randomStudent.student_id, 
    ) 

    lib.listenToRegistrationEvents(
      REGISTRATION_BASE_URL, 
      token, 
    );

  }
}
