/** @type {import('next').NextConfig} */
const coreApiUrl = process.env.NEXT_PUBLIC_CORE_API_URL || 'http://localhost:8080';
const aiApiUrl = process.env.NEXT_PUBLIC_AI_API_URL || 'http://localhost:8000';

const nextConfig = {
  reactStrictMode: true,
  transpilePackages: ['@proptech/design-tokens'],
  async rewrites() {
    return [
      {
        source: '/api/v1/ai/:path*',
        destination: `${aiApiUrl}/api/v1/ai/:path*`,
      },
      {
        source: '/api/v1/:path*',
        destination: `${coreApiUrl}/api/v1/:path*`,
      },
    ];
  },
};

export default nextConfig;
