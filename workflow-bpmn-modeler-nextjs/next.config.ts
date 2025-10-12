import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  // Enable SCSS support
  sassOptions: {
    includePaths: ['./src/styles'],
  },
  // Configure webpack for bpmn-js
  webpack: (config, { isServer }) => {
    // Handle bpmn-js and other libraries that might have issues with SSR
    if (!isServer) {
      config.resolve.fallback = {
        ...config.resolve.fallback,
        fs: false,
        path: false,
        crypto: false,
      };
    }
    
    return config;
  },
  // Disable strict mode for bpmn-js compatibility
  reactStrictMode: false,
};

export default nextConfig;
