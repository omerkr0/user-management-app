// Browser-only synthetic demo. Never performs a network request.
import {ApiError, Query, Role, roles, Stats, Status, statuses, User, UserInput, UserPage} from './models';

export const storageKey='user-management-app.public-demo.v1';
const maxUsers=200;
type DemoState={version:1;nextId:number;users:User[]};
const demoNames:[string,string,Role,Status][]=[
  ['Ada Brooks','ada.brooks','Admin','Active'],['Maya Chen','maya.chen','Member','Active'],
  ['Leo Martins','leo.martins','Viewer','Active'],['Deniz Kaya','deniz.kaya','Member','Invited'],
  ['Noah Reed','noah.reed','Member','Active'],['Ece Aras','ece.aras','Viewer','Inactive'],
  ['Lina Park','lina.park','Admin','Active'],['Amir Patel','amir.patel','Member','Active'],
  ['Sofia Ruiz','sofia.ruiz','Viewer','Invited'],['Alex Morgan','alex.morgan','Member','Inactive'],
  ['Avery Cook','avery.cook','Member','Active'],['Sam Rivera','sam.rivera','Viewer','Active'],
];
function seed():DemoState {
  const now=new Date().toISOString();
  return {version:1,nextId:demoNames.length+1,users:demoNames.map(([fullname,username,role,status],index)=>({
    id:index+1,fullname,username,role,status,email:username+'@example.test',birthdate:'',createdAt:now,updatedAt:now
  }))};
}
function storage():Storage {
  try { return window.localStorage; }
  catch { throw new ApiError('storage_unavailable',503); }
}
function write(state:DemoState) {
  try { storage().setItem(storageKey,JSON.stringify(state)); }
  catch { throw new ApiError('storage_unavailable',503); }
}
function validRole(value:string):value is Role { return (roles as readonly string[]).includes(value); }
function validStatus(value:string):value is Status { return (statuses as readonly string[]).includes(value); }
function validUser(value:unknown):value is User {
  if (!value||typeof value!=='object') return false;
  const v=value as Record<string,unknown>;
  return Number.isSafeInteger(v.id)&&Number(v.id)>0&&
    ['fullname','username','email','birthdate','createdAt','updatedAt','role','status'].every(k=>typeof v[k]==='string')&&
    validRole(String(v.role))&&validStatus(String(v.status));
}
function validState(value:unknown):value is DemoState {
  if (!value||typeof value!=='object') return false;
  const v=value as Record<string,unknown>;
  if(v.version!==1||!Number.isSafeInteger(v.nextId)||Number(v.nextId)<1||!Array.isArray(v.users)||v.users.length>maxUsers||!v.users.every(validUser)) return false;
  return new Set(v.users.map(user=>user.id)).size===v.users.length && v.users.every(user=>user.id<Number(v.nextId));
}
function read():DemoState {
  let raw;
  try { raw=storage().getItem(storageKey); }
  catch { throw new ApiError('storage_unavailable',503); }
  if(raw===null){const state=seed();write(state);return state;}
  try {
    const state:unknown=JSON.parse(raw);
    if(validState(state))return state;
  } catch { /* keep corrupted data until an explicit reset */ }
  throw new ApiError('storage_corrupt',422);
}
function ensureNotAborted(signal?:AbortSignal) {
  if(signal?.aborted)throw new DOMException('Aborted','AbortError');
}
// Matches the server's tolerant Turkish dotted/dotless I search folding.
function fold(s:string) {return s.replace(/[Iİı]/gu,'i').toLowerCase();}
function validate(input:UserInput):UserInput {
  const normalized={...input,username:input.username.trim(),fullname:input.fullname.trim(),email:input.email.trim().toLowerCase()};
  const errors:(keyof UserInput)[]=[];
  const length=Array.from(normalized.fullname).length;
  if(length<2||length>80)errors.push('fullname');
  if(!/^[a-zA-Z0-9._-]{3,32}$/.test(normalized.username))errors.push('username');
  if(!/^[^\s@]+@[^\s@]+$/.test(normalized.email)||normalized.email.length>254)errors.push('email');
  if(normalized.birthdate){
    const d=new Date(normalized.birthdate+'T00:00:00Z');
    if(Number.isNaN(d.valueOf())||d.getUTCFullYear()<1900||d>new Date()||d.toISOString().slice(0,10)!==normalized.birthdate)errors.push('birthdate');
  }
  if(!validRole(normalized.role))errors.push('role');
  if(!validStatus(normalized.status))errors.push('status');
  if(errors.length)throw new ApiError('validation',422,errors);
  if(!normalized.email.endsWith('@example.test'))throw new ApiError('demo_email',422);
  return normalized;
}
export async function list(query:Query,signal?:AbortSignal):Promise<UserPage> {
  ensureNotAborted(signal);
  const {users}=read();
  if(!Number.isSafeInteger(query.page)||query.page<1||!Number.isSafeInteger(query.pageSize)||query.pageSize<1||query.pageSize>50)
    throw new ApiError('invalid_pagination',400);
  if((query.role&&!validRole(query.role))||(query.status&&!validStatus(query.status))||!['newest','oldest','name','name-desc'].includes(query.sort))
    throw new ApiError('invalid_filter',400);
  const search=fold(query.q.trim());
  const filtered=users.filter(user=>(!search||[user.fullname,user.username,user.email].some(value=>fold(value).includes(search)))&&
    (!query.role||query.role===user.role)&&(!query.status||query.status===user.status));
  filtered.sort((a,b)=>{
    if(query.sort==='name'||query.sort==='name-desc') {
      const name=fold(a.fullname).localeCompare(fold(b.fullname));
      return (query.sort==='name-desc'?-name:name)||(query.sort==='name-desc'?b.id-a.id:a.id-b.id);
    }
    return query.sort==='oldest'?a.id-b.id:b.id-a.id;
  });
  return {page:query.page,pageSize:query.pageSize,total:filtered.length,items:filtered.slice((query.page-1)*query.pageSize,query.page*query.pageSize)};
}
export async function stats(signal?:AbortSignal):Promise<Stats> {
  ensureNotAborted(signal);
  const {users}=read();
  const result={total:users.length,active:0,invited:0,inactive:0,admin:0,member:0,viewer:0};
  for(const user of users){
    result[user.status.toLowerCase() as 'active'|'invited'|'inactive']++;
    result[user.role.toLowerCase() as 'admin'|'member'|'viewer']++;
  }
  return result;
}
export async function save(input:UserInput,id?:number):Promise<User> {
  const values=validate(input);
  const state=read();
  const existing=id===undefined?undefined:state.users.find(user=>user.id===id);
  if(id!==undefined&&!existing)throw new ApiError('not_found',404);
  if(state.users.some(user=>user.id!==id&&(fold(user.username)===fold(values.username)||fold(user.email)===fold(values.email))))throw new ApiError('conflict',409);
  if(!existing&&state.users.length>=maxUsers)throw new ApiError('demo_limit',422);
  const now=new Date().toISOString();
  const user:User={...values,id:existing?.id??state.nextId,createdAt:existing?.createdAt??now,updatedAt:now};
  if(existing)state.users=state.users.map(record=>record.id===id?user:record);
  else {state.users.push(user);state.nextId++;}
  write(state);
  return user;
}
export async function remove(id:number):Promise<void> {
  const state=read();
  if(!state.users.some(user=>user.id===id))throw new ApiError('not_found',404);
  state.users=state.users.filter(user=>user.id!==id);
  write(state);
}
export async function reset():Promise<void> {write(seed());}
export function subscribe(listener:()=>void) {
  const onStorage=(event:StorageEvent)=>{if(event.key===storageKey||event.key===null)listener();};
  window.addEventListener('storage',onStorage);
  return ()=>window.removeEventListener('storage',onStorage);
}
