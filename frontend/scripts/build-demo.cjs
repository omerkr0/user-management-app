// Cross-platform public static build. Only frontend/out is deployable.
const {spawnSync} = require('node:child_process');
const path = require('node:path');
const fs = require('node:fs');
const cwd = path.resolve(__dirname,'..');
const env={
  ...process.env,
  NEXT_PUBLIC_DIRECTORY_MODE:'demo',
  NEXT_PUBLIC_DIRECTORY_BASE_PATH:process.env.NEXT_PUBLIC_DIRECTORY_BASE_PATH ?? '/user-management-app',
  NEXT_TELEMETRY_DISABLED:'1',
};
const result=spawnSync(process.execPath,[require.resolve('next/dist/bin/next'),'build','--webpack'],{cwd,env,stdio:'inherit'});
if(result.error)throw result.error;
if(result.status!==0)process.exit(result.status||1);
fs.writeFileSync(path.join(cwd,'out','.nojekyll'),'');
console.log('Static public demo exported to frontend/out. No server or database is included.');
