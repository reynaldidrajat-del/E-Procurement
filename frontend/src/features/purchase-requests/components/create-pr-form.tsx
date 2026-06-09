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
import { PRBOQSelector, type PRBOQSelection } from '@/features/projects/components/pr-boq-selector';
import { useBOQAvailableForPR } from '@/features/projects/hooks/use-boq-lines';
import type { WBSNode } from '@/features/projects/types';
import { getApiErrorMessage } from '@/lib/api';
import { LineItemForm } from './line-item-form';
import type { PRAddendumRequest, PRAddendumType } from '../types';

interface CreatePRFormProps {
  onSuccess: (prId: string) => void;
  onCancel: () => void;
}

interface AddendumDraft {
  id: string;
  type: PRAddendumType;
  wbsId: string;
  boqLineId: string;
  itemDescription: string;
  originalQuantity: string;
  adjustedQuantity: string;
  originalUnitPrice: string;
  adjustedUnitPrice: string;
  reason: string;
}

const currencyFormatter = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
});

function formatCurrency(value: number): string {
  return currencyFormatter.format(value);
}

function createAddendumDraft(type: PRAddendumType, wbsId = ''): AddendumDraft {
  const id =
    typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function'
      ? crypto.randomUUID()
      : `addendum-${Date.now()}-${Math.random().toString(16).slice(2)}`;

  return {
    id,
    type,
    wbsId,
    boqLineId: '',
    itemDescription: '',
    originalQuantity: '',
    adjustedQuantity: '',
    originalUnitPrice: '',
    adjustedUnitPrice: '',
    reason: '',
  };
}

function toOptionalNumber(value: string): number | undefined {
  if (value.trim() === '') {
    return undefined;
  }
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : undefined;
}

function toRequiredNumber(value: string): number {
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : 0;
}

function flattenWBSTree(nodes: WBSNode[]): WBSNode[] {
  return nodes.flatMap((node) => [
    node,
    ...flattenWBSTree(node.children ?? []),
  ]);
}

interface AddendumLineEditorProps {
  item: AddendumDraft;
  index: number;
  projectId: string;
  wbsOptions: Array<{ value: string; label: string }>;
  onUpdate: (id: string, updates: Partial<AddendumDraft>) => void;
  onRemove: (id: string) => void;
}

function AddendumLineEditor({
  item,
  index,
  projectId,
  wbsOptions,
  onUpdate,
  onRemove,
}: AddendumLineEditorProps) {
  const { data: availableBOQLines = [], isLoading } = useBOQAvailableForPR(projectId, item.wbsId);
  const inputIdPrefix = `addendum-${item.id}`;
  const adjustedQuantity = toRequiredNumber(item.adjustedQuantity);
  const adjustedUnitPrice = toRequiredNumber(item.adjustedUnitPrice);
  const lineValue = adjustedQuantity * adjustedUnitPrice;
  const signedValue = item.type === 'reduction' ? -lineValue : lineValue;

  const handleBOQLineChange = (boqLineId: string) => {
    if (!boqLineId) {
      onUpdate(item.id, { boqLineId: '' });
      return;
    }

    const line = availableBOQLines.find((candidate) => candidate.id === boqLineId);
    if (!line) {
      onUpdate(item.id, { boqLineId });
      return;
    }

    onUpdate(item.id, {
      boqLineId,
      itemDescription: line.itemDescription,
      originalQuantity: String(line.remainingQuantity),
      originalUnitPrice: String(line.unitPrice),
      adjustedUnitPrice: item.adjustedUnitPrice || String(line.unitPrice),
    });
  };

  return (
    <div className="rounded-md border border-secondary-200 p-4">
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div className="text-sm font-semibold text-secondary-900">
          Addendum Line {index + 1}
        </div>
        <Button type="button" variant="ghost" size="sm" onClick={() => onRemove(item.id)}>
          Remove
        </Button>
      </div>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-4">
        <Select
          id={`${inputIdPrefix}-type`}
          label="Type"
          value={item.type}
          options={[
            { value: 'addition', label: 'Addition' },
            { value: 'reduction', label: 'Reduction' },
          ]}
          onChange={(event) => onUpdate(item.id, { type: event.target.value as PRAddendumType })}
        />
        <Select
          id={`${inputIdPrefix}-reference-wbs`}
          label="Reference WBS"
          value={item.wbsId}
          options={[{ value: '', label: 'No BOQ reference' }, ...wbsOptions]}
          onChange={(event) =>
            onUpdate(item.id, {
              wbsId: event.target.value,
              boqLineId: '',
              originalQuantity: '',
              originalUnitPrice: '',
            })
          }
        />
        <div className="lg:col-span-2">
          <Select
            id={`${inputIdPrefix}-reference-boq-line`}
            label="Reference BOQ Line"
            value={item.boqLineId}
            disabled={!item.wbsId || isLoading}
            options={[
              {
                value: '',
                label: item.wbsId ? 'Manual addendum item' : 'Select WBS first',
              },
              ...availableBOQLines.map((line) => ({
                value: line.id,
                label: `${line.itemDescription} - ${line.remainingQuantity} ${line.unit} available`,
              })),
            ]}
            helperText={item.boqLineId ? 'Original quantity and unit price are copied from BOQ availability.' : undefined}
            onChange={(event) => handleBOQLineChange(event.target.value)}
          />
        </div>
        <div className="lg:col-span-4">
          <Input
            id={`${inputIdPrefix}-item-description`}
            label="Item Description"
            value={item.itemDescription}
            onChange={(event) => onUpdate(item.id, { itemDescription: event.target.value })}
          />
        </div>
        <Input
          id={`${inputIdPrefix}-original-quantity`}
          label="Original Quantity"
          type="number"
          min="0"
          step="0.0001"
          value={item.originalQuantity}
          onChange={(event) => onUpdate(item.id, { originalQuantity: event.target.value })}
        />
        <Input
          id={`${inputIdPrefix}-original-unit-price`}
          label="Original Unit Price"
          type="number"
          min="0"
          step="0.01"
          value={item.originalUnitPrice}
          onChange={(event) => onUpdate(item.id, { originalUnitPrice: event.target.value })}
        />
        <Input
          id={`${inputIdPrefix}-adjusted-quantity`}
          label="Adjusted Quantity"
          type="number"
          min="0.0001"
          step="0.0001"
          value={item.adjustedQuantity}
          onChange={(event) => onUpdate(item.id, { adjustedQuantity: event.target.value })}
        />
        <Input
          id={`${inputIdPrefix}-adjusted-unit-price`}
          label="Adjusted Unit Price"
          type="number"
          min="0.01"
          step="0.01"
          value={item.adjustedUnitPrice}
          onChange={(event) => onUpdate(item.id, { adjustedUnitPrice: event.target.value })}
          helperText={lineValue > 0 ? formatCurrency(signedValue) : undefined}
        />
      </div>

      <div className="mt-4">
        <label
          htmlFor={`${inputIdPrefix}-reason`}
          className="mb-1 block text-sm font-medium text-secondary-700"
        >
          Reason
        </label>
        <textarea
          id={`${inputIdPrefix}-reason`}
          className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
          rows={3}
          value={item.reason}
          onChange={(event) => onUpdate(item.id, { reason: event.target.value })}
        />
      </div>
    </div>
  );
}

