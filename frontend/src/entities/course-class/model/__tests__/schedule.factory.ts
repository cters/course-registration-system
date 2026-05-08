import { Factory } from "fishery";
import { faker } from "@faker-js/faker";
import { Schedule } from "@entities/course-class/model/types";

export const scheduleFactory = Factory.define<Schedule>(() => {
  const len = faker.number.int({ min: 1, max: 3 });
  const start = faker.number.int({ min: 1, max: 12 - len + 1 });

  return {
    day_of_week: faker.number.int({ min: 2, max: 7 }),
    period: Array.from({ length: len }, (_, i) => start + i),
    room: faker.location.buildingNumber(),
    campus: faker.helpers.arrayElement(["CS1", "CS2"]),
    bt_tn: faker.datatype.boolean(),
    weeks: faker.helpers
      .arrayElements(
        Array.from({ length: 15 }, (_, i) => i + 1),
        { min: 5, max: 10 },
      )
      .sort(),
  };
});
