import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Select } from '@/components/ui';
import { getApiErrorMessage } from '@/lib/api';
import {
  createProjectBudgetSchema,
  type CreateProjectBudgetFormValues,
} from '../schemas/project-budget-schema';
import { useCreateProjectBudget } from '../hooks/use-project-budget';

interface ProjectBudgetFormProps {
  projectId: string;
  onSuccess: () => void;
  onCancel: () => void;
}

const CURRENCY_OPTIONS = [
  { value: 'IDR', label: 'IDR - Indonesian Rupiah' },
  { value: 'USD', label: 'USD - US Dollar' },
];

/**
 * Format a number as IDR currency string for display hints.
 */
function formatIDR(value: number): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(value);
}

export function ProjectBudgetForm({ projectId, onSuccess, onCancel }: ProjectBudgetFormProps) {
  const createBudget = useCreateProjectBudget(projectId);
  const [successMessage, setSuccessMessage] = useState('');

  const {
    register,
    handleSubmit,
    watch,
    formState: { errors },
  } = useForm<CreateProjectBudgetFormValues>({
    resolver: zodResolver(createProjectBudgetSchema),
    defaultValues: {
      totalAmount: undefined as unknown as number,
      currency: 'IDR',
    },
  });

  const watchedAmount = watch('totalAmount');
  const watchedCurrency = watch('currency');
  const errorMessage = createBudget.error
    ? getApiErrorMessage(
        createBudget.error,
        'Failed to save project budget. Please check the values and try again.',
      )
    : '';

  const onSubmit = (data: CreateProjectBudgetFormValues) => {
    setSuccessMessage('');
    createBudget.mutate(
      { totalAmount: data.totalAmount, currency: data.currency },
      {
        onSuccess: () => {
          setSuccessMessage('Project budget saved successfully.');
          onSuccess();
        },
      },
    );
  };

  return (
    <form
      onSubmit={handleSubmit(onSubmit)}
      className="space-y-5"
      noValidate
      aria-label="Set project budget"
    >
      {errorMessage && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          {errorMessage}
        </div>
      )}

      {successMessage && (
        <div className="rounded-md bg-green-50 p-3 text-sm text-green-700" role="status">
          {successMessage}
        </div>
      )}

      <Input
        label="Total Budget Amount"
        type="number"
        min="1"
        step="0.01"
        placeholder="e.g. 1000000000"
        error={errors.totalAmount?.message}
        helperText={
          watchedAmount && watchedAmount > 0 && watchedCurrency === 'IDR'
            ? formatIDR(watchedAmount)
            : undefined
        }
        {...register('totalAmount', { valueAsNumber: true })}
      />

      <Select
        label="Currency"
        options={CURRENCY_OPTIONS}
        error={errors.currency?.message}
        {...register('currency')}
      />

      <div className="flex justify-end gap-3 pt-4">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={createBudget.isPending}>
          Save Budget
        </Button>
      </div>
    </form>
  );
}
