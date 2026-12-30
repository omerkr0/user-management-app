// Build the hosted frontend that calls the real Go API at the same origin.
const {spawnSync} = require('node:child_process');
const path = require('node:path');
const fs = require('node:fs');
const cwd = path.resolve(__dirname,'..');
const env={...process.env,NEXT_PUBLIC_DIRECTORY_MODE:'hosted',NEXT_TELEMETRY_DISABLED:'1'};
const result=spawnSync(process.execPath,[require.resolve('next/dist/bin/next'),'build','--webpack'],{cwd,env,stdio:'inherit'});
if(result.error)throw result.error;
if(result.status!==0)process.exit(result.status||1);
fs.writeFileSync(path.join(cwd,'out','.directory-hosted'),'directory-hosted-v1\n');
console.log('Hosted frontend exported to frontend/out; the Go service must serve this directory AND the real API.');
