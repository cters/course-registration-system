"use client";

import { Fragment } from "react";

import { useSearchSubject } from "../../model/search-subject/use-search-subject";
import { Subject } from "./subject";
import { usePeriod } from "@entities/period";
export function SubjectResults({ keyword }: { keyword: string }) {
  const period = usePeriod();
  const { data: courses = [], isLoading } = useSearchSubject(
    keyword,
    period?.semester_id
  );

  if (isLoading) return null; // hoặc loading row

  return (
    <table className="max-md:block max-md:w-full">
      <colgroup>
        <col className="w-px" />
        <col />
        <col />
        <col />
        <col className="w-[20%] max-md:w-[17%]" />
        <col className="w-[13%]" />
      </colgroup>
      <tbody className="max-md:block max-md:w-full">
        {courses.map((course, idx) => {
          return (
            <Fragment key={idx}>
              <Subject course={course} idx={idx + 1} />

              {idx < courses.length - 1 && (
                <tr>
                  <td className="py-1!"></td>
                </tr>
              )}
            </Fragment>
          );
        })}
      </tbody>
    </table>
  );
}
