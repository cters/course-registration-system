"use client";
import { createContext, useContext } from "react";
import { Period } from "./types";

const PeriodContext = createContext<Period | null>(null);
export const usePeriod = () => useContext(PeriodContext);

export function PeriodProvider({
  period,
  children,
}: {
  children: React.ReactNode;
  period: Period | null;
}) {
  return (
    <PeriodContext.Provider value={period}>{children}</PeriodContext.Provider>
  );
}
