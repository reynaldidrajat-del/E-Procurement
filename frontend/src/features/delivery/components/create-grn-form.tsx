import { useFieldArray, useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Select } from '@/components/ui';
import { useCreateGRN } from '../hooks/use-delivery';
import { createGRNSchema, type CreateGRNFormValues } from '../schemas/delivery-schema';
import { QUALITY_STATUS_LABELS, QUALITY_STATUS_OPTIONS } from '../types';

interface POLineItemReference {
  id: string;
  itemCode: string | undefined;
  description: string;
  unit: string;
  orderedQuantity: number;
  previousReceivedQuantity: number;
  remainingQuantity: number;
}

interface CreateGRNFormProps {
  poId: string;
  poLineItems: POLineItemReference[];
  onSuccess: (grnId: string) => void;
  onCancel: () => void;
}

export function CreateGRNForm({ poId, poLineItems, onSuccess, onCancel }: CreateGRNFormProps) {
  const createGRN = useCreateGRN();

  const {
    register,
    control,
    handleSubmit,
    watch,
    setValue,
    formState: { errors },
  } = useForm<CreateGRNFormValues>({
    resolver: zodResolver(createGRNSchema),
    defaultValues: {
      poId,
      receivedDate: new Date().toISOString().split('T')[0] ?? '',
      lineItems: poLineItems.map((item) => ({
        poLineItemId: item.id,
        receivedQuantity: 0,
        acceptedQuantity: 0,
        rejectedQuantity: 0,
        qualityStatus: 'pending_inspection' as const,
      })),
    },
  });

  const { fields: lineItemFields } = useFieldArray({
    control,
    name: 'lineItems',
  });

  const { fields: rejectionFields, append: appendRejection, remove: removeRejection } = useFieldArray({
    control,
    name: 'rejectionNotes',
  });

  const watchedLineItems = watch('lineItems');

  const handleQuantityChange = (index: number, field: 'receivedQuantity' | 'acceptedQuantity' | 'rejectedQuantity', value: number) => {
    const currentItem = watchedLineItems[index];
    if (field === 'receivedQuantity') {
      setValue(`lineItems.${index}.receivedQuantity`, value);
      setValue(`lineItems.${index}.acceptedQuantity`, value);
      setValue(`lineItems.${index}.rejectedQuantity`, 0);
    } else if (field === 'acceptedQuantity') {
      setValue(`lineItems.${index}.acceptedQuantity`, value);
      setValue(`lineItems.${index}.rejectedQuantity`, (currentItem?.receivedQuantity ?? 0) - value);
    } else {
      setValue(`lineItems.${index}.rejectedQuantity`, value);
      setValue(`lineItems.${index}.acceptedQuantity`, (currentItem?.receivedQuantity ?? 0) - value);
    }
  };

  const hasRejections = watchedLineItems.some((item) => item.rejectedQuantity > 0);

  const onSubmit = (data: CreateGRNFormValues) => {
    createGRN.mutate(
      {
        poId: data.poId,
        receivedDate: data.receivedDate,
        lineItems: data.lineItems.map((item) => ({
          poLineItemId: item.poLineItemId,
          receivedQuantity: item.receivedQuantity,
          acceptedQuantity: item.acceptedQuantity,
          rejectedQuantity: item.rejectedQuantity,
          qualityStatus: item.qualityStatus,
        })),
        rejectionNotes: data.rejectionNotes?.map((note) => ({
          itemReference: note.itemReference,
          rejectedQuantity: note.rejectedQuantity,
          reason: note.reason,
        })),
      },
      {
        onSuccess: (grn) => {
          onSuccess(grn.id);
        },
      },
    );
  };

  const qualityStatusOptions = QUALITY_STATUS_OPTIONS.map((status) => ({
    value: status,
    label: QUALITY_STATUS_LABELS[status],
  }));

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-6" noValidate>
      {/* Header */}
      <div className="grid grid-cols-2 gap-4">
        <div>
          <label className="mb-1 block text-sm font-medium text-secondary-700">
            PO Reference
          </label>
          <Input {...register('poId')} disabled />
        </div>
        <div>
          <label className="mb-1 block text-sm font-medium text-secondary-700">
            Received Date *
          </label>
          <Input type="date" {...register('receivedDate')} />
          {errors.receivedDate && (
            <p className="mt-1 text-sm text-red-600">{errors.receivedDate.message}</p>
          )}
        </div>
      </div>

      {/* Line Items */}
      <div className="space-y-3">
        <h4 className="text-sm font-medium text-secondary-700">Line Items</h4>

        {errors.lineItems && !Array.isArray(errors.lineItems) && (
          <p className="text-sm text-red-600">{errors.lineItems.message}</p>
        )}

        <div className="space-y-4">
          {lineItemFields.map((field, index) => {
            const poItem = poLineItems[index];
            return (
              <div
                key={field.id}
                className="rounded-md border border-secondary-200 p-4 space-y-3"
              >
                <div className="flex items-center justify-between">
                  <div>
                    <span className="text-sm font-medium text-secondary-900">
                      {poItem?.itemCode ? `${poItem.itemCode} - ` : ''}
                      {poItem?.description ?? `Item ${index + 1}`}
                    </span>
                    <p className="text-xs text-secondary-500">
                      Ordered: {poItem?.orderedQuantity ?? 0} {poItem?.unit ?? ''} |
                      Previously Received: {poItem?.previousReceivedQuantity ?? 0} |
                      Remaining: {poItem?.remainingQuantity ?? 0}
                    </p>
                  </div>
                </div>

                <div className="grid grid-cols-4 gap-3">
                  <div>
                    <label className="mb-1 block text-xs font-medium text-secondary-600">
                      Received Qty *
                    </label>
                    <Input
                      type="number"
                      step="0.01"
                      max={poItem?.remainingQuantity ?? undefined}
                      {...register(`lineItems.${index}.receivedQuantity`, { valueAsNumber: true })}
                      onChange={(e) => handleQuantityChange(index, 'receivedQuantity', parseFloat(e.target.value) || 0)}
                    />
                    {errors.lineItems?.[index]?.receivedQuantity && (
                      <p className="mt-1 text-xs text-red-600">
                        {errors.lineItems[index]?.receivedQuantity?.message}
                      </p>
                    )}
                  </div>
                  <div>
                    <label className="mb-1 block text-xs font-medium text-secondary-600">
                      Accepted Qty
                    </label>
                    <Input
                      type="number"
                      step="0.01"
                      {...register(`lineItems.${index}.acceptedQuantity`, { valueAsNumber: true })}
                      onChange={(e) => handleQuantityChange(index, 'acceptedQuantity', parseFloat(e.target.value) || 0)}
                    />
                  </div>
                  <div>
                    <label className="mb-1 block text-xs font-medium text-secondary-600">
                      Rejected Qty
                    </label>
                    <Input
                      type="number"
                      step="0.01"
                      {...register(`lineItems.${index}.rejectedQuantity`, { valueAsNumber: true })}
                      onChange={(e) => handleQuantityChange(index, 'rejectedQuantity', parseFloat(e.target.value) || 0)}
                    />
                  </div>
                  <div>
                    <label className="mb-1 block text-xs font-medium text-secondary-600">
                      Quality Status *
                    </label>
                    <Select
                      options={qualityStatusOptions}
                      {...register(`lineItems.${index}.qualityStatus`)}
                    />
                  </div>
                </div>

                {poItem && (watchedLineItems[index]?.receivedQuantity ?? 0) > poItem.remainingQuantity && (
                  <p className="text-xs text-red-600">
                    Received quantity exceeds remaining receivable quantity ({poItem.remainingQuantity} {poItem.unit})
                  </p>
                )}
              </div>
            );
          })}
        </div>
      </div>

      {/* Rejection Notes */}
      {hasRejections && (
        <div className="space-y-3">
          <div className="flex items-center justify-between">
            <h4 className="text-sm font-medium text-secondary-700">
              Rejection Notes <span className="text-red-600">*</span>
            </h4>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() =>
                appendRejection({
                  itemReference: '',
                  rejectedQuantity: 0,
                  reason: '',
                })
              }
            >
              + Add Note
            </Button>
          </div>

          {errors.rejectionNotes && !Array.isArray(errors.rejectionNotes) && (
            <p className="text-sm text-red-600">{errors.rejectionNotes.message}</p>
          )}

          <div className="space-y-3">
            {rejectionFields.map((field, index) => (
              <div
                key={field.id}
                className="rounded-md border border-red-100 bg-red-50 p-3 space-y-2"
              >
                <div className="flex items-center justify-between">
                  <span className="text-sm font-medium text-red-700">
                    Rejection Note {index + 1}
                  </span>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onClick={() => removeRejection(index)}
                  >
                    Remove
                  </Button>
                </div>
                <div className="grid grid-cols-3 gap-3">
                  <div>
                    <Input
                      {...register(`rejectionNotes.${index}.itemReference`)}
                      placeholder="Item reference *"
                    />
                    {errors.rejectionNotes?.[index]?.itemReference && (
                      <p className="mt-1 text-xs text-red-600">
                        {errors.rejectionNotes[index]?.itemReference?.message}
                      </p>
                    )}
                  </div>
                  <div>
                    <Input
                      type="number"
                      step="0.01"
                      {...register(`rejectionNotes.${index}.rejectedQuantity`, { valueAsNumber: true })}
                      placeholder="Rejected qty *"
                    />
                    {errors.rejectionNotes?.[index]?.rejectedQuantity && (
                      <p className="mt-1 text-xs text-red-600">
                        {errors.rejectionNotes[index]?.rejectedQuantity?.message}
                      </p>
                    )}
                  </div>
                  <div className="col-span-3">
                    <textarea
                      {...register(`rejectionNotes.${index}.reason`)}
                      placeholder="Reason for rejection (min 10 characters) *"
                      className="block w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500"
                      rows={2}
                    />
                    {errors.rejectionNotes?.[index]?.reason && (
                      <p className="mt-1 text-xs text-red-600">
                        {errors.rejectionNotes[index]?.reason?.message}
                      </p>
                    )}
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Actions */}
      <div className="flex justify-end gap-3 border-t border-secondary-200 pt-4">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={createGRN.isPending}>
          Create GRN
        </Button>
      </div>

      {createGRN.isError && (
        <p className="text-sm text-red-600">
          Failed to create GRN. Please try again.
        </p>
      )}
    </form>
  );
}
