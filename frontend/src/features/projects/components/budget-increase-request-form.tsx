import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Card, CardContent, CardHeader, CardTitle } from '@/components/ui';
import {
  budgetIncreaseSchema,
  type BudgetIncreaseFormValues,
} from '../schemas/budget-increase-schema';
import { useProjectBudget } from '../hooks/use-project-budget';
import { useRequestBudgetIncrease } from '../hooks/use-budget-versions';

interface BudgetIncreaseRequestFormProps {
  projectId: string;
  onSuccess: () => void;
}

const currencyFormatter = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
});

function formatCurrency(value: number): string {
  return currencyFormatter.format(value);
}

export function BudgetIncreaseRequestForm({ projectId, onSuccess }: BudgetIncreaseRequestFormProps) {
  const { data: budget, isLoading: budgetLoading } = useProjectBudget(projectId);
  const requestIncrease = useRequestBudgetIncrease(projectId);
  const [successMessage, setSuccessMessage] = useState('');

  const {
    register,
    handleSubmit,
    watch,
    reset,
    formState: { errors },
  } = useForm<BudgetIncreaseFormValues>({
    resolver: zodResolver(budgetIncreaseSchema),
    defaultValues: {
      requestedAmount: undefined as unknown as number,
      justification: '',
      supportingDocuments: [],
    },
  });

  const watchedAmount = watch('requestedAmount');

  const onSubmit = (data: BudgetIncreaseFormValues) => {
    setSuccessMessage('');
    requestIncrease.mutate(
      {
        requestedAmount: data.requestedAmount,
        justification: data.justification,
        supportingDocuments: data.supportingDocuments,
      },
      {
        onSuccess: () => {
          setSuccessMessage('Budget increase request submitted successfully.');
          reset();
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
      aria-label="Request budget increase"
    >
      {/* Current budget status */}
      {budgetLoading ? (
        <div className="flex justify-center py-4">
          <div className="h-5 w-5 animate-spin rounded-full border-2 border-primary-600 border-t-transparent" />
        </div>
      ) : budget ? (
        <Card>
          <CardHeader>
            <CardTitle className="text-sm">Current Budget Status</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="grid gap-3 sm:grid-cols-3">
              <div>
                <div className="text-xs font-medium uppercase text-secondary-500">Total Budget</div>
                <div className="mt-1 text-sm font-semibold text-secondary-900">
                  {formatCurrency(budget.totalAmount)}
                </div>
              </div>
              <div>
                <div className="text-xs font-medium uppercase text-secondary-500">Allocated to WBS</div>
                <div className="mt-1 text-sm font-semibold text-secondary-900">
                  {formatCurrency(budget.totalWbsAllocated)}
                </div>
              </div>
              <div>
                <div className="text-xs font-medium uppercase text-secondary-500">Remaining</div>
                <div className={`mt-1 text-sm font-semibold ${budget.remainingBudget < 0 ? 'text-red-600' : 'text-green-600'}`}>
                  {formatCurrency(budget.remainingBudget)}
                </div>
              </div>
            </div>
            {budget.remainingBudget < 0 && (
              <div className="mt-3 rounded-md bg-red-50 px-3 py-2 text-xs text-red-700">
                Project is currently over budget by {formatCurrency(Math.abs(budget.remainingBudget))}
              </div>
            )}
          </CardContent>
        </Card>
      ) : null}

      {requestIncrease.error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          Failed to submit budget increase request. Please try again.
        </div>
      )}

      {successMessage && (
        <div className="rounded-md bg-green-50 p-3 text-sm text-green-700" role="status">
          {successMessage}
        </div>
      )}

      <Input
        label="Requested Increase Amount"
        type="number"
        min="1"
        step="0.01"
        placeholder="e.g. 500000000"
        error={errors.requestedAmount?.message}
        helperText={
          watchedAmount && watchedAmount > 0
            ? formatCurrency(watchedAmount)
            : undefined
        }
        {...register('requestedAmount', { valueAsNumber: true })}
      />

      <div>
        <label htmlFor="justification" className="mb-1 block text-sm font-medium text-secondary-700">
          Justification
        </label>
        <textarea
          id="justification"
          rows={4}
          className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm placeholder:text-secondary-400 focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
          placeholder="Explain why the budget increase is needed (min 10 characters)"
          {...register('justification')}
        />
        {errors.justification?.message && (
          <p className="mt-1 text-sm text-red-600">{errors.justification.message}</p>
        )}
      </div>

      <Input
        label="Supporting Documents (optional)"
        type="text"
        placeholder="Comma-separated document references or URLs"
        helperText="Enter document references separated by commas"
        {...register('supportingDocuments', {
          setValueAs: (v: string) =>
            v ? v.split(',').map((s: string) => s.trim()).filter(Boolean) : [],
        })}
      />

      <div className="flex justify-end gap-3 pt-4">
        <Button type="submit" isLoading={requestIncrease.isPending}>
          Submit Increase Request
        </Button>
      </div>
    </form>
  );
}
