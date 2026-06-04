import { Navigate, useLocation } from 'react-router-dom';
import { useAuth } from '@/providers/auth-provider';
import { checkAccess, type RbacCheck } from './rbac';
import type { ReactNode } from 'react';

interface ProtectedRouteProps {
  children: ReactNode;
  /** RBAC check - roles and/or permissions required */
  access?: RbacCheck;
  /** Custom redirect path when not authenticated (default: /login) */
  loginPath?: string;
  /** Custom redirect path when access denied (default: /unauthorized) */
  unauthorizedPath?: string;
}

export function ProtectedRoute({
  children,
  access,
  loginPath = '/login',
  unauthorizedPath = '/unauthorized',
}: ProtectedRouteProps) {
  const { user, isAuthenticated, isLoading } = useAuth();
  const location = useLocation();

  if (isLoading) {
    return (
      <div className="flex h-screen items-center justify-center">
        <div className="h-8 w-8 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
      </div>
    );
  }

  if (!isAuthenticated) {
    return <Navigate to={loginPath} state={{ from: location }} replace />;
  }

  if (access && !checkAccess(user, access)) {
    return <Navigate to={unauthorizedPath} replace />;
  }

  return <>{children}</>;
}
