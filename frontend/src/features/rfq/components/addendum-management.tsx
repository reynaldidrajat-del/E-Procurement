import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Badge, Input } from '@/components/ui';
import { formatLocaleDate, formatLocaleDateTime } from '@/lib/utils';
import { useRfqAddendums, useCreateAddendum } from '../hooks/use-rfq';
import {
  createAddendumSchema,
  type CreateAddendumFormValues,
} from '../schemas/rfq-schema';

interface AddendumManagementProps {
  rfqId: string;
  canCreate: boolean;
}

export function AddendumManagement({ rfqId, canCreate }: AddendumManagementProps) {
  const [showForm, setShowForm] = useState(false);
  const { data: addendums, isLoading } = useRfqAddendums(rfqId);
  const createAddendum = useCreateAddendum(rfqId);

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<CreateAddendumFormValues>({
    resolver: zodResolver(createAddendumSchema),
    defaultValues: {
      title: '',
      description: '',
      deadlineExtension: '',
    },
  });

  const onSubmit = (data: CreateAddendumFormValues) => {
    createAddendum.mutate(
      {
        title: data.title,
        description: data.description,
        deadlineExtension: data.deadlineExtension || undefined,
      },
      {
        onSuccess: () => {
          reset();
          setShowForm(false);
        },
      },
    );
  };

  if (isLoading) {
    return (
      <div className="flex justify-center py-8">
        <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h3 className="text-lg font-semibold text-secondary-900">Addendums</h3>
        <div className="flex items-center gap-2">
          <Badge variant="default">{(addendums ?? []).length} issued</Badge>
          {canCreate && !showForm && (
            <Button size="sm" onClick={() => setShowForm(true)}>
              Issue Addendum
            </Button>
          )}
        </div>
      </div>

      {/* Create Addendum Form */}
      {showForm && (
        <form
          onSubmit={handleSubmit(onSubmit)}
          className="rounded-md border border-secondary-200 p-4 space-y-4"
        >
          <h4 className="text-sm font-medium text-secondary-700">New Addendum</h4>

          {createAddendum.error && (
            <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
              Failed to create addendum. Please try again.
            </div>
          )}

          <Input
            label="Title"
            placeholder="Addendum title..."
            error={errors.title?.message}
            {...register('title')}
          />

          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Description
            </label>
            <textarea
              className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
              rows={4}
              placeholder="Describe the changes or additional information..."
              {...register('description')}
            />
            {errors.description && (
              <p className="mt-1 text-sm text-red-600">{errors.description.message}</p>
            )}
          </div>

          <Input
            label="Deadline Extension (optional)"
            type="datetime-local"
            error={errors.deadlineExtension?.message}
            {...register('deadlineExtension')}
          />
          <p className="text-xs text-secondary-500 -mt-3">
            Leave empty if no deadline change is needed. If set, the submission deadline will be extended.
          </p>

          <div className="flex gap-2">
            <Button type="submit" size="sm" isLoading={createAddendum.isPending}>
              Issue Addendum
            </Button>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => {
                reset();
                setShowForm(false);
              }}
            >
              Cancel
            </Button>
          </div>
        </form>
      )}

      {/* Addendum List */}
      <div className="space-y-3">
        {(addendums ?? []).map((addendum, index) => (
          <div
            key={addendum.id}
            className="rounded-md border border-secondary-200 p-4 space-y-2"
          >
            <div className="flex items-start justify-between">
              <div>
                <h5 className="text-sm font-medium text-secondary-900">
                  Addendum #{(addendums ?? []).length - index}: {addendum.title}
                </h5>
                <p className="text-xs text-secondary-500">
                  Issued by {addendum.issuedBy} ·{' '}
                  {formatLocaleDateTime(addendum.issuedAt)}
                </p>
              </div>
              {addendum.deadlineExtension && (
                <Badge variant="warning">
                  Deadline extended to{' '}
                  {formatLocaleDate(addendum.deadlineExtension)}
                </Badge>
              )}
            </div>
            <p className="text-sm text-secondary-700 whitespace-pre-wrap">
              {addendum.description}
            </p>
            {addendum.distributedAt && (
              <p className="text-xs text-green-600">
                ✓ Distributed to all vendors on{' '}
                {formatLocaleDateTime(addendum.distributedAt)}
              </p>
            )}
          </div>
        ))}
      </div>

      {(addendums ?? []).length === 0 && !showForm && (
        <p className="text-center text-sm text-secondary-500 py-8">
          No addendums issued yet.
        </p>
      )}
    </div>
  );
}
