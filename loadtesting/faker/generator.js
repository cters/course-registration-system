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
    this.semesterId = options.semesterId || process.env.SEMESTER_ID || '1';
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
      semester_id: this.semesterId,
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
    this.semesterId = options.semesterId || process.env.SEMESTER_ID || '1';
    this.classSemester = options.classSemester || process.env.CLASS_SEMESTER || '20251';
  }

  randomClass(index,groupindex, course_id, subject_id, group_class) {
    return {
      class_id: index*4+groupindex+100,
      semester_id: this.semesterId,
      course_id,
      subject_id,
      class_semester: this.classSemester,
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


class StudentCourseTermGenerator extends Generator {
  constructor(options = {}) {
    super(options.cwd);
    this.sctOutCsv = options.sctOutCsv || 'data/student_course_terms.csv';
    this.sctFields = [
      'student_id',
      'course_id',
      'subject_id',
      'class_id',
      'semester_id',
      'grade',
      'status',
      'subject_credits',
    ];
    this.semesterId = options.semesterId || process.env.SEMESTER_ID || '1';

    // Subjects with bitmask_index — these are referenced as prerequisites.
    // Every student is marked as having passed these so that prerequisite hard-rule
    // checks succeed during registration.
    // index = position in subject_ids.json → course_id = index+100, class_id = index*4+100
    this.prerequisiteSubjects = [
      { subjectId: 'MT1003', credit: 4, index: 4 },
      { subjectId: 'MT1007', credit: 4, index: 6 },
      { subjectId: 'CO1007', credit: 4, index: 13 },
      { subjectId: 'SP1031', credit: 1, index: 28 },
      { subjectId: 'SP1033', credit: 1, index: 29 },
      { subjectId: 'SP1035', credit: 1, index: 30 },
      { subjectId: 'SP1039', credit: 1, index: 31 },
      { subjectId: 'CO1005', credit: 3, index: 11 },
      { subjectId: 'LA1003', credit: 2, index: 0 },
      { subjectId: 'LA1005', credit: 2, index: 1 },
      { subjectId: 'LA1007', credit: 2, index: 2 },
      { subjectId: 'CO1023', credit: 3, index: 12 },
      { subjectId: 'CO1027', credit: 4, index: 14 },
      { subjectId: 'CO2003', credit: 4, index: 15 },
      { subjectId: 'CO3335', credit: 3, index: 25 },
      { subjectId: 'CO4029', credit: 3, index: 26 },
    ];
  }

  async generate(students) {
    const rows = [];
    for (const student of students) {
      for (const subj of this.prerequisiteSubjects) {
        rows.push({
          student_id: student.student_id,
          course_id: subj.index + 100,
          subject_id: subj.subjectId,
          class_id: subj.index * 4 + 100,       // first class group of the course
          semester_id: this.semesterId,
          grade: (4.0 + Math.random() * 6.0).toFixed(2),  // 4.0–10.0
          status: 'completed',
          subject_credits: subj.credit,
        });
      }
    }
    await this.writeCSV(this.sctOutCsv, this.sctFields, rows, false);
    return rows;
  }
}


if (process.argv[1] && path.basename(process.argv[1]) === path.basename(import.meta?.url || process.argv[1])) {
  (async () => {
    const studentCount = parseInt(process.env.STUDENT_COUNT || '25000', 10);
    const semesterId = process.env.SEMESTER_ID || '1';
    const classSemester = process.env.CLASS_SEMESTER || '20251';

    console.log(`Generating ${studentCount} students, semester_id=${semesterId}, class_semester=${classSemester}`);

    const sg = new StudentGenerator({ cwd: process.cwd() });
    const { users, students } = await sg.generate(studentCount);
    const cg = new CourseGenerator({ cwd: process.cwd(), semesterId });
    const courses = await cg.generate();
    const clg = new ClassGenerator({ cwd: process.cwd(), semesterId, classSemester });
    await clg.generate(courses);

    // Generate passed-subject records for all prerequisite-referenced subjects
    const sctg = new StudentCourseTermGenerator({ cwd: process.cwd(), semesterId });
    await sctg.generate(students);

    // Generate subjectKeywords.json for k6
    const subjectIds = JSON.parse(fs.readFileSync('subject_ids.json', 'utf8'));
    const subjectKeywords = subjectIds.map(s => ({ keyword: s.subject_id }));
    const k6DataDir = path.resolve(process.cwd(), '../k6/data/courseRegistration');
    if (!fs.existsSync(k6DataDir)) fs.mkdirSync(k6DataDir, { recursive: true });
    fs.writeFileSync(path.join(k6DataDir, 'subjectKeywords.json'), JSON.stringify(subjectKeywords, null, 2));

    fs.copyFileSync('data/students.json', '../k6/data/courseRegistration/students.json');
    console.log(`Done! Generated ${students.length} students × 15 prerequisite subjects = ${students.length * 15} passed-course records`);
    console.log('Data generated and copied to k6/data/courseRegistration/');
  })();
}

export { Generator, CourseGenerator, ClassGenerator, UserGenerator, StudentGenerator, StudentCourseTermGenerator };
