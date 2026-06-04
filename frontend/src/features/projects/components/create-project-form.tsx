import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Select } from '@/components/ui';
import { createProjectSchema, type CreateProjectFormValues } from '../schemas/project-schema';
import { useCreateProject } from '../hooks/use-projects';

interface CreateProjectFormProps {
  onSuccess: () => void;
  onCancel: () => void;
}

export function CreateProjectForm({ onSuccess, onCancel }: CreateProjectFormProps) {
  const createProject = useCreateProject();

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<CreateProjectFormValues>({
    resolver: zodResolver(createProjectSchema),
    defaultValues: {
      projectCode: '',
      name: '',
      location: '',
      startDate: '',
      endDate: '',
      status: 'draft',
    },
  });

  const onSubmit = (data: CreateProjectFormValues) => {
    createProject.mutate(
      {
        projectCode: data.projectCode,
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
      <h2 className="text-lg font-semibold text-secondary-900">Create Project</h2>

      {createProject.error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          Failed to create project. Please try again.
        </div>
      )}

      <div className="grid grid-cols-2 gap-4">
        <Input
          label="Project Code"
          placeholder="e.g. PRJ001"
          error={errors.projectCode?.message}
          {...register('projectCode')}
        />
        <Input
          label="Project Name"
          error={errors.name?.message}
          {...register('name')}
        />
      </div>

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
          { value: 'active', label: 'Active' },
          { value: 'on_hold', label: 'On Hold' },
          { value: 'completed', label: 'Completed' },
          { value: 'cancelled', label: 'Cancelled' },
        ]}
        error={errors.status?.message}
        {...register('status')}
      />

      <div className="flex justify-end gap-3 pt-4">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={createProject.isPending}>
          Create Project
        </Button>
      </div>
    </form>
  );
}
