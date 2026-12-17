import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  // Required for the multi-stage production Docker image (standalone server.js).
  output: "standalone",
  images: {
    remotePatterns: [
      { protocol: "https", hostname: "images.unsplash.com" },
      { protocol: "http", hostname: "localhost", port: "9000" },
      { protocol: "http", hostname: "127.0.0.1", port: "9000" },
      { protocol: "http", hostname: "silo", port: "9000" },
    ],
  },
};

export default nextConfig;
