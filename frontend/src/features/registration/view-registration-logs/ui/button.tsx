"use client";

import { History } from "lucide-react";
import React from "react";
import { usePathname } from "next/navigation";
import { Tooltip } from "@shared/ui/tooltip";
import { Button } from "@shared/ui/button";

export function HistoryButton() {
  const pathname = usePathname();
  const isIndexPage = /^\/dkmh\/[^/]+(?:\/.*)?$/.test(pathname ?? "");
  // console.log("Button - Current pathname:", pathname, isIndexPage);
  if (!isIndexPage) return null;
  return (
    <Tooltip
      trigger={
        <Button leadingIcon={<History strokeWidth={3} />} hover={"darker"}>
          Xem Lịch sử đăng ký
        </Button>
      }
      content="Xem lại các thao tác đăng ký, hủy hoặc thay đổi môn học của bạn"
    />
  );
}
