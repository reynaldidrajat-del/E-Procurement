import { useFieldArray, useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input } from '@/components/ui';
import { useCreateContract } from '../hooks/use-contracts';
import { createContractSchema, type CreateContractFormValues } from '../schemas/contract-schema';

interface CreateContractFormProps {
  defaultValues?: Partial<CreateContractFormValues> | undefined;
  onSuccess: (contractId: string) => void;
  onCancel: () => void;
}

export function CreateContractForm({ defaultValues, onSuccess, onCancel }: CreateContractFormProps) {
  const createContract = useCreateContract();

  const {
    register,
    control,
    handleSubmit,
    formState: { errors },
  } = useForm<CreateContractFormValues>({
    resolver: zodResolver(createContractSchema),
    defaultValues: {
      title: defaultValues?.title ?? '',
      vendorId: defaultValues?.vendorId ?? '',
      projectId: defaultValues?.projectId ?? '',
      scope: defaultValues?.scope ?? '',
      originalValue: defaultValues?.originalValue ?? 0,
      contractType: defaultValues?.contractType ?? '',
      startDate: defaultValues?.startDate ?? '',
      endDate: defaultValues?.endDate ?? '',
      paymentTerms: defaultValues?.paymentTerms ?? '',
      retentionPercentage: defaultValues?.retentionPercentage,
      liquidatedDamagesRate: defaultValues?.liquidatedDamagesRate,
      defectLiabilityDays: defaultValues?.defectLiabilityDays,
      insuranceRequirements: defaultValues?.insuranceRequirements ?? '',
      performanceBondPercentage: defaultValues?.performanceBondPercentage,
      advancePaymentBondPercentage: defaultValues?.advancePaymentBondPercentage,
      changeOrderRules: defaultValues?.changeOrderRules ?? '',
      terminationClause: defaultValues?.terminationClause ?? '',
      milestones: defaultValues?.milestones ?? [],
    },
  });

  const { fields, append, remove } = useFieldArray({
    control,
    name: 'milestones',
  });

  const onSubmit = (data: CreateContractFormValues) => {
    createContract.mutate(
      {
        title: data.title,
        vendorId: data.vendorId,
        projectId: data.projectId,
        scope: data.scope,
        originalValue: data.originalValue,
        contractType: data.contractType,
        startDate: data.startDate,
        endDate: data.endDate,
        paymentTerms: data.paymentTerms,
        retentionPercentage: data.retentionPercentage,
        liquidatedDamagesRate: data.liquidatedDamagesRate,
        defectLiabilityDays: data.defectLiabilityDays,
        insuranceRequirements: data.insuranceRequirements,
        performanceBondPercentage: data.performanceBondPercentage,
        advancePaymentBondPercentage: data.advancePaymentBondPercentage,
        changeOrderRules: data.changeOrderRules,
        terminationClause: data.terminationClause,
        milestones: data.milestones?.map((m) => ({
          description: m.description,
          dueDate: m.dueDate,
          deliverable: m.deliverable,
        })),
      },
      {
        onSuccess: (contract) => {
          onSuccess(contract.id);
        },
      },
    );
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-6" noValidate>
      {/* Basic Information */}
      <div className="space-y-3">
        <h4 className="text-sm font-medium text-secondary-700">Basic Information</h4>
        <div className="grid grid-cols-2 gap-4">
          <div className="col-span-2">
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Title *
            </label>
            <Input {...register('title')} placeholder="Contract title" />
            {errors.title && (
              <p className="mt-1 text-sm text-red-600">{errors.title.message}</p>
            )}
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Vendor *
            </label>
            <Input {...register('vendorId')} placeholder="Vendor ID" />
            {errors.vendorId && (
              <p className="mt-1 text-sm text-red-600">{errors.vendorId.message}</p>
            )}
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Project *
            </label>
            <Input {...register('projectId')} placeholder="Project ID" />
            {errors.projectId && (
              <p className="mt-1 text-sm text-red-600">{errors.projectId.message}</p>
            )}
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Contract Type *
            </label>
            <Input {...register('contractType')} placeholder="e.g., Lump Sum, Unit Rate" />
            {errors.contractType && (
              <p className="mt-1 text-sm text-red-600">{errors.contractType.message}</p>
            )}
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Original Value *
            </label>
            <Input
              type="number"
              step="0.01"
              {...register('originalValue', { valueAsNumber: true })}
              placeholder="0.00"
            />
            {errors.originalValue && (
              <p className="mt-1 text-sm text-red-600">{errors.originalValue.message}</p>
            )}
          </div>
          <div className="col-span-2">
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Scope *
            </label>
            <textarea
              className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
              rows={3}
              placeholder="Scope of work..."
              {...register('scope')}
            />
            {errors.scope && (
              <p className="mt-1 text-sm text-red-600">{errors.scope.message}</p>
            )}
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Start Date *
            </label>
            <Input type="date" {...register('startDate')} />
            {errors.startDate && (
              <p className="mt-1 text-sm text-red-600">{errors.startDate.message}</p>
            )}
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              End Date *
            </label>
            <Input type="date" {...register('endDate')} />
            {errors.endDate && (
              <p className="mt-1 text-sm text-red-600">{errors.endDate.message}</p>
            )}
          </div>
        </div>
      </div>

      {/* Commercial Terms */}
      <div className="space-y-3">
        <h4 className="text-sm font-medium text-secondary-700">Commercial Terms</h4>
        <div className="grid grid-cols-2 gap-4">
          <div className="col-span-2">
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Payment Terms
            </label>
            <Input {...register('paymentTerms')} placeholder="e.g., Progress-based, 30 days after invoice" />
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Retention (%)
            </label>
            <Input
              type="number"
              step="0.01"
              {...register('retentionPercentage', { valueAsNumber: true })}
              placeholder="0"
            />
            {errors.retentionPercentage && (
              <p className="mt-1 text-sm text-red-600">{errors.retentionPercentage.message}</p>
            )}
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Liquidated Damages Rate (%)
            </label>
            <Input
              type="number"
              step="0.01"
              {...register('liquidatedDamagesRate', { valueAsNumber: true })}
              placeholder="0"
            />
            {errors.liquidatedDamagesRate && (
              <p className="mt-1 text-sm text-red-600">{errors.liquidatedDamagesRate.message}</p>
            )}
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Defect Liability Period (days)
            </label>
            <Input
              type="number"
              {...register('defectLiabilityDays', { valueAsNumber: true })}
              placeholder="0"
            />
            {errors.defectLiabilityDays && (
              <p className="mt-1 text-sm text-red-600">{errors.defectLiabilityDays.message}</p>
            )}
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Performance Bond (%)
            </label>
            <Input
              type="number"
              step="0.01"
              {...register('performanceBondPercentage', { valueAsNumber: true })}
              placeholder="0"
            />
            {errors.performanceBondPercentage && (
              <p className="mt-1 text-sm text-red-600">{errors.performanceBondPercentage.message}</p>
            )}
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Advance Payment Bond (%)
            </label>
            <Input
              type="number"
              step="0.01"
              {...register('advancePaymentBondPercentage', { valueAsNumber: true })}
              placeholder="0"
            />
            {errors.advancePaymentBondPercentage && (
              <p className="mt-1 text-sm text-red-600">{errors.advancePaymentBondPercentage.message}</p>
            )}
          </div>
          <div className="col-span-2">
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Insurance Requirements
            </label>
            <textarea
              className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
              rows={2}
              placeholder="Insurance requirements..."
              {...register('insuranceRequirements')}
            />
          </div>
          <div className="col-span-2">
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Change Order Rules
            </label>
            <textarea
              className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
              rows={2}
              placeholder="Change order rules..."
              {...register('changeOrderRules')}
            />
          </div>
          <div className="col-span-2">
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Termination Clause
            </label>
            <textarea
              className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
              rows={2}
              placeholder="Termination clause..."
              {...register('terminationClause')}
            />
          </div>
        </div>
      </div>

      {/* Milestones */}
      <div className="space-y-3">
        <div className="flex items-center justify-between">
          <h4 className="text-sm font-medium text-secondary-700">Milestones</h4>
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => append({ description: '', dueDate: '' })}
          >
            + Add Milestone
          </Button>
        </div>

        {fields.length > 0 && (
          <div className="space-y-3">
            {fields.map((field, index) => (
              <div
                key={field.id}
                className="rounded-md border border-secondary-200 p-3 space-y-3"
              >
                <div className="flex items-center justify-between">
                  <span className="text-sm font-medium text-secondary-600">
                    Milestone {index + 1}
                  </span>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onClick={() => remove(index)}
                  >
                    Remove
                  </Button>
                </div>
                <div className="grid grid-cols-2 gap-3">
                  <div className="col-span-2">
                    <Input
                      {...register(`milestones.${index}.description`)}
                      placeholder="Milestone description *"
                    />
                    {errors.milestones?.[index]?.description && (
                      <p className="mt-1 text-sm text-red-600">
                        {errors.milestones[index]?.description?.message}
                      </p>
                    )}
                  </div>
                  <div>
                    <Input
                      type="date"
                      {...register(`milestones.${index}.dueDate`)}
                    />
                    {errors.milestones?.[index]?.dueDate && (
                      <p className="mt-1 text-sm text-red-600">
                        {errors.milestones[index]?.dueDate?.message}
                      </p>
                    )}
                  </div>
                  <div>
                    <Input
                      {...register(`milestones.${index}.deliverable`)}
                      placeholder="Deliverable"
                    />
                  </div>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Actions */}
      <div className="flex justify-end gap-3 border-t border-secondary-200 pt-4">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={createContract.isPending}>
          Create Contract
        </Button>
      </div>

      {createContract.isError && (
        <p className="text-sm text-red-600">
          Failed to create contract. Please try again.
        </p>
      )}
    </form>
  );
}
