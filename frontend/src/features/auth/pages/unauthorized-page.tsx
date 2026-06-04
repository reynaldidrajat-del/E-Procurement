import { useNavigate } from 'react-router-dom';
import { Button } from '@/components/ui';
import { useAuth } from '@/providers/auth-provider';

export function UnauthorizedPage() {
  const navigate = useNavigate();
  const { user } = useAuth();

  const handleGoBack = () => {
    const fallbackPath = user?.userType === 'vendor' ? '/vendor-portal/dashboard' : '/';
    navigate(fallbackPath, { replace: true });
  };

  return (
    <div className="flex min-h-screen items-center justify-center bg-secondary-50 px-4">
      <div className="text-center">
        <h1 className="text-4xl font-bold text-secondary-900">403</h1>
        <p className="mt-2 text-lg text-secondary-600">Access Denied</p>
        <p className="mt-1 text-sm text-secondary-500">
          You do not have permission to access this page.
        </p>
        <div className="mt-6">
          <Button onClick={handleGoBack} variant="outline">
            Go Back
          </Button>
        </div>
      </div>
    </div>
  );
}
