import { useForm } from 'react-hook-form';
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
import type { ProcurementPackage } from '../types';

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
  const { data: wbsTree } = useWBSTree(plan?.projectId ?? '');
  const { data: costCodes } = useCostCodes(plan?.projectId ?? '');
  const isEditing = !!existingPackage;

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<PackageFormValues>({
    resolver: zodResolver(packageSchema),
    defaultValues: existingPackage
      ? {
          packageCode: existingPackage.packageCode,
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
          packageCode: '',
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

  const onSubmit = (data: PackageFormValues) => {
    const payload = {
      packageCode: data.packageCode,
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
  const wbsOptions = (wbsTree ?? []).map((w) => ({
    value: w.id,
    label: `${w.code} - ${w.name}`,
  }));
  const costCodeOptions = (costCodes ?? []).map((c) => ({
    value: c.id,
    label: `${c.code} - ${c.name}`,
  }));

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

      <div className="grid grid-cols-2 gap-4">
        <Input
          label="Package Code"
          placeholder="e.g. PKG-001"
          error={errors.packageCode?.message}
          disabled={isBaseLocked}
          {...register('packageCode')}
        />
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
          disabled={isBaseLocked || isEditing}
          {...register('wbsId')}
        />
        <Select
          label="Cost Code"
          options={[{ value: '', label: 'Select cost code...' }, ...costCodeOptions]}
          error={errors.costCodeId?.message}
          disabled={isBaseLocked || isEditing}
          {...register('costCodeId')}
        />
      </div>

      <Input
        label="Estimated Budget"
        type="number"
        step="0.01"
        placeholder="0.00"
        error={errors.estimatedBudget?.message}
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
