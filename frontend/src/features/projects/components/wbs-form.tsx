import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input } from '@/components/ui';
import { createWBSSchema, type CreateWBSFormValues } from '../schemas/project-schema';
import { useCreateWBS } from '../hooks/use-wbs';

interface WBSFormProps {
  projectId: string;
  parentId?: string | undefined;
  onSuccess: () => void;
  onCancel: () => void;
}

export function WBSForm({ projectId, parentId, onSuccess, onCancel }: WBSFormProps) {
  const createWBS = useCreateWBS(projectId);

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<CreateWBSFormValues>({
    resolver: zodResolver(createWBSSchema),
    defaultValues: {
      parentId: parentId ?? '',
      code: '',
      name: '',
    },
  });

  const onSubmit = (data: CreateWBSFormValues) => {
    createWBS.mutate(
      {
        parentId: data.parentId || undefined,
        code: data.code,
        name: data.name,
      },
      { onSuccess },
    );
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
      <h2 className="text-lg font-semibold text-secondary-900">
        {parentId ? 'Add Child WBS Node' : 'Add Root WBS Node'}
      </h2>

      {createWBS.error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          Failed to create WBS node. Please check that the code is unique and depth does not exceed 5 levels.
        </div>
      )}

      {parentId && (
        <div className="rounded-md bg-secondary-50 p-3">
          <p className="text-sm text-secondary-600">
            Parent ID: <span className="font-mono">{parentId}</span>
          </p>
        </div>
      )}

      <Input
        label="WBS Code"
        placeholder="e.g. 1.1.1"
        error={errors.code?.message}
        {...register('code')}
      />

      <Input
        label="WBS Name"
        placeholder="e.g. Foundation Works"
        error={errors.name?.message}
        {...register('name')}
      />

      <div className="flex justify-end gap-3 pt-4">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={createWBS.isPending}>
          Create WBS
        </Button>
      </div>
    </form>
  );
}
