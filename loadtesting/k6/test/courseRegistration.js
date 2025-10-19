import { SharedArray } from 'k6/data';
import * as lib from '../lib/functions.js';
import { fail } from 'k6';
import { cookieJar } from 'k6/http';
import exec from 'k6/execution';

const students = new SharedArray('students', function () {
  return JSON.parse(open('../data/courseRegistration/users.json'));
});
const subjectKeywords = new SharedArray('subjectKeywords', function () {
  return JSON.parse(open('../data/courseRegistration/subjectKeywords.json'));
});

const AUTH_BASE_URL = __ENV.AUTH_BASE_URL;
const COURSE_BASE_URL = __ENV.COURSE_BASE_URL;
const REGISTRATION_BASE_URL = __ENV.REGISTRATION_BASE_URL;

export let options = {
  vus: 50,
  iterations: 10000,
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

    const courses = lib.searchCourse(COURSE_BASE_URL, token, subjectKeywords[index].keyword, registrationPeriods[0].SemesterID);

    const classes = lib.getCourseClasses(COURSE_BASE_URL, token, courses[0].course_id);
    const idx = __VU % classes.length;
   
    if (lib.registerCourseClass(
      REGISTRATION_BASE_URL, 
      token, 
      classes[idx].class_id, 
      classes[idx].course_id, 
      classes[idx].group_class, 
      registrationPeriods[0].PeriodID,
      student.id, 
    ) === false ) {
      fail(`Failed to register course class for student`)
    }

  }
}
