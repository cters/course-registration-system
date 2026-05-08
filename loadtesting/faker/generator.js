import fs, { createWriteStream } from 'fs';
import path from 'path';
import { fakerVI as faker } from '@faker-js/faker';

// ── Base Generator ──────────────────────────────────────────────────────────

class Generator {
  constructor(cwd = process.cwd()) {
    this.cwd = cwd;
  }

  readJSON(relPath) {
    const p = path.resolve(this.cwd, relPath);
    return JSON.parse(fs.readFileSync(p, 'utf8'));
  }

  writeJSON(relPath, data) {
    const p = path.resolve(this.cwd, relPath);
    const dir = path.dirname(p);
    if (!fs.existsSync(dir)) fs.mkdirSync(dir, { recursive: true });
    return new Promise((resolve, reject) => {
      const stream = createWriteStream(p, 'utf8');
      stream.on('error', reject);
      stream.on('finish', resolve);
      stream.write(JSON.stringify(data, null, 2));
      stream.end();
    });
  }

  writeCSV(relPath, headerFields, rows, append = false) {
    const p = path.resolve(this.cwd, relPath);
    const dir = path.dirname(p);
    if (!fs.existsSync(dir)) fs.mkdirSync(dir, { recursive: true });
    return new Promise((resolve, reject) => {
      const stream = createWriteStream(p, { flags: append ? 'a' : 'w', encoding: 'utf8' });
      const escape = this.escapeCSVCell;
      stream.on('error', reject);
      stream.on('finish', resolve);
      if (!append) {
        stream.write(headerFields.map(escape).join(',') + '\n');
      }
      for (const row of rows) {
        stream.write(headerFields.map(f => escape(row[f])).join(',') + '\n');
      }
      stream.end();
    });
  }

