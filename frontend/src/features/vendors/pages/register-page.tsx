import { Link } from 'react-router-dom';
import { RegistrationForm } from '../components/registration-form';

export function RegisterPage() {
  return (
    <div className="flex min-h-screen items-center justify-center bg-secondary-50 px-4 py-12">
      <div className="w-full max-w-md">
        <div className="text-center">
          <h1 className="text-2xl font-bold text-secondary-900">Vendor Registration</h1>
          <p className="mt-2 text-sm text-secondary-600">
            Register your company to participate in procurement opportunities.
          </p>
        </div>

        <div className="mt-8 rounded-lg border border-secondary-200 bg-white p-6 shadow-sm">
          <RegistrationForm />
        </div>

        <p className="mt-4 text-center text-sm text-secondary-500">
          Already registered?{' '}
          <Link to="/login" className="font-medium text-primary-600 hover:text-primary-500">
            Sign in
          </Link>
        </p>
      </div>
    </div>
  );
}
