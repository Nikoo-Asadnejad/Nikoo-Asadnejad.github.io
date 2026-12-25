import type { NextConfig } from "next";
const config: NextConfig = {
  output: process.env.DOCKER_STANDALONE === "true" ? "standalone" : undefined,
  async rewrites() {
    return [
      {
        source: "/api/v1/admin/:path*",
        destination: `${process.env.API_ORIGIN || "http://localhost:8080"}/api/v1/admin/:path*`,
      },
    ];
  },
};
export default config;
