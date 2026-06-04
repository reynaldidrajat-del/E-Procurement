import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input } from '@/components/ui';
import { registerVendorSchema, type RegisterVendorFormValues } from '../schemas/vendor-schema';
import { useRegisterVendor } from '../hooks/use-vendor-registration';

export function RegistrationForm() {
  const { mutate: registerVendor, isPending, error } = useRegisterVendor();

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<RegisterVendorFormValues>({
    resolver: zodResolver(registerVendorSchema),
    defaultValues: {
      vendorName: '',
      companyEmail: '',
      password: '',
      confirmPassword: '',
    },
  });

  const onSubmit = (data: RegisterVendorFormValues) => {
    registerVendor({
      vendorName: data.vendorName,
      companyEmail: data.companyEmail,
      password: data.password,
    });
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
      {error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          {error instanceof Error ? error.message : 'Registration failed. Please try again.'}
        </div>
      )}

      <Input
        label="Company Name"
        placeholder="Enter your company name"
        error={errors.vendorName?.message}
        {...register('vendorName')}
      />

      <Input
        label="Company Email"
        type="email"
        autoComplete="email"
        placeholder="company@example.com"
        error={errors.companyEmail?.message}
        {...register('companyEmail')}
      />

      <Input
        label="Password"
        type="password"
        autoComplete="new-password"
        placeholder="Minimum 8 characters"
        error={errors.password?.message}
        {...register('password')}
      />

      <Input
        label="Confirm Password"
        type="password"
        autoComplete="new-password"
        placeholder="Re-enter your password"
        error={errors.confirmPassword?.message}
        {...register('confirmPassword')}
      />

      <Button type="submit" className="w-full" isLoading={isPending}>
        Register
      </Button>
    </form>
  );
}
