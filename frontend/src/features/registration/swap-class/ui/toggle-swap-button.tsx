import { ArrowLeftRight } from "lucide-react";
import { Tooltip } from "@shared/ui/tooltip";
import { SwapClassDialog } from "./swap-class-dialog";
import { Course } from "@entities/course";
import { ClassType } from "@entities/course-class";

export function ToggleSwapClassButton({
  classInfo,
  subject,
}: {
  classInfo: ClassType;
  subject: Course;
}) {
  return (
    <SwapClassDialog
      classInfo={classInfo}
      subject={subject}
      trigger={
        <button>
          <Tooltip
            trigger={
              <ArrowLeftRight
                className="text-[#0055FF] cursor-pointer"
                size={20}
              />
            }
            content="Chuyển lớp"
          />
        </button>
      }
    />
  );
}
