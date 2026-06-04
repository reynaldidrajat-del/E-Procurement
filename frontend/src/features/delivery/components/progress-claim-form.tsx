import { useFieldArray, useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Card, CardContent, CardHeader, CardTitle } from '@/components/ui';
import { useCreateProgressClaim } from '../hooks/use-delivery';
import { createProgressClaimSchema, type CreateProgressClaimFormValues } from '../schemas/delivery-schema';

interface ProgressClaimFormProps {
  contractId: string;
  contractValue: number;
  retentionPercentage: number;
  previousCumulativeProgress: number;
  onSuccess: (claimId: string) => void;
  onCancel: () => void;
}

export function ProgressClaimForm({
  contractId,
  contractValue,
  retentionPercentage,
  previousCumulativeProgress,
  onSuccess,
  onCancel,
}: ProgressClaimFormProps) {
  const createClaim = useCreateProgressClaim();

  const {
    register,
    control,
    handleSubmit,
    watch,
    formState: { errors },
  } = useForm<CreateProgressClaimFormValues>({
    resolver: zodResolver(createProgressClaimSchema),
    defaultValues: {
      contractId,
      periodStart: '',
      periodEnd: '',
      claimedProgressPercentage: 0,
      previousCumulativeProgress,
      currentProgress: 0,
      deductions: [],
    },
  });

  const { fields: deductionFields, append: appendDeduction, remove: removeDeduction } = useFieldArray({
    control,
    name: 'deductions',
  });

  const watchedCurrentProgress = watch('currentProgress');
  const watchedDeductions = watch('deductions');

  // Cumulative calculation display
  const cumulativeProgress = previousCumulativeProgress + (watchedCurrentProgress || 0);
  const currentClaimValue = (watchedCurrentProgress / 100) * contractValue;
  const totalDeductions = (watchedDeductions ?? []).reduce((sum, d) => sum + (d.amount || 0), 0);
  const retentionAmount = (currentClaimValue * retentionPercentage) / 100;
  const netClaimValue = currentClaimValue - retentionAmount - totalDeductions;

  const onSubmit = (data: CreateProgressClaimFormValues) => {
    createClaim.mutate(
      {
        contractId: data.contractId,
        periodStart: data.periodStart,
        periodEnd: data.periodEnd,
        claimedProgressPercentage: data.currentProgress,
        previousCumulativeProgress: data.previousCumulativeProgress,
        currentProgress: data.currentProgress,
        retentionPercentage,
        deductions: data.deductions?.map((d) => ({
          description: d.description,
          amount: d.amount,
        })),
      },
      {
        onSuccess: (claim) => {
          onSuccess(claim.id);
        },
      },
    );
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-6" noValidate>
      {/* Contract Reference */}
      <div className="grid grid-cols-2 gap-4">
        <div>
          <label className="mb-1 block text-sm font-medium text-secondary-700">
            Contract Reference
          </label>
          <Input {...register('contractId')} disabled />
        </div>
        <div>
          <label className="mb-1 block text-sm font-medium text-secondary-700">
            Contract Value
          </label>
          <Input value={contractValue.toLocaleString('id-ID', { style: 'currency', currency: 'IDR' })} disabled />
        </div>
      </div>

      {/* Claim Period */}
      <div className="grid grid-cols-2 gap-4">
        <div>
          <label className="mb-1 block text-sm font-medium text-secondary-700">
            Period Start *
          </label>
          <Input type="date" {...register('periodStart')} />
          {errors.periodStart && (
            <p className="mt-1 text-sm text-red-600">{errors.periodStart.message}</p>
          )}
        </div>
        <div>
          <label className="mb-1 block text-sm font-medium text-secondary-700">
            Period End *
          </label>
          <Input type="date" {...register('periodEnd')} />
          {errors.periodEnd && (
            <p className="mt-1 text-sm text-red-600">{errors.periodEnd.message}</p>
          )}
        </div>
      </div>

      {/* Progress Input */}
      <div className="grid grid-cols-3 gap-4">
        <div>
          <label className="mb-1 block text-sm font-medium text-secondary-700">
            Previous Cumulative (%)
          </label>
          <Input
            type="number"
            step="0.01"
            {...register('previousCumulativeProgress', { valueAsNumber: true })}
            disabled
          />
        </div>
        <div>
          <label className="mb-1 block text-sm font-medium text-secondary-700">
            Current Progress (%) *
          </label>
          <Input
            type="number"
            step="0.01"
            {...register('currentProgress', { valueAsNumber: true })}
            placeholder="0.00"
          />
          {errors.currentProgress && (
            <p className="mt-1 text-sm text-red-600">{errors.currentProgress.message}</p>
          )}
        </div>
        <div>
          <label className="mb-1 block text-sm font-medium text-secondary-700">
            Claimed Progress (%) *
          </label>
          <Input
            type="number"
            step="0.01"
            {...register('claimedProgressPercentage', { valueAsNumber: true })}
            placeholder="0.00"
          />
          {errors.claimedProgressPercentage && (
            <p className="mt-1 text-sm text-red-600">{errors.claimedProgressPercentage.message}</p>
          )}
        </div>
      </div>

      {/* Cumulative Calculation Display */}
      <Card>
        <CardHeader>
          <CardTitle>Claim Calculation Summary</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-2 gap-4 text-sm">
            <div className="flex justify-between">
              <span className="text-secondary-600">Cumulative Progress:</span>
              <span className={cumulativeProgress > 100 ? 'font-medium text-red-600' : 'font-medium text-secondary-900'}>
                {cumulativeProgress.toFixed(2)}%
              </span>
            </div>
            <div className="flex justify-between">
              <span className="text-secondary-600">Current Claim Value:</span>
              <span className="font-medium text-secondary-900">
                {currentClaimValue.toLocaleString('id-ID', { style: 'currency', currency: 'IDR' })}
              </span>
            </div>
            <div className="flex justify-between">
              <span className="text-secondary-600">Retention ({retentionPercentage}%):</span>
              <span className="font-medium text-red-600">
                -{retentionAmount.toLocaleString('id-ID', { style: 'currency', currency: 'IDR' })}
              </span>
            </div>
            <div className="flex justify-between">
              <span className="text-secondary-600">Total Deductions:</span>
              <span className="font-medium text-red-600">
                -{totalDeductions.toLocaleString('id-ID', { style: 'currency', currency: 'IDR' })}
              </span>
            </div>
            <div className="col-span-2 border-t border-secondary-200 pt-2 flex justify-between">
              <span className="font-medium text-secondary-700">Net Claim Value:</span>
              <span className="font-bold text-primary-700">
                {netClaimValue.toLocaleString('id-ID', { style: 'currency', currency: 'IDR' })}
              </span>
            </div>
          </div>

          {cumulativeProgress > 100 && (
            <p className="mt-3 text-sm text-red-600">
              Cumulative progress exceeds 100%. Maximum claimable for this period: {(100 - previousCumulativeProgress).toFixed(2)}%
            </p>
          )}
        </CardContent>
      </Card>

      {/* Deductions */}
      <div className="space-y-3">
        <div className="flex items-center justify-between">
          <h4 className="text-sm font-medium text-secondary-700">Itemized Deductions</h4>
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => appendDeduction({ description: '', amount: 0 })}
          >
            + Add Deduction
          </Button>
        </div>

        {deductionFields.length > 0 && (
          <div className="space-y-3">
            {deductionFields.map((field, index) => (
              <div
                key={field.id}
                className="flex items-start gap-3 rounded-md border border-secondary-200 p-3"
              >
                <div className="flex-1">
                  <Input
                    {...register(`deductions.${index}.description`)}
                    placeholder="Deduction description *"
                  />
                  {errors.deductions?.[index]?.description && (
                    <p className="mt-1 text-xs text-red-600">
                      {errors.deductions[index]?.description?.message}
                    </p>
                  )}
                </div>
                <div className="w-40">
                  <Input
                    type="number"
                    step="0.01"
                    {...register(`deductions.${index}.amount`, { valueAsNumber: true })}
                    placeholder="Amount *"
                  />
                  {errors.deductions?.[index]?.amount && (
                    <p className="mt-1 text-xs text-red-600">
                      {errors.deductions[index]?.amount?.message}
                    </p>
                  )}
                </div>
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  onClick={() => removeDeduction(index)}
                >
                  Remove
                </Button>
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Actions */}
      <div className="flex justify-end gap-3 border-t border-secondary-200 pt-4">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={createClaim.isPending}>
          Submit Progress Claim
        </Button>
      </div>

      {createClaim.isError && (
        <p className="text-sm text-red-600">
          Failed to submit progress claim. Please try again.
        </p>
      )}
    </form>
  );
}
