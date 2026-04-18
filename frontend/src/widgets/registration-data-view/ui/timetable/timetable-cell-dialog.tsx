"use client";

import { Clock, MapPin, MoveRight, NotepadText, X } from "lucide-react";
import { useTranslations } from "next-intl";

import { type Course } from "@entities/course";
import {
  type ClassType,
  type ScheduleType,
  DAY_KEYS,
} from "@entities/course-class";

import { Chip } from "@shared/ui/chip";
import {
  Dialog,
  DialogTrigger,
  DialogContent,
  DialogClose,
  DialogBody,
  DialogTitle,
} from "@shared/ui/dialog";
import { CSSProperties } from "react";

type Props = {
  course: Course;
  class_info: ClassType;
  schedule: ScheduleType;
  triggerClassname?: string;
  triggerStyle?: CSSProperties;
};

export function TimetableCellDialog({
  course,
  class_info,
  schedule,
  triggerClassname,
  triggerStyle,
}: Props) {
  const t = useTranslations("schedule");
  return (
    <div
      className={`${triggerClassname ?? ""} border p-1 border-[#8DB5EF] bg-[#E7F0FB] h-full rounded overflow-hidden cursor-pointer`}
      style={triggerStyle}
    >
      <Dialog>
        <DialogTrigger
          className="cursor-pointer w-full h-full justify-start min-w-0 flex-1 flex flex-col gap-0.5
          text-[13px] lg:text-base md:text-sm"
        >
          <div
            className="flex flex-col gap-0.5 w-full h-full
          text-base lg:text-base md:text-sm min-w-0 min-h-0"
          >
            <div className="font-bold text-wrap text-sm lg:text-[15px] text-left truncate shrink-0">
              {course.name}
            </div>
            <div className="hidden md:block text-xs md:text-sm text-left">
              {schedule.room} •<br className="" /> {schedule.campus}
            </div>
            {schedule.bt_tn && (
              <Chip size={"xs"} style={{ ["--chip-radius" as any]: "10px" }}>
                BT/TN
              </Chip>
            )}
          </div>
        </DialogTrigger>

        <DialogContent
          showClose={false}
          className={` h-fit
            p-0 overflow-hidden flex flex-col
            w-[400px]
            rounded-md border border-[#0B2A77]
            `}
        >
          {/* Top bar */}
          <div className="shrink-0 bg-[#0B2A77] px-5 py-3 text-white">
            <div className="flex items-center justify-between gap-4">
              <div>
                <DialogTitle className="text-xl font-semibold leading-none text-white">
                  {course.name}
                </DialogTitle>
              </div>

              <DialogClose asChild>
                <button
                  type="button"
                  aria-label="Đóng"
                  className="inline-flex h-8 w-8 items-center justify-center rounded-md hover:bg-white/10"
                >
                  <X size={18} />
                </button>
              </DialogClose>
            </div>
          </div>

          {/* Body */}
          <DialogBody className="flex-1 overflow-auto p-4">
            <div className="grid grid-cols-[auto_1fr] grid-rows-[auto_auto_auto] gap-x-5 gap-y-4 text-[15px]">
              <Clock />
              <div className="flex flex-row justify-between items-center">
                <div>
                  <span className="font-bold text-base">
                    {t(`${DAY_KEYS[schedule.day_of_week - 2]}`)}
                  </span>
                  <br />
                  {schedule.period.map((p) => (
                    <span key={p}>p{p}</span>
                  ))}
                  <br />
                  {schedule.weeks.map((p) => (
                    <span key={p}>p{p}</span>
                  ))}
                </div>

                <MoveRight />

                <div className="text-right">
                  <span className="font-bold text-base">
                    {t(`${DAY_KEYS[schedule.day_of_week - 2]}`)}
                  </span>
                  <br />
                  Time
                </div>
              </div>

              <MapPin />
              <span>
                {schedule.room} • {schedule.campus}
              </span>

              <NotepadText />
              <div className="flex flex-col gap-1">
                <span>Mã môn học: {course.code}</span>
                <span>
                  Nhóm tổ:{" "}
                  {schedule.bt_tn ? class_info.group_class : "Không có nhóm tổ"}
                </span>
                <span>Tín chỉ: {course.credits ?? 0}</span>
              </div>
            </div>
          </DialogBody>
        </DialogContent>
      </Dialog>
    </div>
  );
}
