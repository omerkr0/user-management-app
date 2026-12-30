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
  constructor(public readonly code: string, public readonly status: number, public readonly fields: string[] = []) { super(code); }
}
