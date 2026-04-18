import { Factory } from "fishery";
import { faker } from "@faker-js/faker";
import { SubjectItem } from "../model/types";
import { courseFactory } from "@entities/course/model/__tests__/course.factory";
import { classFactory } from "@entities/course-class/model/__tests__/class.factory";

export const subjectItemFactory = Factory.define<SubjectItem>(() => {
  return {
    course: courseFactory.build(),
    class_info: classFactory.build(),
    IsActive: faker.datatype.boolean(),
    registration_status: faker.helpers.arrayElement(["ENROLLED"]),
  };
});
