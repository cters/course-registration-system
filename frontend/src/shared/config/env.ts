export const env = {
  nodeEnv: process.env.NODE_ENV ?? "development",
  apiUrl: process.env.NEXT_PUBLIC_API_URL ?? "",
  useMockPeriods: process.env.NEXT_PUBLIC_USE_MOCK_PERIODS === "true",
} as const;

export const isDev = env.nodeEnv === "development";
