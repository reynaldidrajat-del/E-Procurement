import { useEffect } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Select } from '@/components/ui';
import { DocumentSection } from '@/components/shared/operational-layout';
import { getApiErrorMessage } from '@/lib/api';
import {
  criticalityOptions,
  masterMaterialSchema,
  priceBasisOptions,
  procurementRouteOptions,
  type MasterMaterialFormValues,
} from '../schemas/master-material-schema';
import {
  useCreateMasterMaterial,
  useUpdateMasterMaterial,
} from '../hooks/use-master-materials';
import type { MasterMaterial } from '../types';

interface MasterMaterialFormProps {
  material?: MasterMaterial | undefined;
  onSuccess: () => void;
  onCancel: () => void;
}

const defaultValues: MasterMaterialFormValues = {
  materialCode: '',
  category: '',
  subcategory: '',
  materialName: '',
  specification: '',
  unit: '',
  referencePrice: 0,
  currency: 'IDR',
  priceBasis: 'estimate',
  defaultProcurementRoute: 'competitive_rfq',
  leadTimeDays: 14,
  criticality: 'normal',
  isActive: true,
  notes: '',
};

export function MasterMaterialForm({ material, onSuccess, onCancel }: MasterMaterialFormProps) {
  const createMaterial = useCreateMasterMaterial();
  const updateMaterial = useUpdateMasterMaterial(material?.id ?? '');
  const isEditing = material !== undefined;
  const mutationError = createMaterial.error ?? updateMaterial.error;
  const isPending = createMaterial.isPending || updateMaterial.isPending;

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<MasterMaterialFormValues>({
    resolver: zodResolver(masterMaterialSchema),
    defaultValues,
  });

  useEffect(() => {
    reset(
      material
        ? {
            materialCode: material.materialCode,
            category: material.category,
            subcategory: material.subcategory,
            materialName: material.materialName,
            specification: material.specification,
            unit: material.unit,
            referencePrice: material.referencePrice,
            currency: material.currency,
            priceBasis: material.priceBasis,
            defaultProcurementRoute: material.defaultProcurementRoute as MasterMaterialFormValues['defaultProcurementRoute'],
            leadTimeDays: material.leadTimeDays,
            criticality: material.criticality,
            isActive: material.isActive,
            notes: material.notes,
          }
        : defaultValues,
    );
  }, [material, reset]);

  const onSubmit = (values: MasterMaterialFormValues) => {
    const payload = {
      materialCode: values.materialCode,
      category: values.category,
      subcategory: values.subcategory,
      materialName: values.materialName,
      specification: values.specification,
      unit: values.unit,
      referencePrice: values.referencePrice,
      currency: values.currency,
      priceBasis: values.priceBasis,
      defaultProcurementRoute: values.defaultProcurementRoute,
      leadTimeDays: values.leadTimeDays,
      criticality: values.criticality,
      isActive: values.isActive,
      notes: values.notes,
    };

    if (isEditing) {
      updateMaterial.mutate(payload, { onSuccess });
      return;
    }

    createMaterial.mutate(payload, { onSuccess });
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-5" noValidate>
      {mutationError && (
        <div className="rounded-md border border-red-200 bg-red-50 p-3 text-sm text-red-700">
          {getApiErrorMessage(mutationError, 'Failed to save master material.')}
        </div>
      )}

      <DocumentSection
        title="Material Identity"
        description="Use stable material codes so PR/RFQ line items can reference a consistent internal master."
      >
        <div className="grid grid-cols-1 gap-4 lg:grid-cols-3">
          <Input
            label="Material Code"
            placeholder="MAT-ARC-001"
            disabled={isEditing}
            error={errors.materialCode?.message}
            {...register('materialCode')}
          />
          <Input
            label="Category"
            placeholder="Architecture"
            error={errors.category?.message}
            {...register('category')}
          />
          <Input
            label="Subcategory"
            placeholder="Masonry"
            error={errors.subcategory?.message}
            {...register('subcategory')}
          />
        </div>

        <div className="mt-4">
          <Input
            label="Material Name"
            placeholder="Lightweight brick AAC"
            error={errors.materialName?.message}
            {...register('materialName')}
          />
        </div>

        <div className="mt-4">
          <label className="mb-1 block text-sm font-medium text-secondary-700">
            Specification
          </label>
          <textarea
            className="block w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500"
            rows={4}
            placeholder="Standard material specification, grade, or control requirement..."
            {...register('specification')}
          />
          {errors.specification && (
            <p className="mt-1 text-sm text-red-600">{errors.specification.message}</p>
          )}
        </div>
      </DocumentSection>

      <DocumentSection
        title="Procurement Control"
        description="These controls help buyers choose the right route and plan procurement lead time."
      >
        <div className="grid grid-cols-1 gap-4 lg:grid-cols-4">
          <Input
            label="Unit"
            placeholder="m2, m3, kg, unit"
            error={errors.unit?.message}
            {...register('unit')}
          />
          <Select
            label="Default Route"
            options={procurementRouteOptions.map((option) => ({
              value: option.value,
              label: option.label,
            }))}
            error={errors.defaultProcurementRoute?.message}
            {...register('defaultProcurementRoute')}
          />
          <Input
            label="Lead Time (days)"
            type="number"
            min={0}
            max={365}
            error={errors.leadTimeDays?.message}
            {...register('leadTimeDays')}
          />
          <Select
            label="Criticality"
            options={criticalityOptions.map((option) => ({
              value: option.value,
              label: option.label,
            }))}
            error={errors.criticality?.message}
            {...register('criticality')}
          />
        </div>

        <div className="mt-4 flex items-center gap-2">
          <input
            id="isActive"
            type="checkbox"
            className="h-4 w-4 rounded border-secondary-300 text-primary-600 focus:ring-primary-500"
            {...register('isActive')}
          />
          <label htmlFor="isActive" className="text-sm font-medium text-secondary-700">
            Active material
          </label>
        </div>
      </DocumentSection>

      <DocumentSection
        title="Commercial Reference"
        description="Reference price is used for BOQ estimates only. RFQ, PO, and contract prices remain transaction-controlled."
      >
        <div className="grid grid-cols-1 gap-4 lg:grid-cols-3">
          <Input
            label="Reference Price"
            type="number"
            min={0}
            step="any"
            placeholder="0"
            helperText="Leave 0 if the material does not have a current estimate."
            error={errors.referencePrice?.message}
            {...register('referencePrice')}
          />
          <Input
            label="Currency"
            placeholder="IDR"
            maxLength={3}
            error={errors.currency?.message}
            {...register('currency')}
          />
          <Select
            label="Price Basis"
            options={priceBasisOptions.map((option) => ({
              value: option.value,
              label: option.label,
            }))}
            error={errors.priceBasis?.message}
            {...register('priceBasis')}
          />
        </div>
      </DocumentSection>

      <DocumentSection
        title="Notes"
        description="Optional buyer guidance, approval note, or source control instruction."
      >
        <textarea
          className="block w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500"
          rows={3}
          placeholder="Add internal notes for procurement team..."
          {...register('notes')}
        />
        {errors.notes && (
          <p className="mt-1 text-sm text-red-600">{errors.notes.message}</p>
        )}
      </DocumentSection>

      <div className="flex justify-end gap-3 border-t border-secondary-200 pt-4">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={isPending}>
          {isEditing ? 'Save Material' : 'Create Material'}
        </Button>
      </div>
    </form>
  );
}
