import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  // Required for the multi-stage production Docker image (standalone server.js).
  output: "standalone",
};

export default nextConfig;
