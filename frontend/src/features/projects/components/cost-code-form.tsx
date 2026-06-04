import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input } from '@/components/ui';
import { createCostCodeSchema, type CreateCostCodeFormValues } from '../schemas/project-schema';
import { useCreateCostCode } from '../hooks/use-cost-codes';

interface CostCodeFormProps {
  projectId: string;
  onSuccess: () => void;
  onCancel: () => void;
}

export function CostCodeForm({ projectId, onSuccess, onCancel }: CostCodeFormProps) {
  const createCostCode = useCreateCostCode(projectId);

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<CreateCostCodeFormValues>({
    resolver: zodResolver(createCostCodeSchema),
    defaultValues: {
      code: '',
      name: '',
      category: '',
    },
  });

  const onSubmit = (data: CreateCostCodeFormValues) => {
    createCostCode.mutate(data, { onSuccess });
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
      <h2 className="text-lg font-semibold text-secondary-900">Add Cost Code</h2>

      {createCostCode.error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          Failed to create cost code. Please try again.
        </div>
      )}

      <Input
        label="Cost Code"
        placeholder="e.g. CC-001"
        error={errors.code?.message}
        {...register('code')}
      />

      <Input
        label="Name"
        placeholder="e.g. Structural Steel"
        error={errors.name?.message}
        {...register('name')}
      />

      <Input
        label="Category"
        placeholder="e.g. Materials"
        error={errors.category?.message}
        {...register('category')}
      />

      <div className="flex justify-end gap-3 pt-4">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={createCostCode.isPending}>
          Add Cost Code
        </Button>
      </div>
    </form>
  );
}