  escapeCSVCell(value) {
    if (value === null || value === undefined) return '';
    const s = String(value);
    const escaped = s.replace(/"/g, '""');
    if (/[",\n\r]/.test(s)) return `"${escaped}"`;
    return escaped;
  }

  // Clamped normal distribution (approximate Box-Muller)
  normalRandom(mean, stddev, min = -Infinity, max = Infinity) {
    let u = 0, v = 0;
    while (u === 0) u = Math.random();
    while (v === 0) v = Math.random();
    const z = Math.sqrt(-2.0 * Math.log(u)) * Math.cos(2.0 * Math.PI * v);
    return Math.max(min, Math.min(max, z * stddev + mean));
  }
}

// ── Room Generator ──────────────────────────────────────────────────────────

class RoomGenerator extends Generator {
  constructor(options = {}) {
    super(options.cwd);
    this.roomOutCsv = options.roomOutCsv || 'data/rooms.csv';
    this.roomFields = ['room_id', 'room_name', 'room_building', 'room_capacity'];
    this.buildings = options.buildings || [
      { code: 'H1', rooms: 6, capRange: [30, 60] },
      { code: 'H2', rooms: 6, capRange: [30, 60] },
      { code: 'H3', rooms: 6, capRange: [40, 80] },
      { code: 'H6', rooms: 4, capRange: [80, 150] },
      { code: 'B1', rooms: 6, capRange: [30, 50] },
      { code: 'B3', rooms: 4, capRange: [50, 100] },
      { code: 'B4', rooms: 4, capRange: [50, 120] },
      { code: 'B6', rooms: 4, capRange: [80, 200] },
      { code: 'B8', rooms: 4, capRange: [40, 80] },
      { code: 'B10', rooms: 4, capRange: [100, 300] },
    ];
  }

  async generate() {
    let roomId = 1;
    const rooms = [];
    for (const b of this.buildings) {
      const [lo, hi] = b.capRange;
      const step = (hi - lo) / Math.max(1, b.rooms - 1);
      for (let i = 0; i < b.rooms; i++) {
        const cap = Math.round(lo + step * i);
        rooms.push({
          room_id: roomId,
          room_name: String(101 + i),
          room_building: b.code,
          room_capacity: cap,
        });
        roomId++;
      }
    }
    await this.writeCSV(this.roomOutCsv, this.roomFields, rooms, false);
    return rooms;
  }
}

// ── Lecturer Pool ───────────────────────────────────────────────────────────

class LecturerPool extends Generator {
  constructor(options = {}) {
    super(options.cwd);
    this.count = options.count || 30;
  }

  generate() {
    const lectures = [];
    for (let i = 0; i < this.count; i++) {
      const sex = i % 3 === 0 ? 'female' : 'male';
      const fullName = faker.person.fullName(sex);
      const degree = faker.helpers.arrayElement(['Dr.', 'Assoc.Prof.', 'Prof.', 'MSc.', 'PhD.']);
      lectures.push({ name: fullName, title: degree, id: `INST${String(i + 1).padStart(3, '0')}` });
    }
    return lectures;
  }
}

// ── Course Generator (spread across semesters) ──────────────────────────────

// Subject level → preferred semester mapping (based on HCMUT CS curriculum)
const SUBJECT_LEVELS = {
  LA1003: 1, LA1005: 2, LA1007: 3, LA1009: 4,
  MT1003: 1, MT1005: 2, MT1007: 2, MT2013: 4,
  PH1003: 1, PH1007: 2, CH1003: 5,
  CO1005: 1, CO1023: 1, CO1007: 2, CO1027: 2,
  CO2003: 3, CO2007: 3, CO2011: 3, CO2017: 4, CO2039: 4,
  CO2013: 5, CO2001: 5, CO3001: 5, CO3005: 6, CO3093: 5,
  CO3335: 6, CO4029: 7, CO4337: 8,
  SP1031: 3, SP1033: 4, SP1035: 5, SP1039: 6, SP1037: 7,
  SP1007: 6, MI1003: 2, CO4031: 1,
  CO3033: 7, CO3035: 7, CO3037: 7, CO3041: 7, CO3043: 7,
  CO3045: 7, CO3047: 7, CO3049: 7, CO3051: 7, CO3057: 7,
  CO3059: 7, CO3061: 7, CO3065: 7, CO3067: 7, CO3069: 7,
  CO3071: 7, CO3083: 7, CO3085: 7, CO3089: 7,
  CO3011: 7, CO3013: 7, CO3015: 7, CO3017: 7,
  CO3021: 7, CO3023: 7, CO3027: 7, CO3029: 7, CO3031: 7,
};

class CourseGenerator extends Generator {
  constructor(options = {}) {
    super(options.cwd);
    this.subjectIdsPath = options.subjectIdsPath || 'subject_ids.json';
    this.courseOutCsv = options.courseOutCsv || 'data/courses.csv';
    this.courseFields = ['course_id', 'subject_id', 'semester_id'];
  }

  randomCourse(index, subject_id) {
    const level = SUBJECT_LEVELS[subject_id] || 4;
    // Map level → semester: some courses appear in one semester, some in two
    const semesters = [level];
    if (level < 6 && faker.number.int({ min: 1, max: 10 }) <= 3) {
      semesters.push(level + 1); // re-offered next semester
    }
    return { course_id: index + 100, subject_id, semester_id: semesters[0] };
  }

  async generate() {
    const subjectIds = this.readJSON(this.subjectIdsPath).map(s => s.subject_id);
    const courses = subjectIds.map((sid, i) => this.randomCourse(i, sid));
    await this.writeCSV(this.courseOutCsv, this.courseFields, courses, false);
    return courses;
  }
}

// ── Class Generator (realistic capacities, rooms, lecturers, groups) ────────

class ClassGenerator extends Generator {
  constructor(options = {}) {
    super(options.cwd);
    this.classOutCsv = options.classOutCsv || 'data/classes.csv';
    this.classFields = [
      'class_id', 'semester_id', 'course_id', 'subject_id',
      'class_semester', 'group_class', 'theory_capacity',
      'practice_capacity', 'room_id', 'language',
      'theory_lecturer', 'practice_lecturer', 'theory_instructor_id',
      'practice_instructor_id', 'practice_room_id',
    ];
    // Realistic group labels: L = lecture theory, B = lab/practice, TN = experiment
    this.classGroups = options.classGroups || ['L01', 'L02', 'B01', 'B02'];
    this.classSemester = options.classSemester || process.env.CLASS_SEMESTER || '20251';
  }

  randomClass(index, groupindex, course_id, subject_id, groupClass, rooms, lecturers, semesterId) {
    const level = SUBJECT_LEVELS[subject_id] || 4;
    const isLectureGroup = groupClass.startsWith('L');
    const isSmallSubject = ['SP1031', 'SP1033', 'SP1035', 'SP1037', 'SP1039', 'SP1007', 'MI1003'].includes(subject_id);

    let theoryCap, practiceCap;
    if (isSmallSubject) {
      theoryCap = faker.number.int({ min: 40, max: 80 });
      practiceCap = 0;
    } else if (level <= 2) {
      theoryCap = faker.number.int({ min: 60, max: 150 });
      practiceCap = isLectureGroup ? faker.number.int({ min: 30, max: 60 }) : 0;
    } else if (level <= 4) {
      theoryCap = faker.number.int({ min: 45, max: 100 });
      practiceCap = isLectureGroup ? faker.number.int({ min: 20, max: 45 }) : 0;
    } else {
      theoryCap = faker.number.int({ min: 30, max: 80 });
      practiceCap = isLectureGroup ? faker.number.int({ min: 15, max: 35 }) : 0;
    }

    // Assign a room that fits theory capacity
    const fitRooms = rooms.filter(r => r.room_capacity >= theoryCap);
    const room = fitRooms.length > 0 ? faker.helpers.arrayElement(fitRooms) : faker.helpers.arrayElement(rooms);

    const theoryLec = faker.helpers.arrayElement(lecturers);
    const practiceLec = Math.random() > 0.5 ? faker.helpers.arrayElement(lecturers) : theoryLec;
    const lang = faker.helpers.weightedArrayElement([
      { value: 'Vietnamese', weight: 7 },
      { value: 'English', weight: 3 },
    ]);

    return {
      class_id: index * 4 + groupindex + 100,
      semester_id: semesterId,
      course_id,
      subject_id,
      class_semester: this.classSemester,
      group_class: groupClass,
      theory_capacity: theoryCap,
      practice_capacity: practiceCap,
      room_id: room.room_id,
      language: lang,
      theory_lecturer: `${theoryLec.title} ${theoryLec.name}`,
      practice_lecturer: `${practiceLec.title} ${practiceLec.name}`,
      theory_instructor_id: theoryLec.id,
      practice_instructor_id: practiceLec.id,
      practice_room_id: isLectureGroup ? room.room_id : null,
    };
  }

  async generate(courses, rooms, lecturers) {
    const classes = courses.flatMap((course, index) =>
      this.classGroups.map((group, gi) =>
        this.randomClass(index, gi, course.course_id, course.subject_id, group, rooms, lecturers, course.semester_id)));
    await this.writeCSV(this.classOutCsv, this.classFields, classes, false);
    return classes;
  }
}

// ── Schedule Generator ──────────────────────────────────────────────────────

const DAY_NAMES = { 2: 'Monday', 3: 'Tuesday', 4: 'Wednesday', 5: 'Thursday', 6: 'Friday', 7: 'Saturday' };
const PERIOD_TIMES = [
  null,
  { start: '06:00', end: '06:50' }, { start: '07:00', end: '07:50' }, { start: '08:00', end: '08:50' },
  { start: '09:00', end: '09:50' }, { start: '10:00', end: '10:50' }, { start: '11:00', end: '11:50' },
  { start: '12:30', end: '13:20' }, { start: '13:30', end: '14:20' }, { start: '14:30', end: '15:20' },
  { start: '15:30', end: '16:20' }, { start: '16:30', end: '17:20' }, { start: '17:30', end: '18:20' },
];

function weeksToMask(weeksStr) {
  if (!weeksStr) return 0;
  let mask = 0n;
  for (const w of weeksStr.split('|')) {
    const n = parseInt(w, 10);
    if (n >= 1 && n <= 52) mask |= (1n << BigInt(n - 1));
  }
  return Number(mask);
}

class ScheduleGenerator extends Generator {
  constructor(options = {}) {
    super(options.cwd);
    this.scheduleOutCsv = options.scheduleOutCsv || 'data/schedules.csv';
    this.scheduleFields = [
      'schedule_id', 'class_id', 'subject_id', 'class_group',
      'day_of_week', 'period_start', 'period_end', 'room_id', 'campus',
      'weeks', 'weeks_mask', 'time_slot', 'room_name', 'building', 'day_of_week_name',
    ];
    this.campus = options.campus || 'BK-DiAn';
    // Standard 15 teaching weeks in a typical VN semester
    this.defaultWeeks = '35|36|37|38|39|40|41|42|43|44|45|46|47|48|49|50';
  }

  randomSchedule(scheduleId, cls, rooms) {
    const day = faker.number.int({ min: 2, max: 7 });
    const periodsPerSession = cls.group_class.startsWith('L') ? 2 : 3;
    const startPeriod = faker.number.int({ min: 1, max: 12 - periodsPerSession + 1 });
    const endPeriod = startPeriod + periodsPerSession - 1;

    const pStart = PERIOD_TIMES[startPeriod];
    const pEnd = PERIOD_TIMES[endPeriod];
    const timeSlot = `${pStart.start}-${pEnd.end}`;

    const room = faker.helpers.arrayElement(rooms);
    const weeks = this.defaultWeeks;
    const weeksMask = weeksToMask(weeks);

    return {
      schedule_id: scheduleId,
      class_id: cls.class_id,
      subject_id: cls.subject_id,
      class_group: cls.group_class,
      day_of_week: day,
      period_start: startPeriod,
      period_end: endPeriod,
      room_id: room.room_id,
      campus: this.campus,
      weeks,
      weeks_mask: weeksMask,
      time_slot: timeSlot,
      room_name: room.room_name,
      building: room.room_building,
      day_of_week_name: DAY_NAMES[day],
    };
  }

  async generate(classes, rooms) {
    let scheduleId = 1;
    const schedules = [];
    for (const cls of classes) {
      // Each class gets 1-2 schedule slots per week
      const slotCount = faker.helpers.weightedArrayElement([
        { value: 1, weight: 3 }, { value: 2, weight: 7 },
      ]);
      for (let s = 0; s < slotCount; s++) {
        schedules.push(this.randomSchedule(scheduleId++, cls, rooms));
      }
    }
    await this.writeCSV(this.scheduleOutCsv, this.scheduleFields, schedules, false);
    return schedules;
  }
}

// ── User Generator ──────────────────────────────────────────────────────────

class UserGenerator extends Generator {
  constructor(options = {}) {
    super(options.cwd);
    this.userOutCSV = options.userOutCsv || 'data/users.csv';
    this.userFields = [
      'user_id', 'user_account', 'user_password', 'user_email',
      'user_name', 'user_phone', 'user_salt', 'user_gender', 'user_identity_card',
    ];
  }

  randomUser(index) {
    const sex = index % 5 === 0 ? 'female' : 'male';
    const firstName = faker.person.firstName(sex);
    const lastName = faker.person.lastName(sex);
    const user_id = index + 10000;
    const user_name = `${lastName} ${firstName}`;
    const user_account = `${faker.internet.username({ firstName, lastName })}.${index}`;
    const user_email = `${user_account}@hcmut.edu.vn`;
    const user_phone = `0${faker.string.numeric(8)}${index % 10}`;
    return {
      user_id, user_account,
      user_password: '35be8821d78848c2009b7fd75cdb74538a450902f5824f75ca49492c0e02f098',
      user_email, user_name, user_phone,
      user_salt: '34c7c9a65171805513a47c0eb72ac19c',
      user_gender: sex === 'female' ? 1 : 0,
      user_identity_card: faker.string.numeric(12),
    };
  }

  async generate(count = 1000) {
    const users = Array.from({ length: count }, (_, i) => this.randomUser(i));
    await this.writeCSV(this.userOutCSV, this.userFields, users, false);
    return users;
  }
}

// ── Student Generator ───────────────────────────────────────────────────────

class StudentGenerator extends UserGenerator {
  constructor(options = {}) {
    super(options);
    this.studentOutJson = options.studentOutJson || 'data/students.json';
    this.studentOutCsv = options.studentOutCsv || 'data/students.csv';
    this.studentFields = [
      'student_id', 'student_credit', 'student_enrollment_year',
      'student_admission_date', 'student_gpa', 'student_department_id', 'user_id',
    ];
    this.departments = options.departments || [5];
    this.enrollmentYears = options.enrollmentYears || [2020, 2021, 2022, 2023, 2024];
  }

  randomStudent(index, user_id) {
    const enrollmentYear = faker.helpers.arrayElement(this.enrollmentYears);
    const admissionDate = faker.date.between({
      from: new Date(`${enrollmentYear}-01-01`),
      to: new Date(`${enrollmentYear}-12-31`),
    }).toISOString().split('T')[0];
    const currentYear = new Date().getFullYear();
    const yearsInSchool = Math.max(1, currentYear - enrollmentYear);
    return {
      student_id: ((enrollmentYear % 100) * 100000) + index,
      student_credit: faker.number.int({ min: 0, max: yearsInSchool * 20 }),
      student_enrollment_year: enrollmentYear,
      student_admission_date: admissionDate,
      student_gpa: parseFloat(faker.number.float({ min: 1.0, max: 4.0, fractionDigits: 2 })),
      student_department_id: faker.helpers.arrayElement(this.departments),
      user_id,
    };
  }

  async generate(count = 10000) {
    const users = await super.generate(count);
    const students = users.map((user, i) => this.randomStudent(i, user.user_id));
    const studentsForJson = students.map((student, i) => ({
      student_id: student.student_id.toString(),
      user_email: users[i].user_email,
      user_password: 'student1',
    }));
    await this.writeJSON(this.studentOutJson, studentsForJson);
    await this.writeCSV(this.studentOutCsv, this.studentFields, students, false);
    return { users, students };
  }
}

// ── Student Course Term Generator (bell-curve grades, realistic pass rates) ─

class StudentCourseTermGenerator extends Generator {
  constructor(options = {}) {
    super(options.cwd);
    this.sctOutCsv = options.sctOutCsv || 'data/student_course_terms.csv';
    this.sctFields = [
      'student_id', 'course_id', 'subject_id', 'class_id',
      'semester_id', 'grade', 'status', 'subject_credits',
    ];
    // Prerequisite subjects with their position in subject_ids.json
    // index → course_id = index+100, class_id = index*4+100 (first group)
    this.prerequisiteSubjects = [
      { subjectId: 'LA1003', credit: 2, index: 0 },
      { subjectId: 'LA1005', credit: 2, index: 1 },
      { subjectId: 'LA1007', credit: 2, index: 2 },
      { subjectId: 'MT1003', credit: 4, index: 4 },
      { subjectId: 'MT1007', credit: 3, index: 6 },
      { subjectId: 'CO1005', credit: 4, index: 11 },
      { subjectId: 'CO1023', credit: 3, index: 12 },
      { subjectId: 'CO1007', credit: 4, index: 13 },
      { subjectId: 'CO1027', credit: 3, index: 14 },
      { subjectId: 'CO2003', credit: 4, index: 15 },
      { subjectId: 'SP1031', credit: 3, index: 28 },
      { subjectId: 'SP1033', credit: 2, index: 29 },
      { subjectId: 'SP1035', credit: 2, index: 30 },
      { subjectId: 'SP1039', credit: 2, index: 31 },
      { subjectId: 'CO3335', credit: 3, index: 25 },
      { subjectId: 'CO4029', credit: 3, index: 26 },
    ];
    // Some bonus elective subjects for richer student transcripts
    this.electiveSubjects = [
      { subjectId: 'CO2007', credit: 4, index: 16 },
      { subjectId: 'CO2013', credit: 4, index: 20 },
      { subjectId: 'CO3001', credit: 4, index: 22 },
      { subjectId: 'CO3093', credit: 4, index: 24 },
      { subjectId: 'CO3037', credit: 3, index: 37 },
      { subjectId: 'CO3051', credit: 3, index: 46 },
    ];
    this.semesterId = options.semesterId || process.env.SEMESTER_ID || '4';
    // Pass rate for prerequisite subjects (high to ensure registration tests work)
    this.passRate = options.passRate || 0.88;
  }

  async generate(students) {
    const rows = [];
    const gen = this;

    for (const student of students) {
      // Always generate prerequisite records
      for (const subj of this.prerequisiteSubjects) {
        const grade = gen.normalRandom(7.0, 1.5, 0, 10);
        const passed = grade >= 4.0 && Math.random() < gen.passRate;
        rows.push({
          student_id: student.student_id,
          course_id: subj.index + 100,
          subject_id: subj.subjectId,
          class_id: subj.index * 4 + 100,
          semester_id: gen.semesterId,
          grade: grade.toFixed(2),
          status: passed ? 'completed' : 'failed',
          subject_credits: passed ? subj.credit : 0,
        });
      }
      // Random subset of elective subjects (~40% chance each)
      for (const subj of this.electiveSubjects) {
        if (Math.random() < 0.40) {
          const grade = gen.normalRandom(6.5, 1.8, 0, 10);
          const passed = grade >= 4.0 && Math.random() < 0.85;
          rows.push({
            student_id: student.student_id,
            course_id: subj.index + 100,
            subject_id: subj.subjectId,
            class_id: subj.index * 4 + 100,
            semester_id: gen.semesterId,
            grade: grade.toFixed(2),
            status: passed ? 'completed' : 'failed',
            subject_credits: passed ? subj.credit : 0,
          });
        }
      }
    }
    await this.writeCSV(this.sctOutCsv, this.sctFields, rows, false);
    return rows;
  }
}

// ── Main ────────────────────────────────────────────────────────────────────

if (process.argv[1] && path.basename(process.argv[1]) === path.basename(import.meta?.url || process.argv[1])) {
  (async () => {
    const studentCount = parseInt(process.env.STUDENT_COUNT || '25000', 10);
    const semesterId = process.env.SEMESTER_ID || '4';
    const classSemester = process.env.CLASS_SEMESTER || '20251';

    console.log(`Generating ${studentCount} students, semester_id=${semesterId}, class_semester=${classSemester}`);

    // 1. Rooms
    const rg = new RoomGenerator({ cwd: process.cwd() });
    const rooms = await rg.generate();
    console.log(`  Rooms: ${rooms.length}`);

    // 2. Lecturer pool
    const lp = new LecturerPool({ count: 30 });
    const lecturers = lp.generate();
    console.log(`  Lecturers: ${lecturers.length}`);

    // 3. Students + Users
    const sg = new StudentGenerator({ cwd: process.cwd() });
    const { users, students } = await sg.generate(studentCount);
    console.log(`  Students: ${students.length}`);

    // 4. Courses (spread across semesters by subject level)
    const cg = new CourseGenerator({ cwd: process.cwd() });
    const courses = await cg.generate();
    console.log(`  Courses: ${courses.length}`);

    // 5. Classes (realistic capacities, rooms, lecturers)
    const clg = new ClassGenerator({ cwd: process.cwd(), classSemester });
    const classes = await clg.generate(courses, rooms, lecturers);
    console.log(`  Classes: ${classes.length}`);

    // 6. Schedules (meeting times for each class)
    const schg = new ScheduleGenerator({ cwd: process.cwd() });
    const schedules = await schg.generate(classes, rooms);
    console.log(`  Schedules: ${schedules.length}`);

    // 7. Student course terms (completed/failed prerequisites)
    const sctg = new StudentCourseTermGenerator({ cwd: process.cwd(), semesterId });
    const sctRecords = await sctg.generate(students);
    console.log(`  Student course terms: ${sctRecords.length}`);

    // 8. Copy to k6 data dir
    const subjectIds = JSON.parse(fs.readFileSync('subject_ids.json', 'utf8'));
    const subjectKeywords = subjectIds.map(s => ({ keyword: s.subject_id }));
    const k6DataDir = path.resolve(process.cwd(), '../k6/data/courseRegistration');
    if (!fs.existsSync(k6DataDir)) fs.mkdirSync(k6DataDir, { recursive: true });
    fs.writeFileSync(path.join(k6DataDir, 'subjectKeywords.json'), JSON.stringify(subjectKeywords, null, 2));
    fs.copyFileSync('data/students.json', path.join(k6DataDir, 'students.json'));

    console.log('Done! Generated:');
    console.log(`  ${rooms.length} rooms, ${lecturers.length} lecturers, ${courses.length} courses`);
    console.log(`  ${classes.length} classes, ${schedules.length} schedules`);
    console.log(`  ${students.length} students, ${sctRecords.length} student-course-term records`);
    console.log('Data copied to k6/data/courseRegistration/');
  })();
}

export {
  Generator, CourseGenerator, ClassGenerator, UserGenerator,
  StudentGenerator, StudentCourseTermGenerator,
  RoomGenerator, LecturerPool, ScheduleGenerator,
};
