import { Factory } from "fishery";
import { faker } from "@faker-js/faker";
import { Class } from "@entities/course-class/model/types";
import { scheduleFactory } from "./schedule.factory";

export const classFactory = Factory.define<Class>(() => {
  const schedulesCount = faker.number.int({ min: 1, max: 3 });

  return {
    class_id: faker.number.int({ min: 1, max: 1000 }).toString(),

    group_class:
      faker.helpers.arrayElement(["A", "C", "L"]) +
      faker.number.int({ min: 1, max: 20 }).toString().padStart(2, "0"),
    language: faker.helpers.arrayElement(["VI", "EN"]),
    practice_capacity: faker.number.int({ min: 15, max: 120 }),
    enrolled: faker.helpers.arrayElement(["OPEN", "CLOSED", "FULL"]),

    theory_lecturer: faker.person.fullName(),
    practice_lecturer: faker.person.fullName(),

    theory_capacity: faker.number.int({ min: 30, max: 120 }),

    schedules: Array.from({ length: schedulesCount }, () =>
      scheduleFactory.build(),
    ),
  };
});
