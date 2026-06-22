import { useEffect, useMemo, useRef } from 'react';
import { useForm, useWatch } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Select } from '@/components/ui';
import {
  packageSchema,
  type PackageFormValues,
  procurementRouteOptions,
  riskLevelOptions,
} from '../schemas/procurement-plan-schema';
import { useAddPackage, useProcurementPlan, useUpdatePackage } from '../hooks/use-procurement-plans';
import { useWBSTree } from '@/features/projects/hooks/use-wbs';
import { useCostCodes } from '@/features/projects/hooks/use-cost-codes';
import { useProject } from '@/features/projects/hooks/use-projects';
import { useWBSAllocations } from '@/features/projects/hooks/use-wbs-allocations';
import type { WBSNode } from '@/features/projects/types';
import type { ProcurementPackage, ProcurementRoute, RiskLevel } from '../types';

interface PackageFormProps {
  planId: string;
  existingPackage?: ProcurementPackage | undefined;
  isBaseLocked?: boolean | undefined;
  onSuccess: () => void;
  onCancel: () => void;
}

const rfqLevelOptions = [
  { value: '0', label: 'L0 - Feasibility' },
  { value: '1', label: 'L1 - Concept' },
  { value: '2', label: 'L2 - Developed Design' },
  { value: '3', label: 'L3 - Technical Design' },
  { value: '4', label: 'L4 - Construction' },
  { value: '5', label: 'L5 - Close-out' },
];

const DAY_IN_MS = 86_400_000;

function flattenWBSNodes(nodes: WBSNode[]): WBSNode[] {
  return nodes.flatMap((node) => [
    node,
    ...flattenWBSNodes(node.children ?? []),
  ]);
}

function inferRiskLevel(estimatedBudget: number): RiskLevel {
  if (estimatedBudget > 1_000_000_000) return 'high';
  if (estimatedBudget > 100_000_000) return 'medium';
  return 'low';
}

function inferProcurementRoute(estimatedBudget: number, riskLevel: RiskLevel): ProcurementRoute {
  if (estimatedBudget > 1_000_000_000 || riskLevel === 'high' || riskLevel === 'restricted') {
    return 'formal_tender';
  }
  if (estimatedBudget > 100_000_000 || riskLevel === 'medium') {
    return 'competitive_rfq';
  }
  return 'simple_rfq';
}

function clampRFQLevel(level: number | undefined): number {
  if (level === undefined || Number.isNaN(level)) return 0;
  return Math.min(Math.max(Math.trunc(level), 0), 5);
}

function toDateInputValue(value: string | undefined): string {
  return value ? value.slice(0, 10) : '';
}

function addDays(dateValue: string, days: number): string {
  const date = new Date(`${dateValue}T00:00:00Z`);
  if (Number.isNaN(date.getTime())) return '';

  date.setTime(date.getTime() + days * DAY_IN_MS);
  return date.toISOString().slice(0, 10);
}

function getDefaultPlanDates(startDate: string | undefined, endDate: string | undefined) {
  const plannedRfqDate = toDateInputValue(startDate);
  let plannedPoDate = plannedRfqDate ? addDays(plannedRfqDate, 30) : '';
  let plannedDeliveryDate = toDateInputValue(endDate);

  if (plannedRfqDate && plannedDeliveryDate && plannedPoDate >= plannedDeliveryDate) {
    plannedPoDate = addDays(plannedRfqDate, 1);
  }
  if (plannedPoDate && plannedDeliveryDate && plannedPoDate >= plannedDeliveryDate) {
    plannedDeliveryDate = addDays(plannedPoDate, 1);
  }

  return {
    plannedRfqDate,
    plannedPoDate,
    plannedDeliveryDate,
  };
}

function formatCurrency(value: number): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(value);
}

