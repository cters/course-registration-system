import { X } from "lucide-react";
import { HistoryButton } from "./button";

import {
  Dialog,
  DialogTrigger,
  DialogContent,
  DialogClose,
  DialogBody,
  DialogTitle,
  //   DialogDescription,
} from "@shared/ui/dialog/dialog";
import { LogsTable } from "./logs-table";

export function LogsDialog() {
  console.log("Rendering LogsDialog");
  return (
    <Dialog>
      <DialogTrigger asChild>
        <HistoryButton />
      </DialogTrigger>
      <DialogContent
        showClose={false}
        className={`
          p-0 overflow-hidden flex flex-col
          w-[min(1300px,calc(100vw-32px))]
          h-[min(780px,calc(100vh-32px))]
          rounded-md border border-[#0B2A77]
        `}
      >
        <div className="shrink-0 bg-[#0B2A77] px-5 py-3 text-white">
          <div className="flex items-center justify-between gap-4">
            <DialogTitle className="text-xl font-semibold leading-none text-white">
              Lịch sử đăng ký
            </DialogTitle>
            {/* <DialogDescription className="mt-1 text-sm text-white/90">
                {subject?.code ?? ""} - {subject?.name ?? ""}
              </DialogDescription> */}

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

        <DialogBody className="flex-1 overflow-auto px-0 py-0">
          <LogsTable />
        </DialogBody>
      </DialogContent>
    </Dialog>
  );
}
