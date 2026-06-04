import { EmailVerification } from '../components/email-verification';

export function VerifyEmailPage() {
  return (
    <div className="flex min-h-screen items-center justify-center bg-secondary-50 px-4 py-12">
      <div className="w-full max-w-md">
        <div className="rounded-lg border border-secondary-200 bg-white p-8 shadow-sm">
          <EmailVerification />
        </div>
      </div>
    </div>
  );
}
