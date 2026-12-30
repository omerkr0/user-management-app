import Head from 'next/head';
import Home from '@/components/Home';
export default function Index() {
  return <>
    <Head>
      <title>Directory · User Management</title>
      <link rel="icon" href="/directory.svg" type="image/svg+xml" />
      <meta name="description" content="Local user management dashboard built with Next.js, Go and SQLite." />
      <meta name="viewport" content="width=device-width, initial-scale=1" />
    </Head>
    <Home />
  </>;
}
