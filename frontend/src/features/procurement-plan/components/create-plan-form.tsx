import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Select } from '@/components/ui';
import { createPlanSchema, type CreatePlanFormValues } from '../schemas/procurement-plan-schema';
import { useCreatePlan } from '../hooks/use-procurement-plans';
import { useProjects } from '@/features/projects/hooks/use-projects';

interface CreatePlanFormProps {
  onSuccess: () => void;
  onCancel: () => void;
}

export function CreatePlanForm({ onSuccess, onCancel }: CreatePlanFormProps) {
  const createPlan = useCreatePlan();
  const { data: projectsData } = useProjects({ pageSize: 100 });

  const {
    register,
    handleSubmit,
    watch,
    formState: { errors },
  } = useForm<CreatePlanFormValues>({
    resolver: zodResolver(createPlanSchema),
    defaultValues: {
      projectId: '',
      planName: '',
      fiscalYear: new Date().getFullYear(),
    },
  });
  const selectedProjectId = watch('projectId');

  const projectOptions = (projectsData?.data ?? [])
    .filter((p) => p.status === 'active')
    .map((p) => ({
      value: p.id,
      label: `${p.projectCode} - ${p.name}`,
    }));

  const onSubmit = (data: CreatePlanFormValues) => {
    createPlan.mutate(
      {
        projectId: data.projectId,
        planName: data.planName,
        fiscalYear: data.fiscalYear,
      },
      { onSuccess },
    );
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
      <h2 className="text-lg font-semibold text-secondary-900">Create Procurement Plan</h2>

      {createPlan.error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          Failed to create procurement plan. Please try again.
        </div>
      )}

      <Select
        label="Project"
        options={[{ value: '', label: 'Select a project...' }, ...projectOptions]}
        error={errors.projectId?.message}
        {...register('projectId')}
      />

      <Input
        label="Plan Name"
        placeholder={selectedProjectId ? 'e.g. Annual Procurement Plan 2026' : 'Select a project first'}
        error={errors.planName?.message}
        disabled={!selectedProjectId}
        {...register('planName')}
      />

      <Input
        label="Fiscal Year"
        type="number"
        min={2000}
        max={2100}
        error={errors.fiscalYear?.message}
        disabled={!selectedProjectId}
        {...register('fiscalYear', { valueAsNumber: true })}
      />

      <div className="flex justify-end gap-3 pt-4">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={createPlan.isPending}>
          Create Plan
        </Button>
      </div>
    </form>
  );
}
