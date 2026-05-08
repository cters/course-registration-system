"use client";

import React from "react";
import {
  useRegisteredClassesQuery,
  useRegistrationStore,
} from "@entities/registration";
import { RegistrationList, type ActionsCtx } from "./list/list";
import { Timetable } from "./timetable/timetable";

/**
 * Connected wrapper that fetches registration data and feeds it
 * to the pure RegistrationList & Timetable widgets.
 *
 * Place inside a <HydrationBoundary> so the TanStack Query cache
 * is pre-populated from the server.
 */
export function ConnectedRegistrationView({
  studentID,
  periodID,
  locked,
  actions,
  showTimetable = false,
}: {
  studentID: string | undefined;
  periodID: string;
  locked?: boolean;
  actions?: React.ReactNode | ((ctx: ActionsCtx) => React.ReactNode);
  showTimetable?: boolean;
}) {
  const { data } = useRegisteredClassesQuery({
    studentID,
    periodID,
  });

  const { setClasses, viewMode } = useRegistrationStore();

  const mapped = React.useMemo(
    () =>
      (data ?? [])
        // .filter((item: any) => {
        //   const s = String(
        //     item.registration_status ??
        //       item.status ??
        //       item.registrationStatus ??
        //       "",
        //   ).toLowerCase();
        //   return !["canceled", "cancelled", "cancled"].includes(s);
        // })
        .map((item: any) => ({
          course_id: Number(item.course.id),
          class_id: Number(item.class_info.class_id),
        })),
    [data],
  );

  React.useEffect(() => {
    if (!data) return;
    setClasses(mapped);
  }, [data, mapped, setClasses]);

  return (
    <>
      {viewMode === "list" && (
        <RegistrationList data={data} locked={locked} actions={actions} />
      )}
      {showTimetable && viewMode === "timetable" && <Timetable data={data} />}
    </>
  );
}
