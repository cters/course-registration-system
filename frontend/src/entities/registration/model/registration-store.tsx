"use client";

import React, { createContext, useContext, useMemo, useState } from "react";

export type RegisteredClass = {
  course_id: number;
  class_id: number;
};

export type ViewMode = "list" | "timetable";

type RegisCtx = {
  classes: RegisteredClass[];
  setClasses: React.Dispatch<React.SetStateAction<RegisteredClass[]>>;
  viewMode: ViewMode;
  setViewMode: React.Dispatch<React.SetStateAction<ViewMode>>;
};

const Context = createContext<RegisCtx | undefined>(undefined);

export function useRegistrationStore() {
  const ctx = useContext(Context);
  if (!ctx) {
    throw new Error(
      "useRegistrationStore must be used within RegisteredClassProvider",
    );
  }
  return ctx;
}

export function RegistrationProvider({
  children,
}: {
  children: React.ReactNode;
}) {
  const [classes, setClasses] = useState<RegisteredClass[]>([]);
  const [viewMode, setViewMode] = useState<ViewMode>("list");

  const value = useMemo(
    () => ({ classes, setClasses, viewMode, setViewMode }),
    [classes, viewMode],
  );

  return <Context.Provider value={value}>{children}</Context.Provider>;
}
