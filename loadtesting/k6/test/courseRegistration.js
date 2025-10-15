import { SharedArray } from 'k6/data';
import * as lib from '../lib/functions.js';
import { fail } from 'k6';

const students = new SharedArray('students', function () {
  return JSON.parse(open('../data/courseRegistration/students.json'));
});
const subjectKeywords = new SharedArray('subjectKeywords', function () {
  return JSON.parse(open('../data/courseRegistration/subjectKeywords.json'));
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
      maxVUs: 100,
      stages: [
        { target: 300, duration: '100s' },   
        { target: 300, duration: '400s' },    
        { target: 0, duration: '100s' },      
      ],
    },
  },
};

export default function () {
  const randomStudent = students[__VU % students.length];
  // const fiveRandomSubjects = subjectKeywords.slice(__VU % subjectKeywords.length, __VU % subjectKeywords.length + 5);
  // temporarily use all subjects due to small number of subjects
  const fiveRandomSubjects = subjectKeywords

  const student = lib.login(AUTH_BASE_URL, randomStudent);
  const token = student.token;
  for (const subject of fiveRandomSubjects) {
    const registrationPeriods = lib.getRegistrationPeriods(REGISTRATION_BASE_URL, token);

    const courses = lib.searchCourse(COURSE_BASE_URL, token, subject.keyword, registrationPeriods[0].SemesterID);

    const classes = lib.getCourseClasses(COURSE_BASE_URL, token, courses[0].class_id);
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
