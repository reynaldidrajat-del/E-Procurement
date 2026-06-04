import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import {
  Button,
  Badge,
  Input,
  Modal,
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
  Card,
  CardHeader,
  CardTitle,
  CardContent,
} from '@/components/ui';
import { formatLocaleDate, parseValidDate } from '@/lib/utils';
import { useDelegates, useCreateDelegate, useRemoveDelegate } from '../hooks/use-approval';
import { createDelegateSchema } from '../schemas/approval-schema';
import type { CreateDelegateFormValues } from '../schemas/approval-schema';

export function DelegateManagement() {
  const { data: delegates, isLoading } = useDelegates();
  const createMutation = useCreateDelegate();
  const removeMutation = useRemoveDelegate();
  const [showCreateModal, setShowCreateModal] = useState(false);

  const form = useForm<CreateDelegateFormValues>({
    resolver: zodResolver(createDelegateSchema),
    defaultValues: {
      delegateUserId: '',
      roleId: '',
      startDate: '',
      endDate: '',
    },
  });

  const handleCreate = async (data: CreateDelegateFormValues) => {
    await createMutation.mutateAsync({
      delegateUserId: data.delegateUserId,
      roleId: data.roleId,
      startDate: data.startDate,
      endDate: data.endDate,
    });
    setShowCreateModal(false);
    form.reset();
  };

  const handleRemove = async (delegateId: string) => {
    await removeMutation.mutateAsync(delegateId);
  };

  const isActiveDelegate = (startDate: string, endDate: string | undefined) => {
    const now = new Date();
    const start = parseValidDate(startDate);
    if (!start) return false;

    if (now < start) return false;
    if (endDate) {
      const end = parseValidDate(endDate);
      if (!end) return false;
      if (now > end) return false;
    }
    return true;
  };

  return (
    <>
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle>Delegate Management</CardTitle>
            <Button onClick={() => setShowCreateModal(true)}>Add Delegate</Button>
          </div>
        </CardHeader>
        <CardContent>
          <p className="mb-4 text-sm text-secondary-600">
            Configure delegates who can act on your behalf for approval decisions during your absence.
          </p>

          {isLoading ? (
            <div className="flex justify-center py-8">
              <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Delegate</TableHead>
                  <TableHead>Role</TableHead>
                  <TableHead>Start Date</TableHead>
                  <TableHead>End Date</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {(delegates ?? []).map((delegate) => (
                  <TableRow key={delegate.id}>
                    <TableCell className="font-medium">
                      {delegate.delegateUserName}
                    </TableCell>
                    <TableCell className="text-sm text-secondary-600">
                      {delegate.roleName}
                    </TableCell>
                    <TableCell className="text-sm text-secondary-600">
                      {formatLocaleDate(delegate.startDate)}
                    </TableCell>
                    <TableCell className="text-sm text-secondary-600">
                      {delegate.endDate
                        ? formatLocaleDate(delegate.endDate)
                        : 'No end date'}
                    </TableCell>
                    <TableCell>
                      <Badge
                        variant={
                          delegate.isActive && isActiveDelegate(delegate.startDate, delegate.endDate)
                            ? 'success'
                            : 'default'
                        }
                      >
                        {delegate.isActive && isActiveDelegate(delegate.startDate, delegate.endDate)
                          ? 'Active'
                          : 'Inactive'}
                      </Badge>
                    </TableCell>
                    <TableCell>
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => handleRemove(delegate.id)}
                        disabled={removeMutation.isPending}
                      >
                        Remove
                      </Button>
                    </TableCell>
                  </TableRow>
                ))}
                {(delegates ?? []).length === 0 && (
                  <TableRow>
                    <TableCell colSpan={6} className="text-center text-secondary-500">
                      No delegates configured.
                    </TableCell>
                  </TableRow>
                )}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      {/* Create Delegate Modal */}
      <Modal
        isOpen={showCreateModal}
        onClose={() => setShowCreateModal(false)}
        title="Add Delegate"
      >
        <form onSubmit={form.handleSubmit(handleCreate)} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-secondary-700 mb-1">
              Delegate User ID <span className="text-red-500">*</span>
            </label>
            <Input
              placeholder="Enter user ID of the delegate"
              {...form.register('delegateUserId')}
            />
            {form.formState.errors.delegateUserId && (
              <p className="mt-1 text-sm text-red-600">
                {form.formState.errors.delegateUserId.message}
              </p>
            )}
          </div>

          <div>
            <label className="block text-sm font-medium text-secondary-700 mb-1">
              Role <span className="text-red-500">*</span>
            </label>
            <Input
              placeholder="Enter role ID to delegate"
              {...form.register('roleId')}
            />
            {form.formState.errors.roleId && (
              <p className="mt-1 text-sm text-red-600">
                {form.formState.errors.roleId.message}
              </p>
            )}
          </div>

          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-secondary-700 mb-1">
                Start Date <span className="text-red-500">*</span>
              </label>
              <Input
                type="date"
                {...form.register('startDate')}
              />
              {form.formState.errors.startDate && (
                <p className="mt-1 text-sm text-red-600">
                  {form.formState.errors.startDate.message}
                </p>
              )}
            </div>
            <div>
              <label className="block text-sm font-medium text-secondary-700 mb-1">
                End Date
              </label>
              <Input
                type="date"
                {...form.register('endDate')}
              />
            </div>
          </div>

          <div className="flex justify-end gap-3 pt-2">
            <Button variant="ghost" type="button" onClick={() => setShowCreateModal(false)}>
              Cancel
            </Button>
            <Button type="submit" disabled={createMutation.isPending}>
              {createMutation.isPending ? 'Adding...' : 'Add Delegate'}
            </Button>
          </div>
        </form>
      </Modal>
    </>
  );
}
