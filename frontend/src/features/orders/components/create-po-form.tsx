import { useFieldArray, useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Select } from '@/components/ui';
import { WorkflowStageBar } from '@/components/shared/operational-layout';
import { useBudgetSummary } from '@/features/projects/hooks/use-budgets';
import { useProjects } from '@/features/projects/hooks/use-projects';
import { useVendors } from '@/features/vendors/hooks/use-vendors';
import { useCreatePO } from '../hooks/use-purchase-orders';
import { createPOSchema, type CreatePOFormValues } from '../schemas/purchase-order-schema';

interface CreatePOFormProps {
  /** Pre-filled data from award */
  defaultValues?: Partial<CreatePOFormValues> | undefined;
  onSuccess: (poId: string) => void;
  onCancel: () => void;
}

export function CreatePOForm({ defaultValues, onSuccess, onCancel }: CreatePOFormProps) {
  const createPO = useCreatePO();
  const legacyDefaults = defaultValues as
    | (Partial<CreatePOFormValues> & { awardId?: string; warrantyPeriod?: number })
    | undefined;

  const {
    register,
    control,
    handleSubmit,
    watch,
    setValue,
    formState: { errors },
  } = useForm<CreatePOFormValues>({
    resolver: zodResolver(createPOSchema),
    defaultValues: {
      awardReference: legacyDefaults?.awardReference ?? legacyDefaults?.awardId ?? '',
      rfqId: defaultValues?.rfqId ?? '',
      vendorId: defaultValues?.vendorId ?? '',
      projectId: defaultValues?.projectId ?? '',
      budgetLineId: defaultValues?.budgetLineId ?? '',
      paymentTerms: defaultValues?.paymentTerms ?? '',
      warrantyMonths: legacyDefaults?.warrantyMonths ?? legacyDefaults?.warrantyPeriod ?? undefined,
      retentionPercentage: defaultValues?.retentionPercentage ?? undefined,
      deliverySchedule: defaultValues?.deliverySchedule ?? '',
      lineItems: defaultValues?.lineItems ?? [
        {
          description: '',
          quantity: 1,
          unit: '',
          unitPrice: 0,
        },
      ],
    },
  });

  const { fields, append, remove } = useFieldArray({
    control,
    name: 'lineItems',
  });

  const selectedProjectId = watch('projectId');
  const { data: projects } = useProjects({ pageSize: 100 });
  const { data: vendors } = useVendors({ pageSize: 100 });
  const { data: budgetSummary } = useBudgetSummary(selectedProjectId);

  const projectField = register('projectId');
  const vendorField = register('vendorId');
  const budgetLineField = register('budgetLineId');

  const projectOptions =
    projects?.data
      .filter((project) => project.status === 'active')
      .map((project) => ({
        value: project.id,
        label: `${project.projectCode} - ${project.name}`,
      })) ?? [];

  const vendorOptions =
    vendors?.data
      .filter((vendor) => !['suspended', 'blacklisted'].includes(vendor.status))
      .map((vendor) => ({
        value: vendor.id,
        label: `${vendor.vendorName} (${vendor.status})`,
      })) ?? [];

  const budgetLineOptions =
    budgetSummary?.lines.map((line) => ({
      value: line.id,
      label: `${line.wbsCode ?? line.wbsId} / ${line.costCodeCode ?? line.costCodeId} - available ${formatCurrency(line.availableBudget)}`,
    })) ?? [];

  const optionalNumber = {
    setValueAs: (value: string) => (value === '' ? undefined : Number(value)),
  };

  const onSubmit = (data: CreatePOFormValues) => {
    createPO.mutate(
      {
        awardReference: data.awardReference,
        rfqId: data.rfqId,
        vendorId: data.vendorId,
        projectId: data.projectId,
        budgetLineId: data.budgetLineId,
        paymentTerms: data.paymentTerms,
        warrantyMonths: data.warrantyMonths,
        retentionPercentage: data.retentionPercentage,
        deliverySchedule: data.deliverySchedule,
        lineItems: data.lineItems.map((item) => ({
          itemCode: item.itemCode,
          description: item.description,
          specification: item.specification,
          quantity: item.quantity,
          unit: item.unit,
          unitPrice: item.unitPrice,
          taxRate: item.taxRate,
          deliveryDate: item.deliveryDate,
          deliveryLocation: item.deliveryLocation,
        })),
      },
      {
        onSuccess: (po) => {
          onSuccess(po.id);
        },
      },
    );
  };

  function formatCurrency(value: number) {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0,
    }).format(value);
  }

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-6" noValidate>
      <div>
        <p className="text-xs font-semibold uppercase tracking-normal text-primary-700">
          Purchase / Goods Order
        </p>
        <h2 className="mt-1 text-xl font-semibold text-secondary-950">New Purchase Order</h2>
        <p className="mt-1 text-sm text-secondary-600">
          Create the controlled order document from an award/RFQ reference and supplier lines.
        </p>
      </div>

      <WorkflowStageBar
        current="draft"
        stages={[
          { label: 'Draft', value: 'draft' },
          { label: 'Issue', value: 'issued' },
          { label: 'Acknowledge', value: 'acknowledged' },
          { label: 'Receive', value: 'received' },
          { label: 'Invoice', value: 'invoiced' },
          { label: 'Close', value: 'closed' },
        ]}
      />

      {/* References */}
      <div className="grid grid-cols-2 gap-4 rounded-md border border-secondary-200 bg-white p-4 shadow-sm">
        <div>
          <label className="mb-1 block text-sm font-medium text-secondary-700">
            Award Reference
          </label>
          <Input {...register('awardReference')} placeholder="Award reference" />
          {errors.awardReference && (
            <p className="mt-1 text-sm text-red-600">{errors.awardReference.message}</p>
          )}
        </div>
        <div>
          <label className="mb-1 block text-sm font-medium text-secondary-700">
            RFQ Reference
          </label>
          <Input {...register('rfqId')} placeholder="RFQ ID" />
          {errors.rfqId && (
            <p className="mt-1 text-sm text-red-600">{errors.rfqId.message}</p>
          )}
        </div>
        <div>
          <label className="mb-1 block text-sm font-medium text-secondary-700">
            Vendor *
          </label>
          <Select
            {...vendorField}
            options={vendorOptions}
            placeholder="Select vendor"
          />
          {errors.vendorId && (
            <p className="mt-1 text-sm text-red-600">{errors.vendorId.message}</p>
          )}
        </div>
        <div>
          <label className="mb-1 block text-sm font-medium text-secondary-700">
            Project *
          </label>
          <Select
            {...projectField}
            options={projectOptions}
            placeholder="Select active project"
            onChange={(event) => {
              projectField.onChange(event);
              setValue('budgetLineId', '', { shouldValidate: true });
            }}
          />
          {errors.projectId && (
            <p className="mt-1 text-sm text-red-600">{errors.projectId.message}</p>
          )}
        </div>
        <div className="col-span-2">
          <label className="mb-1 block text-sm font-medium text-secondary-700">
            Budget Line *
          </label>
          <Select
            {...budgetLineField}
            options={budgetLineOptions}
            placeholder={selectedProjectId ? 'Select budget line' : 'Select a project first'}
            disabled={!selectedProjectId || budgetLineOptions.length === 0}
          />
          {errors.budgetLineId && (
            <p className="mt-1 text-sm text-red-600">{errors.budgetLineId.message}</p>
          )}
        </div>
      </div>

      {/* Commercial Terms */}
      <div className="space-y-3 rounded-md border border-secondary-200 bg-white p-4 shadow-sm">
        <h4 className="text-sm font-medium text-secondary-700">Commercial Terms</h4>
        <div className="grid grid-cols-2 gap-4">
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Payment Terms
            </label>
            <Input {...register('paymentTerms')} placeholder="e.g., Net 30" />
            {errors.paymentTerms && (
              <p className="mt-1 text-sm text-red-600">{errors.paymentTerms.message}</p>
            )}
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Warranty Period (months)
            </label>
            <Input
              type="number"
              {...register('warrantyMonths', optionalNumber)}
              placeholder="0"
            />
            {errors.warrantyMonths && (
              <p className="mt-1 text-sm text-red-600">{errors.warrantyMonths.message}</p>
            )}
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Retention (%)
            </label>
            <Input
              type="number"
              step="0.01"
              {...register('retentionPercentage', optionalNumber)}
              placeholder="0"
            />
            {errors.retentionPercentage && (
              <p className="mt-1 text-sm text-red-600">{errors.retentionPercentage.message}</p>
            )}
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Delivery Schedule
            </label>
            <Input {...register('deliverySchedule')} placeholder="Delivery schedule details" />
            {errors.deliverySchedule && (
              <p className="mt-1 text-sm text-red-600">{errors.deliverySchedule.message}</p>
            )}
          </div>
        </div>
      </div>

      {/* Line Items */}
      <div className="space-y-3 rounded-md border border-secondary-200 bg-white p-4 shadow-sm">
        <div className="flex items-center justify-between">
          <h4 className="text-sm font-medium text-secondary-700">Purchase Order Lines *</h4>
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() =>
              append({
                description: '',
                quantity: 1,
                unit: '',
                unitPrice: 0,
              })
            }
          >
            Add a Line
          </Button>
        </div>

        {errors.lineItems && !Array.isArray(errors.lineItems) && (
          <p className="text-sm text-red-600">{errors.lineItems.message}</p>
        )}

        <div className="space-y-4">
          {fields.map((field, index) => (
            <div
              key={field.id}
              className="rounded-md border border-secondary-200 p-3 space-y-3"
            >
              <div className="flex items-center justify-between">
                <span className="text-sm font-medium text-secondary-600">
                  Item {index + 1}
                </span>
                {fields.length > 1 && (
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onClick={() => remove(index)}
                  >
                    Remove
                  </Button>
                )}
              </div>

              <div className="grid grid-cols-2 gap-3">
                <div className="col-span-2">
                  <Input
                    {...register(`lineItems.${index}.description`)}
                    placeholder="Description *"
                  />
                  {errors.lineItems?.[index]?.description && (
                    <p className="mt-1 text-sm text-red-600">
                      {errors.lineItems[index]?.description?.message}
                    </p>
                  )}
                </div>
                <div>
                  <Input
                    {...register(`lineItems.${index}.itemCode`)}
                    placeholder="Item code"
                  />
                </div>
                <div>
                  <Input
                    {...register(`lineItems.${index}.specification`)}
                    placeholder="Specification"
                  />
                </div>
                <div>
                  <Input
                    type="number"
                    step="0.01"
                    {...register(`lineItems.${index}.quantity`, { valueAsNumber: true })}
                    placeholder="Qty *"
                  />
                  {errors.lineItems?.[index]?.quantity && (
                    <p className="mt-1 text-sm text-red-600">
                      {errors.lineItems[index]?.quantity?.message}
                    </p>
                  )}
                </div>
                <div>
                  <Input
                    {...register(`lineItems.${index}.unit`)}
                    placeholder="Unit *"
                  />
                  {errors.lineItems?.[index]?.unit && (
                    <p className="mt-1 text-sm text-red-600">
                      {errors.lineItems[index]?.unit?.message}
                    </p>
                  )}
                </div>
                <div>
                  <Input
                    type="number"
                    step="0.01"
                    {...register(`lineItems.${index}.unitPrice`, { valueAsNumber: true })}
                    placeholder="Unit price *"
                  />
                  {errors.lineItems?.[index]?.unitPrice && (
                    <p className="mt-1 text-sm text-red-600">
                      {errors.lineItems[index]?.unitPrice?.message}
                    </p>
                  )}
                </div>
                <div>
                  <Input
                    type="number"
                    step="0.01"
                    {...register(`lineItems.${index}.taxRate`, optionalNumber)}
                    placeholder="Tax rate %"
                  />
                </div>
                <div>
                  <Input
                    type="date"
                    {...register(`lineItems.${index}.deliveryDate`)}
                  />
                </div>
                <div>
                  <Input
                    {...register(`lineItems.${index}.deliveryLocation`)}
                    placeholder="Delivery location"
                  />
                </div>
              </div>
            </div>
          ))}
        </div>
      </div>

      {/* Actions */}
      <div className="flex justify-end gap-3 border-t border-secondary-200 pt-4">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={createPO.isPending}>
          Save Draft PO
        </Button>
      </div>

      {createPO.isError && (
        <p className="text-sm text-red-600">
          Failed to create purchase order. Please try again.
        </p>
      )}
    </form>
  );
}
