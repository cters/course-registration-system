import type { NextConfig } from "next";
import createNextIntlPlugin from "next-intl/plugin";

const nextConfig: NextConfig = {
  /* config options here */
  // experimental: {
  //   useCache: true,
  // },
  cacheComponents: true,
  output: "standalone",
  allowedDevOrigins: ["http://localhost:3000", "http://192.168.1.2:3000"],
};

const withNextIntl = createNextIntlPlugin("./src/shared/i18n/request.ts");
export default withNextIntl(nextConfig);
