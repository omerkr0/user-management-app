import { ApiError, Query, Stats, User, UserInput, UserPage } from './models';
import * as Demo from './demoStore';
export * from './models';

export const isPublicDemo = process.env.NEXT_PUBLIC_DIRECTORY_MODE === 'demo';
export const publicBasePath = isPublicDemo ? process.env.NEXT_PUBLIC_DIRECTORY_BASE_PATH || '' : '';

async function request<T>(route: string, init?: RequestInit): Promise<T> {
  const response = await fetch('/api' + route, {...init, headers: {...(init?.body ? {'Content-Type':'application/json'} : {}), ...init?.headers}});
  if (!response.ok) {
    const body = await response.json().catch(() => null);
    const code = typeof body?.code === 'string' ? body.code : '';
    const fields = body?.fields && typeof body.fields === 'object' && !Array.isArray(body.fields) ? Object.keys(body.fields) : [];
    throw new ApiError(code, response.status, fields);
  }
  return response.status === 204 ? undefined as T : response.json();
}
export const listUsers = (query: Query, signal?: AbortSignal) => isPublicDemo ? Demo.list(query,signal) : request<UserPage>('/users?' + new URLSearchParams({
  q: query.q, role: query.role, status: query.status, sort: query.sort, page: String(query.page), pageSize: String(query.pageSize),
}), {signal});
export const stats = (signal?: AbortSignal) => isPublicDemo ? Demo.stats(signal) : request<Stats>('/stats', {signal});
export const saveUser = (input: UserInput, id?: number) => isPublicDemo ? Demo.save(input,id) : request<User>(id == null ? '/users' : '/users/' + id, {
  method: id == null ? 'POST' : 'PUT', body: JSON.stringify(input),
});
export const deleteUser = (id: number) => isPublicDemo ? Demo.remove(id) : request<void>('/users/' + id, {method:'DELETE'});
export async function resetDemo() {
  if (!isPublicDemo) throw new ApiError('method_not_allowed',405);
  return Demo.reset();
}
export function subscribeDemo(listener:()=>void) {
  if (!isPublicDemo) return ()=>{};
  return Demo.subscribe(listener);
}
