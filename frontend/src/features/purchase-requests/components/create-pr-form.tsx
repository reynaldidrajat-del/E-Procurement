import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Select } from '@/components/ui';
import { DocumentSection, WorkflowStageBar } from '@/components/shared/operational-layout';
import {
  createPRSchema,
  priorityOptions,
  type CreatePRFormValues,
} from '../schemas/purchase-request-schema';
import {
  useCreatePR,
  usePRLineItems,
  usePurchaseRequest,
  useSubmitPR,
} from '../hooks/use-purchase-requests';
import { useProjects } from '@/features/projects/hooks/use-projects';
import { useWBSTree } from '@/features/projects/hooks/use-wbs';
import { useCostCodes } from '@/features/projects/hooks/use-cost-codes';
import { useBudgetSummary } from '@/features/projects/hooks/use-budgets';
import { getApiErrorMessage } from '@/lib/api';
import { LineItemForm } from './line-item-form';

interface CreatePRFormProps {
  onSuccess: (prId: string) => void;
  onCancel: () => void;
}

export function CreatePRForm({ onSuccess, onCancel }: CreatePRFormProps) {
  const [createdPrId, setCreatedPrId] = useState<string | undefined>(undefined);
  const createPR = useCreatePR();
  const { data: projectsData } = useProjects({ pageSize: 100 });
  const { data: createdPR } = usePurchaseRequest(createdPrId ?? '');
  const { data: createdLineItems, isLoading: isCreatedLineItemsLoading } = usePRLineItems(createdPrId ?? '');
  const submitCreatedPR = useSubmitPR(createdPrId ?? '');

  const {
    register,
    handleSubmit,
    watch,
    setValue,
    formState: { errors },
  } = useForm<CreatePRFormValues>({
    resolver: zodResolver(createPRSchema),
    defaultValues: {
      projectId: '',
      wbsId: '',
      costCodeId: '',
      title: '',
      description: '',
      priority: 'normal',
      requiredDate: '',
    },
  });

  const selectedProjectId = watch('projectId');
  const selectedWbsId = watch('wbsId');
  const { data: wbsTree } = useWBSTree(selectedProjectId);
  const { data: costCodes } = useCostCodes(selectedProjectId);
  const { data: budgetSummary } = useBudgetSummary(selectedProjectId);

  const projectOptions = (projectsData?.data ?? [])
    .filter((p) => p.status === 'active')
    .map((p) => ({
      value: p.id,
      label: `${p.projectCode} - ${p.name}`,
    }));

  const budgetLines = budgetSummary?.lines ?? [];
  const budgetWbsIds = new Set(budgetLines.map((line) => line.wbsId));
  const budgetCostCodeIds = new Set(
    budgetLines
      .filter((line) => !selectedWbsId || line.wbsId === selectedWbsId)
      .map((line) => line.costCodeId),
  );

  const wbsOptions = (wbsTree ?? [])
    .filter((w) => budgetWbsIds.has(w.id))
    .map((w) => ({
      value: w.id,
      label: `${w.code} - ${w.name}`,
    }));

  const costCodeOptions = (costCodes ?? [])
    .filter((c) => budgetCostCodeIds.has(c.id))
    .map((c) => ({
      value: c.id,
      label: `${c.code} - ${c.name} (${c.category})`,
    }));

  const hasBudgetLines = budgetLines.length > 0;

  const projectField = register('projectId');
  const wbsField = register('wbsId');
  const costCodeField = register('costCodeId');

  const onSubmit = (data: CreatePRFormValues) => {
    createPR.mutate(
      {
        projectId: data.projectId,
        wbsId: data.wbsId,
        costCodeId: data.costCodeId,
        title: data.title,
        description: data.description,
        priority: data.priority,
        requiredDate: data.requiredDate,
      },
      {
        onSuccess: (pr) => setCreatedPrId(pr.id),
      },
    );
  };

  if (createdPrId) {
    const lineItems = createdLineItems ?? [];
    const canRequestApproval = lineItems.length > 0;

    return (
      <div className="space-y-5">
        <div>
          <p className="text-xs font-semibold uppercase tracking-normal text-primary-700">
            Purchase / Goods Order
          </p>
          <h2 className="mt-1 text-xl font-semibold text-secondary-950">
            {createdPR?.prNumber ?? 'Draft PR saved'}
          </h2>
          <p className="mt-1 text-sm text-secondary-600">
            Draft request is ready for product lines and approval routing.
          </p>
        </div>

        <WorkflowStageBar
          current="lines"
          stages={[
            { label: 'Draft', value: 'draft' },
            { label: 'Add Lines', value: 'lines' },
            { label: 'Approval', value: 'approval' },
            { label: 'RFQ', value: 'rfq' },
            { label: 'PO', value: 'po' },
          ]}
        />

        <DocumentSection
          title="Request Header"
          description="Header sudah dibuat dan siap dilengkapi dengan product/request lines."
        >
          <dl className="grid grid-cols-2 gap-x-4 gap-y-2 text-sm">
            <dt className="text-secondary-600">PR Number</dt>
            <dd className="font-mono font-medium">{createdPR?.prNumber ?? '-'}</dd>
            <dt className="text-secondary-600">Title</dt>
            <dd className="font-medium">{createdPR?.title ?? '-'}</dd>
            <dt className="text-secondary-600">Status</dt>
            <dd className="capitalize">{createdPR?.status ?? 'draft'}</dd>
            <dt className="text-secondary-600">Priority</dt>
            <dd className="capitalize">{createdPR?.priority ?? '-'}</dd>
          </dl>
        </DocumentSection>

        <DocumentSection
          title="Product Lines"
          description="Use Add a Line to enter requested products or services."
        >
          {isCreatedLineItemsLoading ? (
            <div className="flex justify-center py-4">
              <div className="h-5 w-5 animate-spin rounded-full border-2 border-primary-600 border-t-transparent" />
            </div>
          ) : (
            <LineItemForm
              prId={createdPrId}
              existingItems={lineItems}
              isEditable
            />
          )}
        </DocumentSection>

        {submitCreatedPR.isError && (
          <div className="rounded-md border border-red-200 bg-red-50 p-3 text-sm text-red-700">
            Approval request failed. Add at least one line and confirm budget availability.
          </div>
        )}

        <div className="flex flex-wrap justify-end gap-3 pt-2">
          <Button type="button" variant="outline" onClick={() => onSuccess(createdPrId)}>
            Open PR Detail
          </Button>
          <Button
            type="button"
            disabled={!canRequestApproval}
            isLoading={submitCreatedPR.isPending}
            onClick={() => {
              submitCreatedPR.mutate(undefined, {
                onSuccess: () => onSuccess(createdPrId),
              });
            }}
            className="bg-amber-500 text-slate-950 hover:bg-amber-400 focus:ring-amber-500"
          >
            Request for Approval
          </Button>
        </div>
      </div>
    );
  }

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-5" noValidate>
      <div>
        <p className="text-xs font-semibold uppercase tracking-normal text-primary-700">
          Purchase / Goods Order
        </p>
        <h2 className="mt-1 text-xl font-semibold text-secondary-950">
          New Purchase Request
        </h2>
        <p className="mt-1 text-sm text-secondary-600">
          Save the request header first. Product lines are added on the draft PR before requesting approval.
        </p>
      </div>

      <WorkflowStageBar
        current="draft"
        stages={[
          { label: 'Draft', value: 'draft' },
          { label: 'Add Lines', value: 'lines' },
          { label: 'Approval', value: 'approval' },
          { label: 'RFQ', value: 'rfq' },
          { label: 'PO', value: 'po' },
        ]}
      />

      {createPR.error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          {getApiErrorMessage(createPR.error, 'Failed to create purchase request. Please try again.')}
        </div>
      )}

      <DocumentSection
        title="Request Header"
        description="Project, WBS, and cost code are used for budget validation and downstream RFQ/PO control."
      >
        <div className="grid grid-cols-1 gap-4 lg:grid-cols-3">
          <Select
            label="Project"
            options={[{ value: '', label: 'Select a project...' }, ...projectOptions]}
            error={errors.projectId?.message}
            {...projectField}
            onChange={(event) => {
              void projectField.onChange(event);
              setValue('wbsId', '', { shouldDirty: true, shouldValidate: true });
              setValue('costCodeId', '', { shouldDirty: true, shouldValidate: true });
            }}
          />

          <Select
            label="WBS"
            options={[
              {
                value: '',
                label: selectedProjectId && !hasBudgetLines
                  ? 'No budgeted WBS available'
                  : 'Select WBS...',
              },
              ...wbsOptions,
            ]}
            error={errors.wbsId?.message}
            disabled={!selectedProjectId || !hasBudgetLines}
            {...wbsField}
            onChange={(event) => {
              void wbsField.onChange(event);
              setValue('costCodeId', '', { shouldDirty: true, shouldValidate: true });
            }}
          />

          <Select
            label="Cost Code"
            options={[
              {
                value: '',
                label: selectedWbsId && costCodeOptions.length === 0
                  ? 'No budgeted cost code available'
                  : 'Select cost code...',
              },
              ...costCodeOptions,
            ]}
            error={errors.costCodeId?.message}
            disabled={!selectedProjectId || !selectedWbsId || costCodeOptions.length === 0}
            {...costCodeField}
          />
        </div>

        <div className="mt-4 grid grid-cols-1 gap-4 lg:grid-cols-3">
          <div className="lg:col-span-2">
            <Input
              label="Title"
              placeholder="Enter PR title..."
              error={errors.title?.message}
              {...register('title')}
            />
          </div>

          <Input
            label="Required Date"
            type="date"
            error={errors.requiredDate?.message}
            {...register('requiredDate')}
          />
        </div>

        <div className="mt-4">
          <label className="mb-1 block text-sm font-medium text-secondary-700">
            Description
          </label>
          <textarea
            className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
            rows={3}
            placeholder="Enter request purpose, delivery need, or requester notes..."
            {...register('description')}
          />
          {errors.description && (
            <p className="mt-1 text-sm text-red-600">{errors.description.message}</p>
          )}
        </div>
      </DocumentSection>

      <DocumentSection
        title="Commercial Control"
        description="Priority is used for approval and procurement queue visibility."
      >
        <Select
          label="Priority"
          options={priorityOptions.map((o) => ({ value: o.value, label: o.label }))}
          error={errors.priority?.message}
          {...register('priority')}
        />
      </DocumentSection>

      <DocumentSection
        title="Product Lines"
        description="After saving the draft, open the PR and use Add a Line to enter products or services."
      >
        <div className="rounded-md border border-dashed border-secondary-300 bg-secondary-50 p-4 text-sm text-secondary-600">
          Save the draft first to enable Add a Line and approval controls.
        </div>
      </DocumentSection>

      <div className="flex justify-end gap-3 pt-4">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={createPR.isPending}>
          Save Draft PR
        </Button>
      </div>
    </form>
  );
}
