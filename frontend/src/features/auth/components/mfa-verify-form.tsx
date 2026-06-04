import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input } from '@/components/ui';
import { mfaSchema, type MfaFormValues } from '../schemas/login-schema';
import { useMfaVerify } from '../hooks/use-mfa-verify';
import { getApiErrorMessage } from '../utils/error-messages';

interface MfaVerifyFormProps {
  sessionToken: string;
  onBack: () => void;
}

export function MfaVerifyForm({ sessionToken, onBack }: MfaVerifyFormProps) {
  const { verify, isLoading, error } = useMfaVerify();

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<MfaFormValues>({
    resolver: zodResolver(mfaSchema),
    defaultValues: {
      code: '',
    },
  });

  const onSubmit = (data: MfaFormValues) => {
    verify({ code: data.code, sessionToken });
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
      <div className="text-center">
        <h3 className="text-lg font-medium text-secondary-900">Two-Factor Authentication</h3>
        <p className="mt-1 text-sm text-secondary-600">
          Enter the 6-digit code from your authenticator app.
        </p>
      </div>

      {error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          {getApiErrorMessage(error)}
        </div>
      )}

      <Input
        label="Verification Code"
        type="text"
        inputMode="numeric"
        autoComplete="one-time-code"
        placeholder="000000"
        maxLength={6}
        error={errors.code?.message}
        {...register('code')}
      />

      <Button type="submit" className="w-full" isLoading={isLoading}>
        Verify
      </Button>

      <button
        type="button"
        onClick={onBack}
        className="w-full text-center text-sm text-primary-600 hover:text-primary-700"
      >
        Back to login
      </button>
    </form>
  );
}
