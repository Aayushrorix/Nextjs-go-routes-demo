import type { NextConfig } from 'next'

const nextConfig: NextConfig = {
  // Copies the compiled Go executable into .next/standalone,
  // so production servers don't need Go installed.
  output: 'standalone',
  experimental: {
    goRoutes: true,
  },
  agentRules: false
}

export default nextConfig
