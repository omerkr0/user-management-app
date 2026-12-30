import { ApiError, Query, Stats, User, UserInput, UserPage } from './models';
export * from './models';

export const isPublicDemo=process.env.NEXT_PUBLIC_DIRECTORY_MODE==='hosted';
let sessionPromise:Promise<void>|undefined;

async function responseError(response:Response):Promise<ApiError> {
  const body=await response.json().catch(()=>null);
  const code=typeof body?.code==='string'?body.code:'';
  const fields=body?.fields&&typeof body.fields==='object'&&!Array.isArray(body.fields)?Object.keys(body.fields):[];
  return new ApiError(code,response.status,fields);
}
// Bootstrap once per page, even when the directory and metrics are loaded
// concurrently. The secure cookie is opaque to JavaScript.
async function initializeSession():Promise<void> {
  if(!isPublicDemo)return;
  if(!sessionPromise){
    sessionPromise=(async()=>{
      let response=await fetch('/api/session',{method:'POST',credentials:'same-origin'});
      // An expired or malformed cookie is explicitly cleared by the server.
      if(response.status===401)response=await fetch('/api/session',{method:'POST',credentials:'same-origin'});
      if(!response.ok)throw await responseError(response);
    })().catch(error=>{sessionPromise=undefined;throw error;});
  }
  await sessionPromise;
}
async function request<T>(route:string,init?:RequestInit):Promise<T> {
  await initializeSession();
  const response=await fetch('/api'+route,{...init,credentials:'same-origin',headers:{...(init?.body?{'Content-Type':'application/json'}:{}),...init?.headers}});
  if(!response.ok){
    // Never replay a mutation automatically in a different workspace.
    // The next explicit reload/request will bootstrap if the old session died.
    if(isPublicDemo&&response.status===401)sessionPromise=undefined;
    throw await responseError(response);
  }
  return response.status===204?undefined as T:response.json();
}
export const listUsers=(query:Query,signal?:AbortSignal)=>request<UserPage>('/users?'+new URLSearchParams({
  q:query.q,role:query.role,status:query.status,sort:query.sort,page:String(query.page),pageSize:String(query.pageSize)
}),{signal});
export const stats=(signal?:AbortSignal)=>request<Stats>('/stats',{signal});
export const saveUser=(input:UserInput,id?:number)=>request<User>(id==null?'/users':'/users/'+id,{
  method:id==null?'POST':'PUT',body:JSON.stringify(input),
});
export const deleteUser=(id:number)=>request<void>('/users/'+id,{method:'DELETE'});
export async function resetDemo(){
  if(!isPublicDemo)throw new ApiError('method_not_allowed',405);
  return request<void>('/reset',{method:'POST'});
}
