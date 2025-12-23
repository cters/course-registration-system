"use client";

import { showToast } from "@shared/lib/toast";
import React from "react";
import { RegistrationEvent, RegistrationEventType } from "./types";
import { toastFromRegisEvent } from "./mappers";

const CHANNEL = "regis-sse";
const LEADER_KEY = "regis-sse-leader"; // localStorage key

export function useRegisSSE({
  studentID,
  //   periodID,
  enabled = true,
}: {
  studentID?: string;
  //   periodID?: string;
  enabled?: boolean;
}) {
  React.useEffect(() => {
    if (!enabled || !studentID) return;

    const tabId = crypto.randomUUID();
    const bc = new BroadcastChannel(CHANNEL);

    // try become leader
    const currentLeader = localStorage.getItem(LEADER_KEY);
    const isLeader = !currentLeader;
    if (isLeader) localStorage.setItem(LEADER_KEY, tabId);

    const parseRegisEvent = (raw: string): RegistrationEvent | null => {
      try {
        const obj = JSON.parse(raw);
        if (!obj?.EventType) return null;
        return {
          CourseID: String(obj.CourseID ?? ""),
          EventType: obj.EventType as RegistrationEventType,
          Error: String(obj.Error ?? ""),
        };
      } catch {
        return null;
      }
    };

    const post = (type: string, data: any) => {
      bc.postMessage({ type, data, from: tabId });
    };

    const onBCMessage = (ev: MessageEvent) => {
      const msg = ev.data;
      if (!msg || msg.from === tabId) return;
      if (msg.type === "done") {
        const ev: RegistrationEvent | null =
          typeof msg.data === "object" && msg.data?.EventType ? msg.data : null;

        if (!ev) {
          showToast("success", {
            message: "Xong rồi",
            action: "Đã cập nhật dữ liệu",
          });
        } else {
          const t = toastFromRegisEvent(ev);
          showToast(t.kind, { message: t.message, action: t.action });
        }
      }
    };

    bc.addEventListener("message", onBCMessage);

    let es: EventSource | null = null;

    if (localStorage.getItem(LEADER_KEY) === tabId) {
      const url = `http://localhost:8081/v1/api/registration/events`;
      //  +
      // `?studentID=${encodeURIComponent(studentID)}` +
      // `&periodID=${encodeURIComponent(periodID)}`;

      es = new EventSource(url, { withCredentials: true });

      es.addEventListener("done", (e: MessageEvent) => {
        const ev = parseRegisEvent(e.data);

        // fallback nếu parse fail
        if (!ev) {
          showToast("success", {
            message: "Xong rồi",
            action: "Dữ liệu đăng ký đã được cập nhật",
          });
          post("done", { message: "Xong rồi" });
          return;
        }

        const t = toastFromRegisEvent(ev);
        showToast(t.kind, { message: t.message, action: t.action });

        // broadcast y chang payload luôn (đỡ convert)
        post("done", ev);
      });

      es.addEventListener("error", () => {
        showToast("error", {
          action: "Mất kết nối realtime, đang thử reconnect…",
          message:
            "Nếu lâu quá không có gì thay đổi, bạn có thể thử tải lại trang",
        });
        post("warn", { action: "Mất kết nối realtime, đang thử reconnect…" });
      });
    }

    const onStorage = (e: StorageEvent) => {
      // nếu leader đóng tab → key bị clear → tab khác có thể tự nhận
      if (e.key === LEADER_KEY && !localStorage.getItem(LEADER_KEY)) {
        // đơn giản: reload để tranh leader lại (đỡ code phức tạp)
        // hoặc bạn viết election thật sự
        location.reload();
      }
    };
    window.addEventListener("storage", onStorage);

    return () => {
      window.removeEventListener("storage", onStorage);
      bc.removeEventListener("message", onBCMessage);
      bc.close();

      // release leader if this tab is leader
      if (localStorage.getItem(LEADER_KEY) === tabId) {
        localStorage.removeItem(LEADER_KEY);
      }

      es?.close();
    };
  }, [studentID, enabled]);
}
