export type Block = {
  dayIndex: number; // 0..6
  startPeriod: number; // 1..12
  span: number; // >=1
  key: string; // unique
  // weeks: number[];
  content: (props?: {
    className?: string;
    style?: React.CSSProperties;
  }) => React.ReactNode;
};
