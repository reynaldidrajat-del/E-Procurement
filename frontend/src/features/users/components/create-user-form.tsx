import { useForm, Controller } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Select } from '@/components/ui';
import { createUserSchema, type CreateUserFormValues } from '../schemas/user-schema';
import { useCreateUser } from '../hooks/use-users';
import { useRoles } from '../hooks/use-roles';
import { getApiErrorMessage } from '@/features/auth/utils/error-messages';

interface CreateUserFormProps {
  onSuccess: () => void;
  onCancel: () => void;
}

export function CreateUserForm({ onSuccess, onCancel }: CreateUserFormProps) {
  const createUser = useCreateUser();
  const { data: roles } = useRoles();

  const {
    register,
    handleSubmit,
    control,
    watch,
    formState: { errors },
  } = useForm<CreateUserFormValues>({
    resolver: zodResolver(createUserSchema),
    defaultValues: {
      email: '',
      firstName: '',
      lastName: '',
      password: '',
      userType: 'internal',
      status: 'active',
      roleIds: [],
    },
  });

  const userType = watch('userType');

  const filteredRoles = roles?.filter((role) => role.roleType === userType) ?? [];

  const onSubmit = (data: CreateUserFormValues) => {
    createUser.mutate(data, {
      onSuccess: () => {
        onSuccess();
      },
    });
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
      <h2 className="text-lg font-semibold text-secondary-900">Create User</h2>

      {createUser.error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          {getApiErrorMessage(createUser.error)}
        </div>
      )}

      <div className="grid grid-cols-2 gap-4">
        <Input
          label="First Name"
          error={errors.firstName?.message}
          {...register('firstName')}
        />
        <Input
          label="Last Name"
          error={errors.lastName?.message}
          {...register('lastName')}
        />
      </div>

      <Input
        label="Email"
        type="email"
        error={errors.email?.message}
        {...register('email')}
      />

      <Input
        label="Password"
        type="password"
        error={errors.password?.message}
        {...register('password')}
      />

      <div className="grid grid-cols-2 gap-4">
        <Select
          label="User Type"
          options={[
            { value: 'internal', label: 'Internal' },
            { value: 'vendor', label: 'Vendor' },
          ]}
          error={errors.userType?.message}
          {...register('userType')}
        />

        <Select
          label="Status"
          options={[
            { value: 'active', label: 'Active' },
            { value: 'inactive', label: 'Inactive' },
            { value: 'suspended', label: 'Suspended' },
          ]}
          error={errors.status?.message}
          {...register('status')}
        />
      </div>

      {userType === 'vendor' && (
        <Input
          label="Vendor ID"
          error={errors.vendorId?.message}
          {...register('vendorId')}
        />
      )}

      <Controller
        name="roleIds"
        control={control}
        render={({ field, fieldState }) => (
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Roles
            </label>
            <div className="max-h-40 overflow-y-auto rounded-md border border-secondary-300 p-2">
              {filteredRoles.length === 0 ? (
                <p className="text-sm text-secondary-500">No roles available for this user type.</p>
              ) : (
                filteredRoles.map((role) => (
                  <label key={role.id} className="flex items-center gap-2 py-1">
                    <input
                      type="checkbox"
                      value={role.id}
                      checked={field.value.includes(role.id)}
                      onChange={(e) => {
                        const newValue = e.target.checked
                          ? [...field.value, role.id]
                          : field.value.filter((id) => id !== role.id);
                        field.onChange(newValue);
                      }}
                      className="rounded border-secondary-300 text-primary-600 focus:ring-primary-500"
                    />
                    <span className="text-sm text-secondary-700">{role.name}</span>
                  </label>
                ))
              )}
            </div>
            {fieldState.error && (
              <p className="mt-1 text-sm text-red-600" role="alert">
                {fieldState.error.message}
              </p>
            )}
          </div>
        )}
      />

      <div className="flex justify-end gap-3 pt-4">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={createUser.isPending}>
          Create User
        </Button>
      </div>
    </form>
  );
}
