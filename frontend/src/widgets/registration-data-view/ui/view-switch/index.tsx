"use client";

// import React, {
//   useState,
//   useRef,
//   useLayoutEffect,
//   useEffect,
//   useCallback,
// } from "react";
// import { SegmentedToggle } from "@shared/ui/toggle/segmented";
// import styles from "./view-switch.module.css";
// import { cn } from "@shared/lib/cn"; // Giả sử bạn có hàm merge class

// export function ViewSwitch() {
//   const [value, setValue] = useState<"list" | "timetable">("list");
//   const rootRef = useRef<HTMLFieldSetElement | null>(null);
//   const [thumb, setThumb] = useState({ left: 0, width: 0 });

//   const updateThumb = useCallback(() => {
//     const root = rootRef.current;
//     if (!root) return;

//     // Tìm label đang được active dựa trên radio input bị checked
//     const activeInput = root.querySelector(`input[value="${value}"]`);
//     const activeLabel = activeInput?.nextElementSibling as HTMLElement;

//     if (activeLabel) {
//       setThumb({
//         left: activeLabel.offsetLeft,
//         width: activeLabel.offsetWidth,
//       });
//     }
//   }, [value]);

//   useLayoutEffect(() => {
//     updateThumb();
//   }, [updateThumb]);

//   useEffect(() => {
//     window.addEventListener("resize", updateThumb);
//     return () => window.removeEventListener("resize", updateThumb);
//   }, [updateThumb]);

//   return (
//     <fieldset
//       ref={rootRef}
//       className={styles.wrapper}
//       style={
//         {
//           "--thumb-left": `${thumb.left}px`,
//           "--thumb-width": `${thumb.width}px`,
//         } as React.CSSProperties
//       }
//     >
//       <div className={styles.thumb} aria-hidden="true" />

//       <SegmentedToggle
//         id="view-list"
//         name="view-mode"
//         value="list"
//         checked={value === "list"}
//         onChange={() => setValue("list")}
//         // Truyền className để ghi đè màu chữ
//         className={cn(styles.option, value === "list" && styles.optionSelected)}
//       >
//         Danh sách
//       </SegmentedToggle>

//       <SegmentedToggle
//         id="view-timetable"
//         name="view-mode"
//         value="timetable"
//         checked={value === "timetable"}
//         onChange={() => setValue("timetable")}
//         className={cn(
//           styles.option,
//           value === "timetable" && styles.optionSelected,
//         )}
//       >
//         Lịch học
//       </SegmentedToggle>
//     </fieldset>
//   );
// }

import { Segmented } from "antd";
import { useTranslations } from "next-intl";
import styles from "./view-switch.module.css";
import { useRegistrationStore, ViewMode } from "@entities/registration";

export function ViewSwitch() {
  const t = useTranslations("RegistrationPage");
  const { viewMode, setViewMode } = useRegistrationStore();

  return (
    <div className={styles.wrap}>
      <Segmented<ViewMode>
        styles={{
          root: {
            // background: "var(--seg-bg)",
            // padding: "4px",
            // mixBlendMode: "difference",
            boxShadow: "0 0 0 1px var(--seg-border)",
          },
          // item: {
          //   color: "var(--seg-text)",
          //   fontWeight: 700,
          //   fontSize: "15px",
          //   // background: "red",
          // },
          label: {
            // color: "var(--seg-text)",
            fontWeight: 500,
            // mixBlendMode: "exclusion",
            // position: "relative",
            // zIndex: 2,
          },
        }}
        shape="round"
        options={[
          { label: t("list"), value: "list" },
          { label: t("timetable"), value: "timetable" },
        ]}
        // onChange={(value) => {
        //   console.log(value); // string
        // }}
        value={viewMode}
        onChange={(value) => setViewMode(value)}
      />
    </div>
  );
}
