import { UserRound } from "lucide-react";
import styles from "../header.module.css";
import { Tooltip } from "@shared/ui/tooltip";
import { Button } from "@shared/ui/button";

export function UserInfo() {
  return (
    <Tooltip
      trigger={
        <Button hover={"darker"} leadingIcon={<UserRound strokeWidth={3} />}>
          <span className="capitalize">nguyễn bảo trâm</span>
        </Button>
      }
      content={
        <div className="text-xs">
          <div className="font-semibold">Nguyễn Bảo Trâm</div>
          <div className="opacity-80">MSSV: 20xxxxxx</div>
        </div>
      }
      contentClassName="w-full"
      //   variant={"light"}
    />
  );
}
