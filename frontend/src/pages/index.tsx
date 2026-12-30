import Head from 'next/head';
import { useEffect } from 'react';
import Home from '@/components/Home';
import {copy,useLanguage} from '@/lib/i18n';
export default function Index() {
  const locale=useLanguage();
  const t=copy(locale);
  useEffect(()=>{document.documentElement.lang=locale},[locale]);
  return <>
    <Head>
      <title>{t.title}</title>
      <link rel="icon" href="/directory.svg" type="image/svg+xml" />
      <meta name="description" content={t.description} />
      <meta name="viewport" content="width=device-width, initial-scale=1" />
    </Head>
    <Home locale={locale}/>
  </>;
}
