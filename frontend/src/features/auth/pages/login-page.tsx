import { Navigate, useLocation, Link } from 'react-router-dom';
import { useAuth } from '@/providers/auth-provider';
import { getDefaultAuthenticatedPath } from '@/lib/auth/redirect';
import { LoginForm } from '../components/login-form';

export function LoginPage() {
  const { user, isAuthenticated, isLoading } = useAuth();
  const location = useLocation();
  const successMessage = (location.state as { message?: string } | null)?.message;

  if (isLoading) {
    return (
      <div className="flex h-screen items-center justify-center">
        <div className="h-8 w-8 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
      </div>
    );
  }

  if (isAuthenticated && user) {
    return <Navigate to={getDefaultAuthenticatedPath(user)} replace />;
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-secondary-50 px-4">
      <div className="w-full max-w-md">
        <div className="mb-8 text-center">
          <h1 className="text-2xl font-bold text-secondary-900">E-Procurement</h1>
          <p className="mt-2 text-sm text-secondary-600">
            Sign in to your account
          </p>
        </div>

        <div className="rounded-lg bg-white p-8 shadow-md">
          {successMessage && (
            <div className="mb-4 rounded-md bg-green-50 p-3 text-sm text-green-700" role="status">
              {successMessage}
            </div>
          )}
          <LoginForm />
          <p className="mt-4 text-center text-sm text-secondary-500">
            Want to become a vendor?{' '}
            <Link to="/vendor-portal/register" className="font-medium text-primary-600 hover:text-primary-500">
              Register here
            </Link>
          </p>
        </div>
      </div>
    </div>
  );
}
