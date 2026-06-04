import { useState } from 'react';
import { useForm, Controller } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Select, Badge, Table, TableHeader, TableBody, TableRow, TableHead, TableCell, Modal } from '@/components/ui';
import { createRoleSchema, type CreateRoleFormValues } from '../schemas/user-schema';
import { useRoles, usePermissions, useCreateRole, useUpdateRolePermissions } from '../hooks/use-roles';
import { getApiErrorMessage } from '@/features/auth/utils/error-messages';
import type { Role } from '../types';

export function RoleManagement() {
  const { data: roles, isLoading: rolesLoading } = useRoles();
  const { data: permissions } = usePermissions();
  const roleItems = roles ?? [];
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [editingRole, setEditingRole] = useState<Role | null>(null);

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-xl font-semibold text-secondary-900">Roles & Permissions</h1>
        <Button onClick={() => setShowCreateModal(true)}>Create Role</Button>
      </div>

      {rolesLoading ? (
        <div className="flex justify-center py-8">
          <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
        </div>
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Role Name</TableHead>
              <TableHead>Type</TableHead>
              <TableHead>Permissions</TableHead>
              <TableHead>Actions</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {roleItems.map((role) => (
              <TableRow key={role.id}>
                <TableCell>
                  <div>
                    <p className="font-medium text-secondary-900">{role.name}</p>
                    {role.description && (
                      <p className="text-sm text-secondary-500">{role.description}</p>
                    )}
                  </div>
                </TableCell>
                <TableCell>
                  <Badge variant={role.roleType === 'internal' ? 'info' : 'default'}>
                    {role.roleType}
                  </Badge>
                </TableCell>
                <TableCell>
                  <span className="text-sm text-secondary-600">
                    {(role.permissions ?? []).length} permission{(role.permissions ?? []).length !== 1 ? 's' : ''}
                  </span>
                </TableCell>
                <TableCell>
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() => setEditingRole(role)}
                  >
                    Edit Permissions
                  </Button>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}

      <Modal
        isOpen={showCreateModal}
        onClose={() => setShowCreateModal(false)}
        title="Create Role"
        size="xl"
      >
        <CreateRoleForm
          permissions={permissions ?? []}
          onSuccess={() => setShowCreateModal(false)}
          onCancel={() => setShowCreateModal(false)}
        />
      </Modal>

      <Modal
        isOpen={editingRole !== null}
        onClose={() => setEditingRole(null)}
        title="Edit Role Permissions"
        size="document"
      >
        {editingRole && (
          <EditRolePermissionsForm
            role={editingRole}
            permissions={permissions ?? []}
            onSuccess={() => setEditingRole(null)}
            onCancel={() => setEditingRole(null)}
          />
        )}
      </Modal>
    </div>
  );
}

interface CreateRoleFormProps {
  permissions: Array<{ id: string; resource: string; action: string; description?: string }>;
  onSuccess: () => void;
  onCancel: () => void;
}

function CreateRoleForm({ permissions, onSuccess, onCancel }: CreateRoleFormProps) {
  const createRole = useCreateRole();

  const {
    register,
    handleSubmit,
    control,
    formState: { errors },
  } = useForm<CreateRoleFormValues>({
    resolver: zodResolver(createRoleSchema),
    defaultValues: {
      name: '',
      description: '',
      roleType: 'internal',
      permissionIds: [],
    },
  });

  const onSubmit = (data: CreateRoleFormValues) => {
    createRole.mutate(data, {
      onSuccess: () => {
        onSuccess();
      },
    });
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
      {createRole.error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          {getApiErrorMessage(createRole.error)}
        </div>
      )}

      <Input
        label="Role Name"
        error={errors.name?.message}
        {...register('name')}
      />

      <Input
        label="Description"
        error={errors.description?.message}
        {...register('description')}
      />

      <Select
        label="Role Type"
        options={[
          { value: 'internal', label: 'Internal' },
          { value: 'vendor', label: 'Vendor' },
        ]}
        error={errors.roleType?.message}
        {...register('roleType')}
      />

      <Controller
        name="permissionIds"
        control={control}
        render={({ field, fieldState }) => (
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Permissions
            </label>
            <div className="max-h-60 overflow-y-auto rounded-md border border-secondary-300 p-2">
              {permissions.map((perm) => (
                <label key={perm.id} className="flex items-center gap-2 py-1">
                  <input
                    type="checkbox"
                    value={perm.id}
                    checked={field.value.includes(perm.id)}
                    onChange={(e) => {
                      const newValue = e.target.checked
                        ? [...field.value, perm.id]
                        : field.value.filter((id) => id !== perm.id);
                      field.onChange(newValue);
                    }}
                    className="rounded border-secondary-300 text-primary-600 focus:ring-primary-500"
                  />
                  <span className="text-sm text-secondary-700">
                    {perm.resource}:{perm.action}
                  </span>
                </label>
              ))}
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
        <Button type="submit" isLoading={createRole.isPending}>
          Create Role
        </Button>
      </div>
    </form>
  );
}

interface EditRolePermissionsFormProps {
  role: Role;
  permissions: Array<{ id: string; resource: string; action: string; description?: string }>;
  onSuccess: () => void;
  onCancel: () => void;
}

function EditRolePermissionsForm({ role, permissions, onSuccess, onCancel }: EditRolePermissionsFormProps) {
  const updatePermissions = useUpdateRolePermissions(role.id);
  const [selectedIds, setSelectedIds] = useState<string[]>(
    (role.permissions ?? []).map((p) => p.id),
  );

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    updatePermissions.mutate(
      { permissionIds: selectedIds },
      { onSuccess: () => onSuccess() },
    );
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-4" noValidate>
      {updatePermissions.error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          {getApiErrorMessage(updatePermissions.error)}
        </div>
      )}

      <p className="text-sm text-secondary-600">
        Editing permissions for <strong>{role.name}</strong>
      </p>

      <div className="max-h-60 overflow-y-auto rounded-md border border-secondary-300 p-2">
        {permissions.map((perm) => (
          <label key={perm.id} className="flex items-center gap-2 py-1">
            <input
              type="checkbox"
              value={perm.id}
              checked={selectedIds.includes(perm.id)}
              onChange={(e) => {
                setSelectedIds((prev) =>
                  e.target.checked
                    ? [...prev, perm.id]
                    : prev.filter((id) => id !== perm.id),
                );
              }}
              className="rounded border-secondary-300 text-primary-600 focus:ring-primary-500"
            />
            <span className="text-sm text-secondary-700">
              {perm.resource}:{perm.action}
            </span>
          </label>
        ))}
      </div>

      <div className="flex justify-end gap-3 pt-4">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={updatePermissions.isPending}>
          Save Permissions
        </Button>
      </div>
    </form>
  );
}
