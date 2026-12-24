import type { NextConfig } from "next";
const config: NextConfig = {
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
