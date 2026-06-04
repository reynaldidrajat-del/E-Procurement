import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input } from '@/components/ui';
import { useCreateVariationOrder } from '../hooks/use-contracts';
import { createVOSchema, type CreateVOFormValues } from '../schemas/contract-schema';

interface CreateVOFormProps {
  contractId: string;
  onSuccess: () => void;
  onCancel: () => void;
}

export function CreateVOForm({ contractId, onSuccess, onCancel }: CreateVOFormProps) {
  const createVO = useCreateVariationOrder(contractId);

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<CreateVOFormValues>({
    resolver: zodResolver(createVOSchema),
    defaultValues: {
      reason: '',
      scopeChange: '',
      priceChange: 0,
    },
  });

  const onSubmit = (data: CreateVOFormValues) => {
    createVO.mutate(
      {
        reason: data.reason,
        scopeChange: data.scopeChange,
        quantityChange: data.quantityChange,
        priceChange: data.priceChange,
        scheduleImpactDays: data.scheduleImpactDays,
      },
      {
        onSuccess: () => {
          onSuccess();
        },
      },
    );
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
      <div>
        <label className="mb-1 block text-sm font-medium text-secondary-700">
          Reason *
        </label>
        <textarea
          className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
          rows={3}
          placeholder="Reason for variation order..."
          {...register('reason')}
        />
        {errors.reason && (
          <p className="mt-1 text-sm text-red-600">{errors.reason.message}</p>
        )}
      </div>

      <div>
        <label className="mb-1 block text-sm font-medium text-secondary-700">
          Scope Change Description *
        </label>
        <textarea
          className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
          rows={3}
          placeholder="Describe the scope change..."
          {...register('scopeChange')}
        />
        {errors.scopeChange && (
          <p className="mt-1 text-sm text-red-600">{errors.scopeChange.message}</p>
        )}
      </div>

      <div className="grid grid-cols-3 gap-4">
        <div>
          <label className="mb-1 block text-sm font-medium text-secondary-700">
            Price Change *
          </label>
          <Input
            type="number"
            step="0.01"
            {...register('priceChange', { valueAsNumber: true })}
            placeholder="0.00"
          />
          {errors.priceChange && (
            <p className="mt-1 text-sm text-red-600">{errors.priceChange.message}</p>
          )}
          <p className="mt-0.5 text-xs text-secondary-500">
            Positive = increase, Negative = decrease
          </p>
        </div>
        <div>
          <label className="mb-1 block text-sm font-medium text-secondary-700">
            Quantity Change
          </label>
          <Input
            type="number"
            step="0.01"
            {...register('quantityChange', { valueAsNumber: true })}
            placeholder="0"
          />
        </div>
        <div>
          <label className="mb-1 block text-sm font-medium text-secondary-700">
            Schedule Impact (days)
          </label>
          <Input
            type="number"
            {...register('scheduleImpactDays', { valueAsNumber: true })}
            placeholder="0"
          />
          {errors.scheduleImpactDays && (
            <p className="mt-1 text-sm text-red-600">{errors.scheduleImpactDays.message}</p>
          )}
        </div>
      </div>

      <div className="flex justify-end gap-3 border-t border-secondary-200 pt-4">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={createVO.isPending}>
          Submit Variation Order
        </Button>
      </div>

      {createVO.isError && (
        <p className="text-sm text-red-600">
          Failed to create variation order. Please try again.
        </p>
      )}
    </form>
  );
}
