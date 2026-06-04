import type { AuthUser } from '@/types';

const INTERNAL_HOME_PATH = '/';
const VENDOR_HOME_PATH = '/vendor-portal/dashboard';

const PUBLIC_AUTH_PATHS = new Set(['/login', '/unauthorized']);
const PUBLIC_VENDOR_PATHS = new Set(['/vendor-portal/register', '/vendor-portal/verify-email']);

export function getDefaultAuthenticatedPath(user: AuthUser): string {
  return user.userType === 'vendor' ? VENDOR_HOME_PATH : INTERNAL_HOME_PATH;
}

export function getPostLoginRedirectPath(user: AuthUser, requestedPath?: string): string {
  const defaultPath = getDefaultAuthenticatedPath(user);

  if (!requestedPath || PUBLIC_AUTH_PATHS.has(requestedPath)) {
    return defaultPath;
  }

  if (user.userType === 'vendor') {
    return isVendorProtectedPath(requestedPath) ? requestedPath : defaultPath;
  }

  return requestedPath.startsWith('/vendor-portal') ? defaultPath : requestedPath;
}

function isVendorProtectedPath(path: string): boolean {
  return path.startsWith('/vendor-portal') && !PUBLIC_VENDOR_PATHS.has(path);
}
