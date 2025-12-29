"use client";

import React, { createContext, useContext, useMemo, useState } from "react";

export type RegisteredClass = {
  course_id: number;
  class_id: number;
};

type RegisteredClassCtx = {
  classes: RegisteredClass[];
  setClasses: React.Dispatch<React.SetStateAction<RegisteredClass[]>>;
};

const RegisteredClassContext = createContext<RegisteredClassCtx | undefined>(
  undefined
);

export function useRegisteredClasses() {
  const ctx = useContext(RegisteredClassContext);
  if (!ctx) {
    throw new Error(
      "useRegisteredClasses must be used within RegisteredClassProvider"
    );
  }
  return ctx;
}

export function RegisteredClassProvider({
  children,
}: {
  children: React.ReactNode;
}) {
  const [classes, setClasses] = useState<RegisteredClass[]>([]);

  const value = useMemo(() => ({ classes, setClasses }), [classes]);

  return (
    <RegisteredClassContext.Provider value={value}>
      {children}
    </RegisteredClassContext.Provider>
  );
}
