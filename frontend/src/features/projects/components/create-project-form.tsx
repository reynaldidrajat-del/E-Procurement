import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useQueryClient } from '@tanstack/react-query';
import { Button, Input, Select } from '@/components/ui';
import { createProjectSchema, type CreateProjectFormValues } from '../schemas/project-schema';
import { useCreateProject } from '../hooks/use-projects';
import { createProjectBudget } from '../services/project-budget-api';
import type { Project } from '../types';

interface CreateProjectFormProps {
  onSuccess: (project: Project) => void;
  onCancel: () => void;
}

const CURRENCY_OPTIONS = [
  { value: 'IDR', label: 'IDR - Indonesian Rupiah' },
  { value: 'USD', label: 'USD - US Dollar' },
];

function formatIDR(value: number): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(value);
}

export function CreateProjectForm({ onSuccess, onCancel }: CreateProjectFormProps) {
  const createProject = useCreateProject();
  const queryClient = useQueryClient();
  const [formError, setFormError] = useState('');
  const [isCreatingBudget, setIsCreatingBudget] = useState(false);

  const {
    register,
    handleSubmit,
    watch,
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
      initialBudgetAmount: undefined,
      budgetCurrency: 'IDR',
    },
  });

  const watchedBudgetAmount = watch('initialBudgetAmount');
  const watchedBudgetCurrency = watch('budgetCurrency');
  const isSubmitting = createProject.isPending || isCreatingBudget;

  const onSubmit = async (data: CreateProjectFormValues) => {
    setFormError('');
    setIsCreatingBudget(true);

    let createdProject: Project;
    try {
      createdProject = await createProject.mutateAsync({
        projectCode: data.projectCode,
        name: data.name,
        location: data.location || undefined,
        startDate: data.startDate || undefined,
        endDate: data.endDate || undefined,
        status: data.status,
      });
    } catch {
      setFormError('Failed to create project. Please check the values and try again.');
      setIsCreatingBudget(false);
      return;
    }

    try {
      if (data.initialBudgetAmount !== undefined) {
        await createProjectBudget(createdProject.id, {
          totalAmount: data.initialBudgetAmount,
          currency: data.budgetCurrency,
        });
        void queryClient.invalidateQueries({ queryKey: ['project-budget', createdProject.id] });
        void queryClient.invalidateQueries({ queryKey: ['project-budget-overview'] });
      }
    } catch {
      void queryClient.invalidateQueries({ queryKey: ['project-budget-overview'] });
    } finally {
      setIsCreatingBudget(false);
    }

    onSuccess(createdProject);
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
      <h2 className="text-lg font-semibold text-secondary-900">Create Project</h2>
      <input type="hidden" {...register('status')} />

      {(formError || createProject.error) && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          {formError || 'Failed to create project. Please try again.'}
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

      <div className="rounded-md border border-secondary-200 p-4">
        <h3 className="text-sm font-semibold text-secondary-900">Project Budget</h3>
        <div className="mt-4 grid grid-cols-1 gap-4 md:grid-cols-[minmax(0,1fr)_14rem]">
          <Input
            label="Initial Budget Amount"
            type="number"
            min="1"
            step="0.01"
            placeholder="e.g. 100000000"
            error={errors.initialBudgetAmount?.message}
            helperText={
              watchedBudgetAmount && watchedBudgetAmount > 0 && watchedBudgetCurrency === 'IDR'
                ? formatIDR(watchedBudgetAmount)
                : undefined
            }
            {...register('initialBudgetAmount', {
              setValueAs: (value) => value === '' ? undefined : Number(value),
            })}
          />
          <Select
            label="Budget Currency"
            options={CURRENCY_OPTIONS}
            error={errors.budgetCurrency?.message}
            {...register('budgetCurrency')}
          />
        </div>
      </div>

      <div className="flex justify-end gap-3 pt-4">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={isSubmitting}>
          Create Project
        </Button>
      </div>
    </form>
  );
}
