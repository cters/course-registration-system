"use client";

import React from "react";
import {
  RegisSSEListener,
  ViewRegistrationClassess,
} from "@features/registration/view-registration-classes";
import { ToggleSwapClassButton } from "@features/registration/swap-class";
import { WithdrawClassButton } from "@features/registration/withdraw-class";

type ActionsCtx = {
  course: any;
  classInfo: any;
  index: number;
};

export function RegistrationClassesSection({
  studentID,
  periodID,
  locked = false,
}: {
  studentID?: string;
  periodID: string;
  locked?: boolean;
}) {
  return (
    <>
      <ViewRegistrationClassess
        studentID={studentID}
        periodID={periodID}
        locked={locked}
        actions={(ctx: ActionsCtx) => (
          <div className="flex flex-row gap-5 justify-end mr-2 items-center h-full">
            <ToggleSwapClassButton
              classInfo={ctx.classInfo}
              subject={ctx.course}
            />
            <WithdrawClassButton classID={ctx.classInfo.class_id} />
          </div>
        )}
      />
      <RegisSSEListener />
    </>
  );
}
