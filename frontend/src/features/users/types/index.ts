import type { BaseEntity } from '@/types';

export type UserStatus = 'active' | 'inactive' | 'suspended';
export type UserType = 'internal' | 'vendor';

export interface User extends BaseEntity {
  email: string;
  firstName: string;
  lastName: string;
  userType: UserType;
  vendorId?: string;
  status: UserStatus;
  mfaEnabled: boolean;
  lastLoginAt?: string;
  roles: Role[];
}

export interface Role extends BaseEntity {
  name: string;
  description?: string;
  roleType: 'internal' | 'vendor';
  permissions: Permission[];
}

export interface Permission {
  id: string;
  resource: string;
  action: string;
  description?: string;
}

export interface CreateUserRequest {
  email: string;
  firstName: string;
  lastName: string;
  password: string;
  userType: UserType;
  vendorId?: string | undefined;
  status: UserStatus;
  roleIds: string[];
}

export interface UpdateUserRequest {
  email: string;
  firstName: string;
  lastName: string;
  status: UserStatus;
  roleIds?: string[] | undefined;
}

export interface CreateRoleRequest {
  name: string;
  description?: string | undefined;
  roleType: 'internal' | 'vendor';
  permissionIds: string[];
}

export interface UpdateRolePermissionsRequest {
  permissionIds: string[];
}
