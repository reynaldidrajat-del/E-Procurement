import { useEffect } from 'react';
import { useSearchParams } from 'react-router-dom';
import { Button } from '@/components/ui';
import { useVerifyEmail } from '../hooks/use-vendor-registration';

export function EmailVerification() {
  const [searchParams] = useSearchParams();
  const token = searchParams.get('token');
  const vendorId = searchParams.get('vendorId');

  const { mutate: verifyEmail, isPending, isSuccess, error } = useVerifyEmail();

  useEffect(() => {
    if (token && vendorId) {
      verifyEmail({ vendorId, token });
    }
  }, [token, vendorId, verifyEmail]);

  if (!token || !vendorId) {
    return (
      <div className="text-center">
        <div className="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-blue-100">
          <svg className="h-8 w-8 text-blue-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
          </svg>
        </div>
        <h2 className="text-xl font-semibold text-secondary-900">Check Your Email</h2>
        <p className="mt-2 text-secondary-600">
          We&apos;ve sent a verification link to your email address.
          Please click the link to verify your account.
        </p>
        <p className="mt-4 text-sm text-secondary-500">
          The verification link expires in 24 hours.
        </p>
      </div>
    );
  }

  if (isPending) {
    return (
      <div className="text-center">
        <div className="mx-auto mb-4 h-8 w-8 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
        <p className="text-secondary-600">Verifying your email...</p>
      </div>
    );
  }

  if (isSuccess) {
    return (
      <div className="text-center">
        <div className="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-green-100">
          <svg className="h-8 w-8 text-green-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
          </svg>
        </div>
        <h2 className="text-xl font-semibold text-secondary-900">Email Verified!</h2>
        <p className="mt-2 text-secondary-600">
          Your email has been verified successfully. You can now complete your vendor profile.
        </p>
        <Button className="mt-4" onClick={() => window.location.assign('/vendor-portal/profile')}>
          Complete Profile
        </Button>
      </div>
    );
  }

  if (error) {
    return (
      <div className="text-center">
        <div className="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-red-100">
          <svg className="h-8 w-8 text-red-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
          </svg>
        </div>
        <h2 className="text-xl font-semibold text-secondary-900">Verification Failed</h2>
        <p className="mt-2 text-secondary-600">
          {error instanceof Error ? error.message : 'The verification link may have expired or is invalid.'}
        </p>
        <p className="mt-4 text-sm text-secondary-500">
          Please request a new verification email or contact support.
        </p>
      </div>
    );
  }

  return null;
}
