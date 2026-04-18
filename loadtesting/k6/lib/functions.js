import http from 'k6/http';
import { check, fail } from 'k6';
import sse from "k6/x/sse"

export function login(auth_base_url, student, loginTrend, loginSuccessTrend) {
  const loginUrl = `${auth_base_url}/auth/login`;
  const payload = JSON.stringify(student);
  const params = {
    headers: {
      'Content-Type': 'application/json',
    },
  };

  const res = http.post(loginUrl, payload, params);
  const dur = Math.max(0, res.timings.duration);
  loginTrend.add(dur);

  const success = check(res, {
    'login status is 200': (r) => r.status === 200,
  });
  
  if (success) {
    loginSuccessTrend.add(dur);
  } else {
    fail(`Login failed: ${res.status} ${res.body}`);
  }

  return res.json().data;
}

export function getRegistrationPeriods(registration_base_url, token, registrationPeriodTrend, registrationPeriodSuccessTrend) {
  const periodUrl = `${registration_base_url}/period`;
  const params = {
  };

  const res = http.get(periodUrl, params);
  // timings.duration is wall-clock based and can be negative under NTP correction
  const dur = Math.max(0, res.timings.duration);
  registrationPeriodTrend.add(dur);
  
  const success = check(res, {
    'get registration period status is 200': (r) => r.status === 200,
  });
  
  if (success) {
    registrationPeriodSuccessTrend.add(dur);
  } else {
    fail(`Get registration period failed: ${res.status}`);
  }
  const body = res.json().data;
  return body.data || body;
}

export function searchCourse(course_base_url, token, subjectId, semesterId, searchCourseTrend, searchCourseSuccessTrend) {
  const searchUrl = `${course_base_url}/course?subject_id=${subjectId}&semester_id=${semesterId}`;
  const params = {
  };

  const res = http.get(searchUrl, params);
  const dur = Math.max(0, res.timings.duration);
  searchCourseTrend.add(dur);

  const success = check(res, {
    'search course class status is 200': (r) => r.status === 200,
  });
  
  if (success) {
    searchCourseSuccessTrend.add(dur);
  } else {
    fail(`Search course failed: ${res.status}`);
  }

  return res.json().data; 
}

export function getCourseClasses(course_base_url, token, courseId, getCourseClassesTrend, getCourseClassesSuccessTrend) {
  const classesUrl = `${course_base_url}/class/course/${courseId}`;
  const params = {
  };

  const res = http.get(classesUrl, params);
  const dur = Math.max(0, res.timings.duration);
  getCourseClassesTrend.add(dur);
  
  const success = check(res, {
    'get course classes status is 200': (r) => r.status === 200,
  });
  
  if (success) {
    getCourseClassesSuccessTrend.add(dur);
  } else {
    fail(`Get course classes failed: ${res.status}`);
  }

  return res.json().data;
}

export function registerCourseClass(registration_base_url, token, classId, courseId, groupClass, hasSchedules, periodId, registrationDate, studentId, registerCourseClassTrend, registerCourseClassSuccessTrend) {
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
      'Authorization': `Bearer ${token}`,
    },
  };

  const res = http.post(registerUrl, payload, params);
  const dur = Math.max(0, res.timings.duration);
  registerCourseClassTrend.add(dur);

  const success = check(res, {
    'registration status is 202': (r) => r.status === 202,
  });
  
  if (success) {
    registerCourseClassSuccessTrend.add(dur);
  } else {
    fail(`Register course class failed: ${res.status}`);
  }
  return success;
}

export function listenToRegistrationEvents(registration_base_url, token, registrationEventTrend, registrationEventSuccessTrend) {
  const streamUrl = `${registration_base_url}/registration/events`;
  const params = {
    method: 'GET',
    headers: {
      // "Authorization": `Bearer ${token}`,
      "Accept": "text/event-stream"
    },
    timeout: '15s',
  };

  // Use Date.now() for both timestamps so the subtraction is consistent.
  // Clamp to 0 to guard against NTP wall-clock step-backward mid-measurement.
  const start = Date.now();
  let eventSuccess = false;
  
  const res = sse.open(streamUrl, params, function (client){
    client.on('event', function (e) {
      if (e.name === 'registration') {
        const checkResult = check(JSON.parse(e.data), {
          'registration result is enrolled': (data) => data.status ==='ENROLLED',
        });
        if (checkResult) {
          eventSuccess = true;
        }
        else {
          console.log(`Received registration event with unexpected data: ${e.data}`);
        }
      }
      // Always close on any SSE frame — avoids goroutine leak when the
      // server sends keepalive comments or an event with a different name.
      client.close();
    });
    client.on('error', function (e) {
      client.close();
    });
  });
  check(res, {
    'get registration result status is 200': (r) => r.status === 200,
  });
  if (res.status !== 200) {
    console.log(`Failed to connect to SSE stream: ${res.status} ${res.body}`);
  }

  const duration = Math.max(0, Date.now() - start);
  registrationEventTrend.add(duration);
  if (eventSuccess) {
    registrationEventSuccessTrend.add(duration);
  }
}