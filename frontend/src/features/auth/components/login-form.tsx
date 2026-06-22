import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input } from '@/components/ui';
import { loginSchema, type LoginFormValues } from '../schemas/login-schema';
import { useLogin } from '../hooks/use-login';
import { MfaVerifyForm } from './mfa-verify-form';
import { getApiErrorMessage } from '../utils/error-messages';

export function LoginForm() {
  const { login, isLoading, error, requiresMfa, mfaSessionToken, resetMfa } = useLogin();

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<LoginFormValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: {
      email: '',
      password: '',
    },
  });

  const onSubmit = (data: LoginFormValues) => {
    login(data);
  };

  if (requiresMfa && mfaSessionToken) {
    return <MfaVerifyForm sessionToken={mfaSessionToken} onBack={resetMfa} />;
  }

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
      {error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          {getApiErrorMessage(error)}
        </div>
      )}

      <Input
        label="Email Address"
        type="email"
        autoComplete="username"
        placeholder="company@example.com"
        helperText="Vendor users must sign in with the company email used during registration."
        error={errors.email?.message}
        {...register('email')}
      />

      <Input
        label="Password"
        type="password"
        autoComplete="current-password"
        placeholder="Enter your password"
        error={errors.password?.message}
        {...register('password')}
      />

      <Button type="submit" className="w-full" isLoading={isLoading}>
        Sign In
      </Button>
    </form>
  );
}
