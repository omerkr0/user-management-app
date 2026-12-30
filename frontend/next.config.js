/** @type {import('next').NextConfig} */
const demo = process.env.NEXT_PUBLIC_DIRECTORY_MODE === 'demo';
const basePath = demo ? process.env.NEXT_PUBLIC_DIRECTORY_BASE_PATH || '' : '';
if (basePath && !/^\/[A-Za-z0-9._-]+(?:\/[A-Za-z0-9._-]+)*$/.test(basePath)) {
  throw new Error('DIRECTORY_BASE_PATH must be an absolute repository path without a trailing slash.');
}
const nextConfig = {
  reactStrictMode: true,
  ...(demo ? {
    output: 'export',
    basePath,
    trailingSlash: true,
    images: {unoptimized: true},
  } : {
    async rewrites() {
      return [{ source: '/api/:path*', destination: `${process.env.DIRECTORY_API_URL || 'http://127.0.0.1:8000'}/api/:path*` }];
    },
  }),
};
module.exports = nextConfig;
