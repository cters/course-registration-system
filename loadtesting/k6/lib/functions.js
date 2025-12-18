import http from 'k6/http';
import { check, fail } from 'k6';
import sse from "k6/x/sse"

export function login(auth_base_url, student) {
  const loginUrl = `${auth_base_url}/auth/login`;
  const payload = JSON.stringify(student);
  const params = {
    headers: {
      'Content-Type': 'application/json',
    },
  };

  const res = http.post(loginUrl, payload, params);

  if (
    ! check(res, {
      'login status is 200': (r) => r.status === 200,
    })
  ) {
    fail(`Login failed: ${res.status} ${res.body}`);
  }

  return res.json().data;
}

export function getRegistrationPeriods(registration_base_url, token) {
  const periodUrl = `${registration_base_url}/period`;
  const params = {
  };

  const res = http.get(periodUrl, params);
  
  if (
    ! check(res, {
      'get registration period status is 200': (r) => r.status === 200,
    })
  ) {
    fail(`Get registration period failed: ${res.status}`);
  }
  return res.json().data;
}

export function searchCourse(course_base_url, token, subjectId, semesterId) {
  const searchUrl = `${course_base_url}/course?subject_id=${subjectId}&semester=${semesterId}`;
  const params = {
  };

  const res = http.get(searchUrl, params);

  if (
    ! check(res, {
      'search course class status is 200': (r) => r.status === 200,
    })
  ) {
    fail(`Search course class failed: ${res.status}`);
  }

  return res.json().data; 
}

export function getCourseClasses(course_base_url, token, courseId) {
  const classesUrl = `${course_base_url}/class/course/${courseId}`;
  const params = {
  };

  const res = http.get(classesUrl, params);
  
  if (
    ! check(res, {
      'get course classes status is 200': (r) => r.status === 200,
    })
  ) {
    fail(`Get course classes failed: ${res.status}`);
  }

  return res.json().data;
}

export function registerCourseClass(registration_base_url, token, classId, courseId, groupClass, hasSchedules, periodId, registrationDate, studentId) {
  const registerUrl = `${registration_base_url}/registration/register`;
  const payload = JSON.stringify({ 
    class_id: classId, 
    course_id: courseId, 
    group_class: groupClass, 
    has_schedules: hasSchedules,
    period_id: periodId, 
    registration_date: registrationDate,
    student_id: studentId
  });
  const params = {
    headers: {
      'Content-Type': 'application/json',
    },
  };

  const res = http.post(registerUrl, payload, params);

  if (!check(res, {
    'registration status is 202': (r) => r.status === 202,
  })) {
    fail(`Register course class failed: ${res.status}`);
  }
  return res.status === 202;
}

export function listenToRegistrationEvents(registration_base_url, token) {
  const streamUrl = `${registration_base_url}/registration/events`;
  const params = {
    method: 'GET',
    headers: {
      // "Authorization": `Bearer ${token}`,
      "Accept": "text/event-stream"
    },
  };

  const _ = sse.open(streamUrl, params, function (client){
    // client.on('registration', function (e) {
    //   console.log(e.data)
    //   client.close();
    // })
    client.on('event', function (e) {
      if (e.name === 'registration') {
        if (!check(JSON.parse(e.data), {
          'registration result is enrolled': (data) => data.status ==='ENROLLED',
        })) {
          fail(`Registration failed: ${e.data}`);
        }
        client.close();
      }
    })
    client.on('error', function (e) {
      client.close();
      fail(`SSE connection error: ${e.error()}`);
    })
  });
}