export function PackageForm({
  planId,
  existingPackage,
  isBaseLocked,
  onSuccess,
  onCancel,
}: PackageFormProps) {
  const addPackage = useAddPackage(planId);
  const updatePackage = useUpdatePackage(planId, existingPackage?.id ?? '');
  const { data: plan } = useProcurementPlan(planId);
  const { data: project } = useProject(plan?.projectId ?? '');
  const { data: wbsTree } = useWBSTree(plan?.projectId ?? '');
  const { data: costCodes } = useCostCodes(plan?.projectId ?? '');
  const { data: wbsAllocations } = useWBSAllocations(plan?.projectId ?? '');
  const isEditing = !!existingPackage;
  const previousWbsIdRef = useRef<string | undefined>(undefined);

  const {
    register,
    handleSubmit,
    control,
    getValues,
    setValue,
    formState: { errors, dirtyFields },
  } = useForm<PackageFormValues>({
    resolver: zodResolver(packageSchema),
    defaultValues: existingPackage
      ? {
          packageName: existingPackage.packageName,
          wbsId: existingPackage.wbsId ?? '',
          costCodeId: existingPackage.costCodeId ?? '',
          estimatedBudget: existingPackage.estimatedBudget,
          procurementRoute: existingPackage.procurementRoute,
          rfqLevel: existingPackage.rfqLevel ?? 0,
          riskLevel: existingPackage.riskLevel,
          plannedRfqDate: existingPackage.plannedRfqDate,
          plannedPoDate: existingPackage.plannedPoDate,
          plannedDeliveryDate: existingPackage.plannedDeliveryDate,
        }
      : {
          packageName: '',
          wbsId: '',
          costCodeId: '',
          estimatedBudget: 0,
          procurementRoute: 'simple_rfq',
          rfqLevel: 0,
          riskLevel: 'low',
          plannedRfqDate: '',
          plannedPoDate: '',
          plannedDeliveryDate: '',
        },
  });

  const selectedWbsId = useWatch({ control, name: 'wbsId' });
  const flatWBSNodes = useMemo(() => flattenWBSNodes(wbsTree ?? []), [wbsTree]);
  const selectedWBS = flatWBSNodes.find((wbs) => wbs.id === selectedWbsId);
  const selectedWbsAllocation = (wbsAllocations ?? []).find(
    (allocation) => allocation.wbsId === selectedWbsId,
  );
  const selectedWbsBudget = selectedWbsAllocation?.allocatedBudget ?? 0;

  useEffect(() => {
    if (isBaseLocked) return;

    if (!dirtyFields.rfqLevel && selectedWBS) {
      setValue('rfqLevel', clampRFQLevel(selectedWBS.level), { shouldValidate: true });
    }
  }, [
    dirtyFields.rfqLevel,
    isBaseLocked,
    selectedWBS,
    setValue,
  ]);

  useEffect(() => {
    if (isBaseLocked) return;

    const previousWbsId = previousWbsIdRef.current;
    const hasTrackedWbs = previousWbsId !== undefined;
    const hasWbsChanged = hasTrackedWbs && previousWbsId !== selectedWbsId;
    previousWbsIdRef.current = selectedWbsId;

    if (!selectedWbsId) {
      if (!isEditing || hasWbsChanged) {
        setValue('estimatedBudget', 0, { shouldValidate: true });
      }
      return;
    }

    const currentEstimatedBudget = getValues('estimatedBudget') ?? 0;
    const shouldSyncBudget = !isEditing || hasWbsChanged || currentEstimatedBudget <= 0;
    if (shouldSyncBudget) {
      setValue('estimatedBudget', selectedWbsBudget, { shouldValidate: true });
    }

    const shouldSyncCommercialDefaults = !isEditing || hasWbsChanged;
    if (selectedWbsBudget > 0 && shouldSyncCommercialDefaults) {
      const riskLevel = inferRiskLevel(selectedWbsBudget);
      if (!dirtyFields.riskLevel) {
        setValue('riskLevel', riskLevel, { shouldValidate: true });
      }
      if (!dirtyFields.procurementRoute) {
        setValue('procurementRoute', inferProcurementRoute(selectedWbsBudget, riskLevel), {
          shouldValidate: true,
        });
      }
    }
  }, [
    dirtyFields.procurementRoute,
    dirtyFields.riskLevel,
    getValues,
    isBaseLocked,
    isEditing,
    selectedWbsBudget,
    selectedWbsId,
    setValue,
  ]);

  useEffect(() => {
    if (isEditing || isBaseLocked || !project) return;

    const defaultDates = getDefaultPlanDates(project.startDate, project.endDate);
    if (!dirtyFields.plannedRfqDate && !getValues('plannedRfqDate') && defaultDates.plannedRfqDate) {
      setValue('plannedRfqDate', defaultDates.plannedRfqDate, { shouldValidate: true });
    }
    if (!dirtyFields.plannedPoDate && !getValues('plannedPoDate') && defaultDates.plannedPoDate) {
      setValue('plannedPoDate', defaultDates.plannedPoDate, { shouldValidate: true });
    }
    if (!dirtyFields.plannedDeliveryDate && !getValues('plannedDeliveryDate') && defaultDates.plannedDeliveryDate) {
      setValue('plannedDeliveryDate', defaultDates.plannedDeliveryDate, { shouldValidate: true });
    }
  }, [
    dirtyFields.plannedDeliveryDate,
    dirtyFields.plannedPoDate,
    dirtyFields.plannedRfqDate,
    getValues,
    isBaseLocked,
    isEditing,
    project,
    setValue,
  ]);

  const onSubmit = (data: PackageFormValues) => {
    const payload = {
      packageName: data.packageName,
      wbsId: data.wbsId,
      costCodeId: data.costCodeId,
      estimatedBudget: data.estimatedBudget,
      procurementRoute: data.procurementRoute,
      rfqLevel: data.rfqLevel,
      riskLevel: data.riskLevel,
      plannedRfqDate: data.plannedRfqDate,
      plannedPoDate: data.plannedPoDate,
      plannedDeliveryDate: data.plannedDeliveryDate,
    };

    if (isEditing) {
      updatePackage.mutate(payload, { onSuccess });
    } else {
      addPackage.mutate(payload, { onSuccess });
    }
  };

  const mutationError = isEditing ? updatePackage.error : addPackage.error;
  const isPending = isEditing ? updatePackage.isPending : addPackage.isPending;
  const wbsOptions = flatWBSNodes.map((w) => ({
    value: w.id,
    label: `${w.code} - ${w.name}`,
  }));
  const costCodeOptions = (costCodes ?? []).map((c) => ({
    value: c.id,
    label: `${c.code} - ${c.name}`,
  }));
  const estimatedBudgetHelperText = selectedWbsId
    ? `Allocated WBS budget: ${formatCurrency(selectedWbsBudget)}`
    : undefined;

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
      <h2 className="text-lg font-semibold text-secondary-900">
        {isEditing ? 'Edit Package' : 'Add Package'}
      </h2>

      {isBaseLocked && (
        <div className="rounded-md bg-amber-50 p-3 text-sm text-amber-700" role="alert">
          This plan is baselined. Changes require approval.
        </div>
      )}

      {mutationError && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          Failed to {isEditing ? 'update' : 'add'} package. Please try again.
        </div>
      )}

      <div className={`grid gap-4 ${isEditing ? 'grid-cols-2' : 'grid-cols-1'}`}>
        {isEditing && (
          <Input
            label="Package Code"
            value={existingPackage.packageCode}
            disabled
            readOnly
          />
        )}
        <Input
          label="Package Name"
          placeholder="e.g. Structural Steel Supply"
          error={errors.packageName?.message}
          disabled={isBaseLocked}
          {...register('packageName')}
        />
      </div>

      <div className="grid grid-cols-2 gap-4">
        <Select
          label="WBS"
          options={[{ value: '', label: 'Select WBS...' }, ...wbsOptions]}
          error={errors.wbsId?.message}
          disabled={isBaseLocked}
          {...register('wbsId')}
        />
        <Select
          label="Cost Code"
          options={[{ value: '', label: 'Select cost code...' }, ...costCodeOptions]}
          error={errors.costCodeId?.message}
          disabled={isBaseLocked}
          {...register('costCodeId')}
        />
      </div>

      <Input
        label="Estimated Budget"
        type="number"
        step="0.01"
        placeholder="0.00"
        error={errors.estimatedBudget?.message}
        helperText={estimatedBudgetHelperText}
        readOnly
        disabled={isBaseLocked}
        {...register('estimatedBudget', { valueAsNumber: true })}
      />

      <div className="grid grid-cols-2 gap-4">
        <Select
          label="Procurement Route"
          options={procurementRouteOptions.map((o) => ({ value: o.value, label: o.label }))}
          error={errors.procurementRoute?.message}
          disabled={isBaseLocked}
          {...register('procurementRoute')}
        />
        <Select
          label="RFQ Level"
          options={rfqLevelOptions}
          error={errors.rfqLevel?.message}
          disabled={isBaseLocked}
          {...register('rfqLevel', { valueAsNumber: true })}
        />
      </div>

      <Select
        label="Risk Level"
        options={riskLevelOptions.map((o) => ({ value: o.value, label: o.label }))}
        error={errors.riskLevel?.message}
        disabled={isBaseLocked}
        {...register('riskLevel')}
      />

      <div className="grid grid-cols-3 gap-4">
        <Input
          label="Planned RFQ Date"
          type="date"
          error={errors.plannedRfqDate?.message}
          disabled={isBaseLocked}
          {...register('plannedRfqDate')}
        />
        <Input
          label="Planned PO Date"
          type="date"
          error={errors.plannedPoDate?.message}
          disabled={isBaseLocked}
          {...register('plannedPoDate')}
        />
        <Input
          label="Planned Delivery Date"
          type="date"
          error={errors.plannedDeliveryDate?.message}
          disabled={isBaseLocked}
          {...register('plannedDeliveryDate')}
        />
      </div>

      <div className="flex justify-end gap-3 pt-4">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={isPending} disabled={isBaseLocked}>
          {isEditing ? 'Update Package' : 'Add Package'}
        </Button>
      </div>
    </form>
  );
}
