import { useForm, Controller } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Select } from '@/components/ui';
import { editUserSchema, type EditUserFormValues } from '../schemas/user-schema';
import { useUpdateUser } from '../hooks/use-users';
import { useRoles } from '../hooks/use-roles';
import { getApiErrorMessage } from '@/features/auth/utils/error-messages';
import type { User } from '../types';

interface EditUserFormProps {
  user: User;
  onSuccess: () => void;
  onCancel: () => void;
}

export function EditUserForm({ user, onSuccess, onCancel }: EditUserFormProps) {
  const updateUser = useUpdateUser(user.id);
  const { data: roles } = useRoles();

  const filteredRoles = roles?.filter((role) => role.roleType === user.userType) ?? [];

  const {
    register,
    handleSubmit,
    control,
    formState: { errors },
  } = useForm<EditUserFormValues>({
    resolver: zodResolver(editUserSchema),
    defaultValues: {
      email: user.email,
      firstName: user.firstName,
      lastName: user.lastName,
      status: user.status,
      roleIds: user.roles.map((r) => r.id),
    },
  });

  const onSubmit = (data: EditUserFormValues) => {
    updateUser.mutate(data, {
      onSuccess: () => {
        onSuccess();
      },
    });
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
      <h2 className="text-lg font-semibold text-secondary-900">Edit User</h2>

      {updateUser.error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          {getApiErrorMessage(updateUser.error)}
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
                <p className="text-sm text-secondary-500">No roles available.</p>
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
        <Button type="submit" isLoading={updateUser.isPending}>
          Save Changes
        </Button>
      </div>
    </form>
  );
}
