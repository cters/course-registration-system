import { Factory } from "fishery";
import { faker } from "@faker-js/faker";
import { Course } from "@entities/course";

export const courseFactory = Factory.define<Course>(() => {
  const prefix = faker.string.alpha({ length: 2, casing: "upper" });
  const code = `${prefix}${faker.number.int({ min: 0, max: 9999 }).toString().padStart(4, "0")}`;
  return {
    id: faker.number.int({ min: 1, max: 1000 }).toString(),
    code: code,
    name: faker.commerce.productName(),
    credits: faker.number.int({ min: 1, max: 4 }),
  };
});
