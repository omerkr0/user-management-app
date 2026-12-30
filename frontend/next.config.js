/** @type {import('next').NextConfig} */
const hosted = process.env.NEXT_PUBLIC_DIRECTORY_MODE === 'hosted';
const nextConfig = {
  reactStrictMode: true,
  ...(hosted ? {
    // This is a frontend export, not a browser-only demo. Go serves the assets
    // and the live same-origin REST API from one hosted service.
    output: 'export',
    trailingSlash: true,
    images: {unoptimized: true},
  } : {
    async rewrites() {
      return [{ source: '/api/:path*', destination: `${process.env.DIRECTORY_API_URL || 'http://127.0.0.1:8000'}/api/:path*` }];
    },
  }),
};
module.exports = nextConfig;
