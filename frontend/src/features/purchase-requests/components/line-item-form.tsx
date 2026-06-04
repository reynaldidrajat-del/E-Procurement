import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui';
import { lineItemSchema, type LineItemFormValues } from '../schemas/purchase-request-schema';
import { useAddLineItems } from '../hooks/use-purchase-requests';
import type { PRLineItem, LineItemInput } from '../types';

interface LineItemFormProps {
  prId: string;
  existingItems: PRLineItem[];
  isEditable: boolean;
}

export function LineItemForm({ prId, existingItems, isEditable }: LineItemFormProps) {
  const [pendingItems, setPendingItems] = useState<LineItemInput[]>([]);
  const addLineItems = useAddLineItems(prId);

  const {
    register,
    handleSubmit,
    reset,
    watch,
    formState: { errors },
  } = useForm<LineItemFormValues>({
    resolver: zodResolver(lineItemSchema),
    defaultValues: {
      itemCode: '',
      description: '',
      specification: '',
      quantity: 0 as unknown as number,
      unit: '',
      estimatedUnitPrice: 0 as unknown as number,
    },
  });

  const quantity = watch('quantity');
  const unitPrice = watch('estimatedUnitPrice');
  const lineTotal = (quantity ?? 0) * (unitPrice ?? 0);

  const totalExisting = existingItems.reduce((sum, item) => sum + item.estimatedTotal, 0);
  const totalPending = pendingItems.reduce(
    (sum, item) => sum + item.quantity * item.estimatedUnitPrice,
    0,
  );
  const totalItems = existingItems.length + pendingItems.length;
  const canAddMore = totalItems < 200;

  const onAddItem = (data: LineItemFormValues) => {
    if (!canAddMore) return;

    setPendingItems((prev) => [
      ...prev,
      {
        itemCode: data.itemCode,
        description: data.description,
        specification: data.specification,
        quantity: data.quantity,
        unit: data.unit,
        estimatedUnitPrice: data.estimatedUnitPrice,
      },
    ]);
    reset();
  };

  const onRemovePendingItem = (index: number) => {
    setPendingItems((prev) => prev.filter((_, i) => i !== index));
  };

  const onSaveItems = () => {
    if (pendingItems.length === 0) return;

    addLineItems.mutate(
      { items: pendingItems },
      {
        onSuccess: () => {
          setPendingItems([]);
        },
      },
    );
  };

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0,
      maximumFractionDigits: 2,
    }).format(value);
  };

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h3 className="text-base font-semibold text-secondary-900">
          Product Lines ({totalItems}/200)
        </h3>
        <p className="text-sm text-secondary-600">
          Total: {formatCurrency(totalExisting + totalPending)}
        </p>
      </div>

      {/* Existing items table */}
      {existingItems.length > 0 && (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>#</TableHead>
              <TableHead>Item Code</TableHead>
              <TableHead>Description</TableHead>
              <TableHead>Qty</TableHead>
              <TableHead>Unit</TableHead>
              <TableHead>Unit Price</TableHead>
              <TableHead>Total</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {existingItems.map((item, index) => (
              <TableRow key={item.id}>
                <TableCell>{index + 1}</TableCell>
                <TableCell className="font-mono text-xs">
                  {item.itemCode ?? '-'}
                </TableCell>
                <TableCell className="max-w-[200px] truncate">{item.description}</TableCell>
                <TableCell>{item.quantity.toLocaleString('id-ID')}</TableCell>
                <TableCell>{item.unit}</TableCell>
                <TableCell>{formatCurrency(item.estimatedUnitPrice)}</TableCell>
                <TableCell className="font-medium">
                  {formatCurrency(item.estimatedTotal)}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}

      {/* Pending items (not yet saved) */}
      {pendingItems.length > 0 && (
        <div className="rounded-md border border-amber-200 bg-amber-50 p-3">
          <p className="mb-2 text-sm font-medium text-amber-800">
            Pending Lines (not yet saved)
          </p>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>#</TableHead>
                <TableHead>Description</TableHead>
                <TableHead>Qty</TableHead>
                <TableHead>Unit</TableHead>
                <TableHead>Unit Price</TableHead>
                <TableHead>Total</TableHead>
                <TableHead>Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {pendingItems.map((item, index) => (
                <TableRow key={index}>
                  <TableCell>{existingItems.length + index + 1}</TableCell>
                  <TableCell className="max-w-[200px] truncate">{item.description}</TableCell>
                  <TableCell>{item.quantity.toLocaleString('id-ID')}</TableCell>
                  <TableCell>{item.unit}</TableCell>
                  <TableCell>{formatCurrency(item.estimatedUnitPrice)}</TableCell>
                  <TableCell className="font-medium">
                    {formatCurrency(item.quantity * item.estimatedUnitPrice)}
                  </TableCell>
                  <TableCell>
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => onRemovePendingItem(index)}
                    >
                      Remove
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          <div className="mt-3 flex justify-end">
            <Button
              onClick={onSaveItems}
              isLoading={addLineItems.isPending}
              size="sm"
            >
              Save {pendingItems.length} Item{pendingItems.length > 1 ? 's' : ''}
            </Button>
          </div>
        </div>
      )}

      {/* Add item form */}
      {isEditable && canAddMore && (
        <form
          onSubmit={handleSubmit(onAddItem)}
          className="rounded-md border border-secondary-200 bg-secondary-50 p-4"
          noValidate
        >
          <p className="mb-3 text-sm font-medium text-secondary-700">Add a Line</p>

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
            <Input
              label="Item Code"
              placeholder="Optional"
              error={errors.itemCode?.message}
              {...register('itemCode')}
            />

            <div className="sm:col-span-2">
              <Input
                label="Description"
                placeholder="Item description (required)"
                error={errors.description?.message}
                {...register('description')}
              />
            </div>

            <div className="sm:col-span-3">
              <label className="mb-1 block text-sm font-medium text-secondary-700">
                Specification
              </label>
              <textarea
                className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                rows={2}
                placeholder="Technical specification (optional)"
                {...register('specification')}
              />
              {errors.specification && (
                <p className="mt-1 text-sm text-red-600">{errors.specification.message}</p>
              )}
            </div>

            <Input
              label="Quantity"
              type="number"
              step="0.01"
              min="0.01"
              max="999999999.99"
              placeholder="0.00"
              error={errors.quantity?.message}
              {...register('quantity', { valueAsNumber: true })}
            />

            <Input
              label="Unit"
              placeholder="e.g. pcs, kg, m²"
              error={errors.unit?.message}
              {...register('unit')}
            />

            <Input
              label="Unit Price"
              type="number"
              step="0.01"
              min="0.01"
              max="999999999999.99"
              placeholder="0.00"
              error={errors.estimatedUnitPrice?.message}
              {...register('estimatedUnitPrice', { valueAsNumber: true })}
            />
          </div>

          {lineTotal > 0 && (
            <p className="mt-2 text-sm text-secondary-600">
              Line total: <span className="font-medium">{formatCurrency(lineTotal)}</span>
            </p>
          )}

          <div className="mt-3 flex justify-end">
            <Button type="submit" size="sm" variant="outline">
              Add a Line
            </Button>
          </div>
        </form>
      )}

      {!canAddMore && isEditable && (
        <p className="text-sm text-amber-600">
          Maximum of 200 line items reached.
        </p>
      )}

      {addLineItems.error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          Failed to save line items. Please try again.
        </div>
      )}
    </div>
  );
}
