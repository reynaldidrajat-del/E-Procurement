import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Card, CardHeader, CardTitle, CardContent } from '@/components/ui';
import { budgetRevisionSchema, type BudgetRevisionFormValues } from '../schemas/project-schema';
import { useLockBudget, useRequestBudgetRevision, useBudgetSummary } from '../hooks/use-budgets';

interface BudgetLockFormProps {
  projectId: string;
  onSuccess: () => void;
}

export function BudgetLockForm({ projectId, onSuccess }: BudgetLockFormProps) {
  const [showRevisionForm, setShowRevisionForm] = useState(false);
  const [lockResult, setLockResult] = useState<string | null>(null);
  const lockBudget = useLockBudget(projectId);
  const requestRevision = useRequestBudgetRevision(projectId);
  const { data: summary } = useBudgetSummary(projectId);

  const handleLockAll = () => {
    lockBudget.mutate(
      { lockAll: true },
      {
        onSuccess: (result) => {
          setLockResult(`Successfully locked ${result.locked_count} budget line(s).`);
          onSuccess();
        },
      },
    );
  };

  const {
    register,
    handleSubmit,
    formState: { errors },
    reset,
  } = useForm<BudgetRevisionFormValues>({
    resolver: zodResolver(budgetRevisionSchema),
    defaultValues: {
      budgetLineId: '',
      revisedBudget: 0,
      forecastFinalCost: 0,
      reason: '',
    },
  });

  const onRevisionSubmit = (data: BudgetRevisionFormValues) => {
    requestRevision.mutate(data, {
      onSuccess: () => {
        reset();
        setShowRevisionForm(false);
        onSuccess();
      },
    });
  };

  const lockedLines = summary?.lines.filter((l) => l.isLocked) ?? [];
  const unlockedLines = summary?.lines.filter((l) => !l.isLocked) ?? [];

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader>
          <CardTitle>Lock Baseline Budget</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <p className="text-sm text-secondary-600">
            Locking the baseline budget prevents modifications to budget line amounts, WBS assignments,
            and cost code assignments until a budget revision is submitted and approved.
          </p>

          <div className="flex items-center gap-4">
            <div className="text-sm text-secondary-700">
              <span className="font-medium">{unlockedLines.length}</span> unlocked line(s) ·{' '}
              <span className="font-medium">{lockedLines.length}</span> locked line(s)
            </div>
            <Button
              onClick={handleLockAll}
              disabled={unlockedLines.length === 0}
              isLoading={lockBudget.isPending}
              variant="primary"
            >
              Lock All Budget Lines
            </Button>
          </div>

          {lockBudget.error && (
            <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
              Failed to lock budget. Please try again.
            </div>
          )}

          {lockResult && (
            <div className="rounded-md bg-green-50 p-3 text-sm text-green-700">
              {lockResult}
            </div>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle>Budget Revision</CardTitle>
            {!showRevisionForm && lockedLines.length > 0 && (
              <Button size="sm" variant="outline" onClick={() => setShowRevisionForm(true)}>
                Request Revision
              </Button>
            )}
          </div>
        </CardHeader>
        <CardContent>
          {lockedLines.length === 0 ? (
            <p className="text-sm text-secondary-500">
              No locked budget lines. Lock the baseline first before requesting revisions.
            </p>
          ) : showRevisionForm ? (
            <form onSubmit={handleSubmit(onRevisionSubmit)} className="space-y-4" noValidate>
              {requestRevision.error && (
                <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
                  Failed to submit revision request. Please try again.
                </div>
              )}

              <div>
                <label
                  htmlFor="budgetLineId"
                  className="mb-1 block text-sm font-medium text-secondary-700"
                >
                  Budget Line
                </label>
                <select
                  id="budgetLineId"
                  className="block w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                  {...register('budgetLineId')}
                >
                  <option value="">Select a locked budget line...</option>
                  {lockedLines.map((line) => (
                    <option key={line.id} value={line.id}>
                      {line.wbsCode ?? line.wbsId} / {line.costCodeCode ?? line.costCodeId} — Approved: {line.approvedBudget.toLocaleString()}
                    </option>
                  ))}
                </select>
                {errors.budgetLineId && (
                  <p className="mt-1 text-sm text-red-600">{errors.budgetLineId.message}</p>
                )}
              </div>

              <div className="grid grid-cols-2 gap-4">
                <Input
                  label="Revised Budget"
                  type="number"
                  step="0.01"
                  min="0"
                  error={errors.revisedBudget?.message}
                  {...register('revisedBudget', { valueAsNumber: true })}
                />
                <Input
                  label="Forecast Final Cost"
                  type="number"
                  step="0.01"
                  min="0"
                  error={errors.forecastFinalCost?.message}
                  {...register('forecastFinalCost', { valueAsNumber: true })}
                />
              </div>

              <div>
                <label
                  htmlFor="reason"
                  className="mb-1 block text-sm font-medium text-secondary-700"
                >
                  Reason for Revision
                </label>
                <textarea
                  id="reason"
                  rows={3}
                  className="block w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                  placeholder="Provide justification for the budget revision (min 10 characters)..."
                  {...register('reason')}
                />
                {errors.reason && (
                  <p className="mt-1 text-sm text-red-600">{errors.reason.message}</p>
                )}
              </div>

              <div className="flex justify-end gap-3">
                <Button type="button" variant="outline" onClick={() => setShowRevisionForm(false)}>
                  Cancel
                </Button>
                <Button type="submit" isLoading={requestRevision.isPending}>
                  Submit Revision Request
                </Button>
              </div>
            </form>
          ) : (
            <p className="text-sm text-secondary-500">
              {lockedLines.length} locked budget line(s) available for revision requests.
            </p>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
