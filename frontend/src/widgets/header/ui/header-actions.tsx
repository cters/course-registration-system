// src/widgets/header/ui/header-actions.tsx

"use client";

import { useEffect, useState } from "react";

import { LogsDialog } from "@features/registration/view-registration-logs";
import { UserInfoDropdown } from "./user-menu";

export function HeaderActions() {
  const [mounted, setMounted] = useState(false);

  useEffect(() => {
    setMounted(true);
  }, []);

  /**
   * Server render cái này.
   * Client render lần đầu cũng cái này.
   * Sau mounted mới render Dialog + Dropdown.
   */
  if (!mounted) {
    return (
      <div className="flex items-center gap-3">
        <div className="h-10 w-28 rounded-md" />
        <div className="h-10 w-36 rounded-md" />
      </div>
    );
  }

  return (
    <>
      <LogsDialog />
      <UserInfoDropdown />
    </>
  );
}
