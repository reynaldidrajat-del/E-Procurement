import type { AuthUser } from '@/types';

/** Roles that bypass all permission checks */
const SUPERADMIN_ROLES = ['super_admin', 'superadmin'];

export interface RbacCheck {
  /** Required user types (user must match one). This is never bypassed by roles. */
  userTypes?: AuthUser['userType'][];
  /** Required roles (user must have at least one) */
  roles?: string[];
  /** Required permissions (user must have at least one) */
  permissions?: string[];
  /** If true, user must have ALL specified roles/permissions instead of any */
  requireAll?: boolean;
}

/** Check if user is a super admin (bypasses all permission checks) */
export function isSuperAdmin(user: AuthUser | null): boolean {
  if (!user) return false;
  return user.roles.some((role) => SUPERADMIN_ROLES.includes(role));
}

/** Check if user has a specific permission */
export function hasPermission(user: AuthUser | null, permission: string): boolean {
  if (!user) return false;
  if (isSuperAdmin(user)) return true;
  return user.permissions.includes(permission);
}

/** Check if user has a specific role */
export function hasRole(user: AuthUser | null, role: string): boolean {
  if (!user) return false;
  return user.roles.includes(role);
}

/** Check if user has any of the specified roles */
export function hasAnyRole(user: AuthUser | null, roles: string[]): boolean {
  if (!user || roles.length === 0) return false;
  if (isSuperAdmin(user)) return true;
  return roles.some((role) => user.roles.includes(role));
}

/** Check if user has all of the specified roles */
export function hasAllRoles(user: AuthUser | null, roles: string[]): boolean {
  if (!user || roles.length === 0) return false;
  if (isSuperAdmin(user)) return true;
  return roles.every((role) => user.roles.includes(role));
}

/** Check if user has any of the specified permissions */
export function hasAnyPermission(user: AuthUser | null, permissions: string[]): boolean {
  if (!user || permissions.length === 0) return false;
  if (isSuperAdmin(user)) return true;
  return permissions.some((perm) => user.permissions.includes(perm));
}

/** Check if user has all of the specified permissions */
export function hasAllPermissions(user: AuthUser | null, permissions: string[]): boolean {
  if (!user || permissions.length === 0) return false;
  if (isSuperAdmin(user)) return true;
  return permissions.every((perm) => user.permissions.includes(perm));
}

/** Perform a full RBAC check against a user */
export function checkAccess(user: AuthUser | null, check: RbacCheck): boolean {
  if (!user) return false;

  const { userTypes, roles, permissions, requireAll = false } = check;

  if (userTypes?.length && !userTypes.includes(user.userType)) {
    return false;
  }

  // If no constraints specified, allow access
  if (!roles?.length && !permissions?.length) return true;

  if (requireAll) {
    const rolesOk = !roles?.length || hasAllRoles(user, roles);
    const permsOk = !permissions?.length || hasAllPermissions(user, permissions);
    return rolesOk && permsOk;
  }

  const rolesOk = !roles?.length || hasAnyRole(user, roles);
  const permsOk = !permissions?.length || hasAnyPermission(user, permissions);

  // If both are specified, user needs to pass both checks
  if (roles?.length && permissions?.length) {
    return rolesOk && permsOk;
  }

  return rolesOk || permsOk;
}
