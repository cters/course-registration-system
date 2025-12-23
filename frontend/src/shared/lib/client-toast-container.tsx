"use client";

import "react-toastify/dist/ReactToastify.css";
import { ToastContainer } from "react-toastify";
import { cn } from "@shared/utils/cn";
import * as Portal from "@radix-ui/react-portal";
import { createPortal } from "react-dom";
import { useEffect, useState } from "react";

const contextClass: Record<string, string> = {
  success: "bg-emerald-600",
  error: "bg-red-600",
  info: "bg-slate-600",
  warning: "bg-amber-500",
  default: "bg-indigo-600",
};

const ClientSideToastContainer = () => {
  const [mounted, setMounted] = useState(false);
  useEffect(() => setMounted(true), []);
  if (!mounted) return null;

  return createPortal(
    <div
      className="pointer-events-auto z-9999 "
      onPointerDownCapture={(e) => e.stopPropagation()}
      onMouseDownCapture={(e) => e.stopPropagation()}
      // fixed cannot click toasts when open modal, refer to: https://github.com/shadcn-ui/ui/issues/3461
    >
      <ToastContainer
        position="top-right"
        autoClose={2500}
        newestOnTop
        limit={3}
        closeOnClick
        pauseOnFocusLoss
        pauseOnHover
        theme="colored"
        style={{ zIndex: 9999 }}
      />
    </div>,
    document.body
  );
};

export default ClientSideToastContainer;
