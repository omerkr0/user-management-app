export const roles = ['Admin', 'Member', 'Viewer'] as const;
export const statuses = ['Active', 'Invited', 'Inactive'] as const;
export type Role = typeof roles[number];
export type Status = typeof statuses[number];
export interface UserInput {
  username: string;
  fullname: string;
  email: string;
  birthdate: string;
  role: Role;
  status: Status;
}
export interface User extends UserInput {
  id: number;
  createdAt: string;
  updatedAt: string;
}
export interface UserPage {
  items: User[];
  total: number;
  page: number;
  pageSize: number;
}
export interface Stats {
  total: number;
  active: number;
  invited: number;
  inactive: number;
  admin: number;
  member: number;
  viewer: number;
}
export interface Query {
  q: string;
  role: string;
  status: string;
  sort: string;
  page: number;
  pageSize: number;
}
export class ApiError extends Error {
  constructor(message: string, public readonly fields: Record<string, string> = {}) { super(message); }
}
async function request<T>(route: string, init?: RequestInit): Promise<T> {
  const response = await fetch('/api' + route, {...init, headers: {...(init?.body ? {'Content-Type':'application/json'} : {}), ...init?.headers}});
  if (!response.ok) {
    const body = await response.json().catch(() => null);
    throw new ApiError(body?.error ?? 'The directory is temporarily unavailable. Please retry.', body?.fields);
  }
  return response.status === 204 ? undefined as T : response.json();
}
export const listUsers = (query: Query, signal?: AbortSignal) => request<UserPage>('/users?' + new URLSearchParams({
  q: query.q, role: query.role, status: query.status, sort: query.sort, page: String(query.page), pageSize: String(query.pageSize),
}), {signal});
export const stats = (signal?: AbortSignal) => request<Stats>('/stats', {signal});
export const saveUser = (input: UserInput, id?: number) => request<User>(id == null ? '/users' : '/users/' + id, {
  method: id == null ? 'POST' : 'PUT', body: JSON.stringify(input),
});
export const deleteUser = (id: number) => request<void>('/users/' + id, {method:'DELETE'});
