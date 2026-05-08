"use client";

import React from "react";
import { showToast } from "@shared/lib/toast";
import { RegistrationEvent, RegistrationEventType } from "./types";
import { toastFromRegisEvent } from "./mappers";
import { useQueryClient } from "@tanstack/react-query";
import { regisClassesQueryKey } from "../api/queries";

export function useRegistrationSync({
  studentID,
  periodID,
  enabled = true,
}: {
  studentID?: string;
  periodID?: string;
  enabled?: boolean;
}) {
  const queryClient = useQueryClient();
  React.useEffect(() => {
    if (!enabled || !studentID || !periodID) return;

    const parseRegisEvent = (raw: any): RegistrationEvent | null => {
      try {
        const obj = JSON.parse(raw);
        console.log("Parsed regis event", obj, raw);
        if (!obj?.status) return null;
        return {
          CourseID: String(obj.CourseID ?? ""),
          EventType: obj.status as RegistrationEventType,
          Error: String(obj.Error ?? ""),
        };
      } catch {
        return null;
      }
    };

    const handleData = async (raw: any) => {
      const ev = parseRegisEvent(raw);
      console.log("Regis SSE event", ev);

      if (!ev) {
        showToast("success", {
          message: "Xong rồi",
          action: "Dữ liệu đăng ký đã được cập nhật",
        });
        return;
      }

      const t = toastFromRegisEvent(ev);
      console.log("Regis SSE toast", t);
      showToast(t.kind, { message: t.message, action: t.action });
      if (t.kind === "success") {
        await queryClient.invalidateQueries({
          // queryKey: regisClassesQueryKey({
          //   studentID,
          //   periodID,
          // }),
          predicate: (query) =>
            query.queryKey[0] === "registration" &&
            query.queryKey.includes(studentID),
        });

        console.log(
          "Refetching regis classes after SSE event",
          "registration",
          "classes",
          studentID,
          periodID,
        );

        await queryClient.refetchQueries({
          queryKey: regisClassesQueryKey({
            studentID,
            periodID,
          }),
          type: "active",
        });

        if (ev.EventType === RegistrationEventType.SWAP_CLASS) {
          await queryClient.invalidateQueries({});
        }
      }
    };

    const url = `http://localhost:8081/v1/api/registration/events`;
    const es = new EventSource(url, { withCredentials: true });

    es.onopen = () => {
      console.log("Regis SSE connected", { url, studentID });
    };

    // ✅ backend gửi message mặc định -> xử lý luôn
    // es.onmessage = (e) => {
    //   console.log("SSE message", e.data);
    //   handleData(e.data);
    // };

    const onRegistration = (e: MessageEvent) => handleData((e as any).data);
    es.addEventListener("registration", onRegistration as any);

    es.onerror = () => {
      showToast("error", {
        action: "Mất kết nối realtime, đang thử reconnect…",
        message:
          "Nếu lâu quá không có gì thay đổi, bạn có thể thử tải lại trang",
      });
    };

    return () => {
      es.removeEventListener("registration", onRegistration as any);
      es.close();
      console.log("Regis SSE disconnected");
    };
  }, [studentID, periodID, enabled, queryClient]);
}
