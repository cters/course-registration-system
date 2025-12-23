"use client";

import React from "react";
import {
  Dialog,
  DialogTrigger,
  DialogContent,
  DialogClose,
  DialogBody,
  DialogTitle,
  DialogDescription,
} from "@shared/ui/dialog/dialog";
import { Check, X } from "lucide-react";
import { SwapClassTable } from "./table";
import { Button } from "@shared/ui/button";
import { Course } from "@entities/course";
import { ClassType } from "@entities/course-class";
import { SwapClassInput, useSwapClass } from "../model/use-swap-class";
import ClientSideToastContainer from "@shared/lib/client-toast-container";

type Props = {
  trigger: React.ReactNode;
  subject: Course;
  classInfo: ClassType;
};

export function SwapClassDialog({ trigger, classInfo, subject }: Props) {
  const swapMutation = useSwapClass(classInfo.class_id);
  const renderAction = (row: SwapClassInput) => {
    console.log(row);
    if (row.new_class_id === classInfo.class_id) {
      return <Check className="text-green-600 " size={28} />;
    }
    return (
      <Button
        variant={"primary"}
        onClick={async () => swapMutation.mutate(row)}
      >
        Chọn
      </Button>
    );
  };
  return (
    <Dialog>
      <DialogTrigger asChild>{trigger}</DialogTrigger>

      {/* <ClientSideToastContainer /> */}
      <DialogContent
        showClose={false}
        className={`
          p-0 overflow-hidden flex flex-col
          w-[min(1300px,calc(100vw-32px))]
          h-[min(780px,calc(100vh-32px))]
          rounded-md border border-[#0B2A77]
        `}
      >
        {/* Top bar */}
        <div className="shrink-0 bg-[#0B2A77] px-5 py-3 text-white">
          <div className="flex items-start justify-between gap-4">
            <div>
              <DialogTitle className="text-xl font-semibold leading-none text-white">
                Đổi nhóm lớp
              </DialogTitle>
              <DialogDescription className="mt-1 text-sm text-white/90">
                {subject?.code ?? ""} - {subject?.name ?? ""}
              </DialogDescription>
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
        <DialogBody className="flex-1 overflow-auto px-0 py-0">
          <SwapClassTable
            action={renderAction}
            classInfo={classInfo}
            subject={subject}
          />
        </DialogBody>
      </DialogContent>
    </Dialog>
  );
}
