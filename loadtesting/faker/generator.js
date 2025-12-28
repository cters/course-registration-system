import fs, { createWriteStream } from 'fs';
import path from 'path';
import { fakerVI as faker } from '@faker-js/faker';

// Small utility generator class and two concrete generators: CourseGenerator and ClassGenerator
// This mirrors the behavior of the original courses.js but organized as classes and reusable.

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
    if (!fs.existsSync(dir)) {
      fs.mkdirSync(dir, { recursive: true });
    }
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
    if (!fs.existsSync(dir)) {
      fs.mkdirSync(dir, { recursive: true });
    }
    return new Promise((resolve, reject) => {
      const stream = createWriteStream(p, { flags: append ? 'a' : 'w', encoding: 'utf8' });
      const escape = this.escapeCSVCell;
      
      stream.on('error', reject);
      stream.on('finish', resolve);
      
      if (!append) {
        const header = headerFields.map(escape).join(',') + '\n';
        stream.write(header);
      }
      
      for (const row of rows) {
        const csvRow = headerFields.map(f => escape(row[f])).join(',') + '\n';
        stream.write(csvRow);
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
}

class CourseGenerator extends Generator {
  constructor(options = {}) {
    super(options.cwd);
    this.subjectIdsPath = options.subjectIdsPath || 'subject_ids.json';
    this.courseOutJson = options.courseOutJson || 'data/courses.json';
    this.courseOutCsv = options.courseOutCsv || 'data/courses.csv';
    this.courseFields = [
      'course_id',
      'subject_id',
      'semester_id',
    ];
    this.courseJsonFields = [
      'course_id',
      'subject_id',
      'semester_id',
    ];
  }

  randomCourse(index, subject_id) {
    return {
      course_id: index+100,
      subject_id,
      semester_id: '1',
    };
  }

  async generate() {
    const subject_ids = this.readJSON(this.subjectIdsPath).map(s => s.subject_id);
    const courses = subject_ids.map((subject_id, index) => this.randomCourse(index, subject_id));
    
    // Use JSON-specific fields for JSON output
    // const coursesForJson = courses.map(course => 
    //   Object.fromEntries(this.courseJsonFields.map(field => [field, course[field]]))
    // );
    
    // await this.writeJSON(this.courseOutJson, coursesForJson);
    await this.writeCSV(this.courseOutCsv, this.courseFields, courses, false);
    return courses;
  }
}

class ClassGenerator extends Generator {
  constructor(options = {}) {
    super(options.cwd);
    this.classOutJson = options.classOutJson || 'data/classes.json';
    this.classOutCsv = options.classOutCsv || 'data/classes.csv';
    this.classFields = [
      'class_id',
      'semester_id',
      'course_id',
      'subject_id',
      'class_semester',
      'group_class',
      'theory_capacity',
      'practice_capacity',
      'room_id',
    ];
    this.classJsonFields = [
      'class_id',
      'course_id',
      'class_semester',
      'group_class',
    ];
    this.classGroups = options.classGroups || ['N', 'D', 'ND', 'DN'];
  }

  randomClass(index,groupindex, course_id, subject_id, group_class) {
    return {
      class_id: index*4+groupindex+100,
      semester_id: '1',
      course_id,
      subject_id,
      class_semester: '20251',
      group_class,
      theory_capacity: 5000,
      practice_capacity: 5000,
      room_id: null,
    };
  }

  async generate(courses) {
    const classes = courses.flatMap((course, index) => 
      this.classGroups.map((group,groupindex) => 
        this.randomClass(index, groupindex, course.course_id, course.subject_id, group)));
    
    // Use JSON-specific fields for JSON output
    // const classesForJson = classes.map(cls => 
    //   Object.fromEntries(this.classJsonFields.map(field => [field, cls[field]]))
    // );
    
    // await this.writeJSON(this.classOutJson, classesForJson);
    await this.writeCSV(this.classOutCsv, this.classFields, classes, false);
    return classes;
  }
}

// class ScheduleGenerator extends Generator {
//   constructor(options = {}) {
//     super(options.cwd);
//     this.scheduleOutJson = options.scheduleOutJson || 'data/schedules.json';
//     this.scheduleOutCsv = options.scheduleOutCsv || 'data/schedules.csv';
//     this.scheduleFields = [
//       'schedule_id',
//       'class_id',
//       'subject_id',
//       'class_group',
//       'day_of_week',
//       'period_start',
//       'period_end',
//       'room_id',
//       'campus',
//     ]
//   }
// }

class UserGenerator extends Generator {
  constructor(options = {}) {
    super(options.cwd);
    this.userOutJson = options.userOutJson || 'data/users.json';
    this.userOutCSV = options.userOutCsv || 'data/users.csv';
    this.userFields = [
      "user_id",
      "user_account",
      "user_password",
      "user_email",
      "user_name",
      "user_phone",
      "user_salt",
      "user_gender",
      "user_identity_card",
    ];
    this.userJsonFields = [
      "user_id",
      "user_email",
      "user_password",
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
    const user_phone = `0${faker.string.numeric(8)}${index%10}`;

    const user_password = '35be8821d78848c2009b7fd75cdb74538a450902f5824f75ca49492c0e02f098';
    const user_salt = '34c7c9a65171805513a47c0eb72ac19c';
    const user_gender = sex === 'female' ? 1 : 0;
    const user_identity_card = faker.string.numeric(12);

    return {
      user_id,
      user_account,
      user_password,
      user_email,
      user_name,
      user_phone,
      user_salt,
      user_gender,
      user_identity_card,
    };
  }

  async generate(count = 1000) {
    const users = Array.from({ length: count }, (_, index) => this.randomUser(index));
    
    // Use JSON-specific fields for JSON output
    // const usersForJson = users.map(user => ({
    //   ...Object.fromEntries(this.userJsonFields.map(field => [field, user[field]])),
    //   user_password: 'student1'
    // }));
    
    // await this.writeJSON(this.userOutJson, usersForJson);
    await this.writeCSV(this.userOutCSV, this.userFields, users, false);
    return users;
  }
}

class StudentGenerator extends UserGenerator {
  constructor(options = {}) {
    super(options);
    this.studentOutJson = options.studentOutJson || 'data/students.json';
    this.studentOutCsv = options.studentOutCsv || 'data/students.csv';
    this.studentFields = [
      'student_id',
      'student_credit',
      'student_enrollment_year',
      'student_admission_date',
      'student_gpa',
      'student_department_id',
      'user_id',
    ];
    this.studentJsonFields = [
      'student_id',
      "user_email",
      "user_password",
    ];
    this.departments = options.departments || [5];
    this.enrollmentYears = options.enrollmentYears || [2020, 2021, 2022, 2023, 2024];
  }

  randomStudent(index, user_id) {
    const enrollmentYear = faker.helpers.arrayElement(this.enrollmentYears);
    const admissionDate = faker.date.between({
      from: new Date(`${enrollmentYear}-01-01`),
      to: new Date(`${enrollmentYear}-12-31`)
    }).toISOString().split('T')[0];
    const currentYear = new Date().getFullYear();
    const yearsInSchool = Math.max(1, currentYear - enrollmentYear);
    
    return {
      student_id: ((enrollmentYear%100) * 100000) + index,
      student_credit: faker.number.int({ min: 0, max: yearsInSchool * 20 }),
      student_enrollment_year: enrollmentYear,
      student_admission_date: admissionDate,
      student_gpa: parseFloat(faker.number.float({ min: 1.0, max: 4.0, fractionDigits: 2 })),
      student_department_id: faker.helpers.arrayElement(this.departments),
      user_id,
    };
  }

  async generate(count = 10000) {
    // First generate users
    const users = await super.generate(count);
    
    // Then generate corresponding students
    const students = users.map((user, index) => 
      this.randomStudent(index, user.user_id)
    );
    
    // Use JSON-specific fields for JSON output
    const studentsForJson = students.map((student, index) => ({
      student_id: student.student_id.toString(),
      user_email: users[index].user_email,
      user_password: 'student1',
    }));

    await this.writeJSON(this.studentOutJson, studentsForJson);
    await this.writeCSV(this.studentOutCsv, this.studentFields, students, false);
    return { users, students };
  }
}


if (process.argv[1] && path.basename(process.argv[1]) === path.basename(import.meta?.url || process.argv[1])) {
  (async () => {
    const sg = new StudentGenerator({ cwd: process.cwd() });
    await sg.generate(25000);
    const cg = new CourseGenerator({ cwd: process.cwd() });
    const courses = await cg.generate();
    const clg = new ClassGenerator({ cwd: process.cwd() });
    await clg.generate(courses);
    fs.copyFileSync("data/students.json", "../k6/data/courseRegistration/students.json")
  })();
}

export { Generator, CourseGenerator, ClassGenerator, UserGenerator, StudentGenerator };
