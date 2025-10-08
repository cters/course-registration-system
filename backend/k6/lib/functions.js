import http from 'k6/http';
import { check, fail } from 'k6';
// import sse from "k6/x/sse"

export function loginAndGetToken(auth_base_url, student) {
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
    fail(`Login failed: ${res.status}`);
  }

  const body = res.json();
  return body.data.token;
}

export function searchCourseClass(course_base_url, token, courseKeyword) {
  const searchUrl = `${course_base_url}/courses?search=${courseKeyword}`;
  const params = {
    headers: {
      'Authorization': `Bearer ${token}`,
    },
  };

  let classId = 1;
  return classId;
}


export function registerCourseClass(registration_base_url, token, classId) {
  const registerUrl = `${registration_base_url}/registration/register`;
  const payload = JSON.stringify({ 
    classId: classId
  });
  const params = {
    headers: {
      'Content-Type': 'application/json',
      'Authorization': `Bearer ${token}`,
    },
  };

  const res = http.post(registerUrl, payload, params);

  check(res, {
    'registration status is 202': (r) => r.status === 202,
  });
  return res.status === 202;
}

// export function listenToRegistrationEvents(registration_base_url, token) {
//   const streamUrl = `${registration_base_url}/registration/events`;
//   const params = {
//     method: 'GET',
//     headers: {
//       'Authorization': `Bearer ${token}`,
//     },
//   };

//   const response = sse.open(streamUrl, params, function (client){
//     // client.on('open', function (msg) {
//     //   console.log(`Message: ${msg.data}`);
//     // })

//     client.on('event', function (e) {
//       // console.log(`Event: ${e.event} - ${e.data}`);
//       if (e.event === 'registration_result') {
//         client.close();
//       }
//     })

//     client.on('error', function (e) {
//       console.log('An unexpected error occurred: ', e.error())
//     })
//   });
// }