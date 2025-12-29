export type SearchSubjectResponse = {
  subject_credit: number;
  subject_id: number;
  subject_name: string;
  subject_title: string;
  course_id: number;
};

export type SearchResponse = {
  courses: SearchSubjectResponse[];
};
