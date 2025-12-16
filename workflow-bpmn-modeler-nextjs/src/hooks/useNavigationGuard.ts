/**
 * useNavigationGuard Hook
 * Intercepts route changes and shows confirmation modal if there are unsaved changes
 */

"use client";

import { useRouter } from "next/navigation";
import { useEffect, useRef } from "react";
import { Modal } from "antd";
import { EditorManager } from "@/lib/editorManager";

export const useNavigationGuard = (editor: EditorManager | null) => {
  const router = useRouter();
  const blockNavigation = useRef<((url: string) => void) | null>(null);

  useEffect(() => {
    if (!editor) return;

    // Store the original push method
    const originalPush = router.push;

    // Create a wrapper that checks for unsaved changes
    const guardedPush = (url: string) => {
      if (editor.hasChanges()) {
        showConfirmationModal(url, () => {
          originalPush(url);
        });
      } else {
        originalPush(url);
      }
    };

    // Override router.push
    (router as any).push = guardedPush;

    // Cleanup
    return () => {
      (router as any).push = originalPush;
    };
  }, [editor, router]);

  // Handle browser back button
  useEffect(() => {
    const handlePopState = (event: PopStateEvent) => {
      if (editor && editor.hasChanges()) {
        event.preventDefault();
        showConfirmationModal("", () => {
          window.history.back();
        });
      }
    };

    window.addEventListener("popstate", handlePopState);
    return () => window.removeEventListener("popstate", handlePopState);
  }, [editor]);
};

/**
 * Show confirmation modal for unsaved changes
 */
function showConfirmationModal(
  url: string,
  onConfirm: () => void
): void {
  Modal.confirm({
    title: "Unsaved Changes",
    content:
      "You have unsaved changes. Would you like to save them before leaving?",
    okText: "Save",
    cancelText: "Discard",
    okType: "primary",
    onOk() {
      // Save changes
      const editor = window.__editorManager;
      if (editor) {
        editor.save().then(() => {
          onConfirm();
        });
      } else {
        onConfirm();
      }
    },
    onCancel() {
      // Discard changes and navigate
      const editor = window.__editorManager;
      if (editor) {
        editor.discardChanges();
      }
      onConfirm();
    },
  });
}

// Extend window object to store editor reference
declare global {
  interface Window {
    __editorManager?: any;
  }
}
