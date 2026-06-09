import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Select } from '@/components/ui';
import { editProjectSchema, type EditProjectFormValues } from '../schemas/project-schema';
import { useUpdateProject } from '../hooks/use-projects';
import { useProjectBudget } from '../hooks/use-project-budget';
import type { Project } from '../types';

interface EditProjectFormProps {
  project: Project;
  onSuccess: () => void;
  onCancel: () => void;
}

export function EditProjectForm({ project, onSuccess, onCancel }: EditProjectFormProps) {
  const updateProject = useUpdateProject(project.id);
  const { data: projectBudget, isLoading: isBudgetLoading } = useProjectBudget(project.id);

  const {
    register,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<EditProjectFormValues>({
    resolver: zodResolver(editProjectSchema),
    defaultValues: {
      name: project.name,
      location: project.location ?? '',
      startDate: project.startDate ?? '',
      endDate: project.endDate ?? '',
      status: project.status,
    },
  });

  const budgetReadyForActivation =
    projectBudget?.status === 'active' || projectBudget?.status === 'revised';
  const canSelectActive = project.status === 'active' || isBudgetLoading || budgetReadyForActivation;

  const onSubmit = (data: EditProjectFormValues) => {
    if (data.status === 'active' && project.status !== 'active' && !budgetReadyForActivation) {
      setError('status', {
        type: 'manual',
        message: 'Create and activate project budget before setting project Active.',
      });
      return;
    }

    updateProject.mutate(
      {
        name: data.name,
        location: data.location || undefined,
        startDate: data.startDate || undefined,
        endDate: data.endDate || undefined,
        status: data.status,
      },
      { onSuccess },
    );
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
      <h2 className="text-lg font-semibold text-secondary-900">Edit Project</h2>

      {updateProject.error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          Failed to update project. Please try again.
        </div>
      )}

      <div className="rounded-md bg-secondary-50 p-3">
        <p className="text-sm text-secondary-600">
          Project Code: <span className="font-mono font-medium">{project.projectCode}</span>
        </p>
      </div>

      <Input
        label="Project Name"
        error={errors.name?.message}
        {...register('name')}
      />

      <Input
        label="Location"
        error={errors.location?.message}
        {...register('location')}
      />

      <div className="grid grid-cols-2 gap-4">
        <Input
          label="Start Date"
          type="date"
          error={errors.startDate?.message}
          {...register('startDate')}
        />
        <Input
          label="End Date"
          type="date"
          error={errors.endDate?.message}
          {...register('endDate')}
        />
      </div>

      <Select
        label="Status"
        options={[
          { value: 'draft', label: 'Draft' },
          {
            value: 'active',
            label: canSelectActive ? 'Active' : 'Active - activate budget first',
            disabled: !canSelectActive,
          },
          { value: 'on_hold', label: 'On Hold' },
          { value: 'completed', label: 'Completed' },
          { value: 'cancelled', label: 'Cancelled' },
        ]}
        error={errors.status?.message}
        helperText={
          project.status !== 'active' && !budgetReadyForActivation
            ? 'Active status requires an active or revised project budget.'
            : undefined
        }
        {...register('status')}
      />

      <div className="flex justify-end gap-3 pt-4">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={updateProject.isPending}>
          Save Changes
        </Button>
      </div>
    </form>
  );
}