export function CreatePRForm({ onSuccess, onCancel }: CreatePRFormProps) {
  const [createdPrId, setCreatedPrId] = useState<string | undefined>(undefined);
  const [boqSelectionWbsId, setBOQSelectionWbsId] = useState('');
  const [boqSelectionsByWbs, setBOQSelectionsByWbs] = useState<Record<string, PRBOQSelection[]>>({});
  const [addendumItems, setAddendumItems] = useState<AddendumDraft[]>([]);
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

  const wbsOptions = flattenWBSTree(wbsTree ?? [])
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

  const resetBOQSelections = () => {
    setBOQSelectionWbsId('');
    setBOQSelectionsByWbs({});
  };

  const resetAddendums = () => {
    setAddendumItems([]);
  };

  const updateAddendum = (id: string, updates: Partial<AddendumDraft>) => {
    setAddendumItems((current) =>
      current.map((item) => (item.id === id ? { ...item, ...updates } : item)),
    );
  };

  const removeAddendum = (id: string) => {
    setAddendumItems((current) => current.filter((item) => item.id !== id));
  };

  const normalizedAddendumItems: PRAddendumRequest[] = addendumItems
    .filter((item) => {
      return (
        item.itemDescription.trim() !== '' ||
        item.reason.trim() !== '' ||
        item.adjustedQuantity.trim() !== '' ||
        item.adjustedUnitPrice.trim() !== ''
      );
    })
    .map((item) => ({
      type: item.type,
      boqLineId: item.boqLineId || undefined,
      itemDescription: item.itemDescription.trim(),
      originalQuantity: toOptionalNumber(item.originalQuantity),
      adjustedQuantity: toRequiredNumber(item.adjustedQuantity),
      originalUnitPrice: toOptionalNumber(item.originalUnitPrice),
      adjustedUnitPrice: toRequiredNumber(item.adjustedUnitPrice),
      reason: item.reason.trim(),
    }));

  const addendumTotal = normalizedAddendumItems.reduce((sum, item) => {
    const value = item.adjustedQuantity * item.adjustedUnitPrice;
    return item.type === 'reduction' ? sum - value : sum + value;
  }, 0);

  const boqSelections = Object.values(boqSelectionsByWbs).flat();
  const boqTotal = boqSelections.reduce((sum, selection) => sum + selection.totalPrice, 0);
  const activeBOQWbsId = boqSelectionWbsId || selectedWbsId;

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
        wbsItems: boqSelections.map((selection) => ({
          wbsId: selection.wbsId,
          boqLineId: selection.boqLineId,
          quantity: selection.quantity,
        })),
        addendumItems: normalizedAddendumItems,
      },
      {
        onSuccess: (pr) => setCreatedPrId(pr.id),
      },
    );
  };

  if (createdPrId) {
    const lineItems = createdLineItems ?? [];
    const createdBOQLines = createdPR?.boqLines ?? [];
    const createdAddendumLines = createdPR?.addendumLines ?? [];
    const canRequestApproval =
      lineItems.length > 0 || createdBOQLines.length > 0 || createdAddendumLines.length > 0;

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

        {createdBOQLines.length > 0 && (
          <DocumentSection
            title="BOQ Selections"
            description="Selected BOQ quantities are linked to this draft and count toward approval budget validation."
          >
            <div className="rounded-md border border-secondary-200 bg-secondary-50 p-4 text-sm text-secondary-700">
              {createdBOQLines.length} BOQ line{createdBOQLines.length !== 1 ? 's' : ''} selected,
              total {formatCurrency(createdBOQLines.reduce((sum, line) => sum + line.total, 0))}.
            </div>
          </DocumentSection>
        )}

        {createdAddendumLines.length > 0 && (
          <DocumentSection
            title="PR Addendum"
            description="Addendum additions and reductions are stored with this draft and included in estimated value."
          >
            <div className="rounded-md border border-secondary-200 bg-secondary-50 p-4 text-sm text-secondary-700">
              {createdAddendumLines.length} addendum line{createdAddendumLines.length !== 1 ? 's' : ''},
              net impact {formatCurrency(createdAddendumLines.reduce((sum, line) => sum + line.adjustedValue, 0))}.
            </div>
          </DocumentSection>
        )}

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
              resetBOQSelections();
              resetAddendums();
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
              resetBOQSelections();
              setBOQSelectionWbsId(event.target.value);
              resetAddendums();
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

      {selectedProjectId && selectedWbsId && (
        <DocumentSection
          title="BOQ Selections"
          description="Select available BOQ quantities when the request is sourced from project BOQ."
        >
          <div className="mb-4 max-w-xl">
            <Select
              label="BOQ WBS"
              value={activeBOQWbsId}
              options={wbsOptions.map((wbs) => ({
                value: wbs.value,
                label: wbs.label,
              }))}
              onChange={(event) => setBOQSelectionWbsId(event.target.value)}
            />
          </div>

          {activeBOQWbsId && (
            <PRBOQSelector
              projectId={selectedProjectId}
              wbsId={activeBOQWbsId}
              onSelectionChange={(selections) => {
                setBOQSelectionsByWbs((current) => {
                  const next = { ...current };
                  if (selections.length === 0) {
                    delete next[activeBOQWbsId];
                  } else {
                    next[activeBOQWbsId] = selections;
                  }
                  return next;
                });
              }}
            />
          )}

          {boqTotal > 0 && (
            <div className="mt-3 rounded-md border border-primary-200 bg-primary-50 px-4 py-3 text-sm text-primary-800">
              {boqSelections.length} BOQ item{boqSelections.length !== 1 ? 's' : ''} selected for{' '}
              {formatCurrency(boqTotal)} across {Object.keys(boqSelectionsByWbs).length} WBS.
            </div>
          )}
        </DocumentSection>
      )}

      <DocumentSection
        title="PR Addendum"
        description="Record material or cost additions and reductions that adjust the PR before approval."
      >
        <div className="mb-4 flex flex-wrap gap-2">
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() =>
              setAddendumItems((current) => [
                ...current,
                createAddendumDraft('addition', activeBOQWbsId),
              ])
            }
          >
            Add Addition
          </Button>
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() =>
              setAddendumItems((current) => [
                ...current,
                createAddendumDraft('reduction', activeBOQWbsId),
              ])
            }
          >
            Add Reduction
          </Button>
        </div>

        {addendumItems.length === 0 ? (
          <div className="rounded-md border border-dashed border-secondary-300 bg-secondary-50 p-4 text-sm text-secondary-600">
            No addendum lines for this PR.
          </div>
        ) : (
          <div className="space-y-4">
            {addendumItems.map((item, index) => (
              <AddendumLineEditor
                key={item.id}
                item={item}
                index={index}
                projectId={selectedProjectId}
                wbsOptions={wbsOptions}
                onUpdate={updateAddendum}
                onRemove={removeAddendum}
              />
            ))}

            <div className="rounded-md border border-primary-200 bg-primary-50 px-4 py-3 text-sm text-primary-800">
              Net addendum impact: {formatCurrency(addendumTotal)}
            </div>
          </div>
        )}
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
