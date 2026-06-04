import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Select } from '@/components/ui';
import {
  normalizationAdjustmentSchema,
  type NormalizationAdjustmentFormValues,
} from '../schemas/evaluation-schema';
import {
  useNormalizationChecklist,
  useAddNormalizationAdjustment,
  useNormalizationSummary,
} from '../hooks/use-evaluation';
import {
  NORMALIZATION_CATEGORIES,
  NORMALIZATION_CATEGORY_LABELS,
  type NormalizationCategory,
} from '../types';

interface NormalizationFormProps {
  rfqId: string;
}

export function NormalizationForm({ rfqId }: NormalizationFormProps) {
  const [showAddForm, setShowAddForm] = useState(false);

  const { data: checklist, isLoading: checklistLoading } = useNormalizationChecklist(rfqId);
  const { data: summary, isLoading: summaryLoading } = useNormalizationSummary(rfqId);
  const addAdjustment = useAddNormalizationAdjustment(rfqId);

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<NormalizationAdjustmentFormValues>({
    resolver: zodResolver(normalizationAdjustmentSchema),
    defaultValues: {
      bidId: '',
      category: 'missing_delivery_costs',
      description: '',
      amount: 0,
      justification: '',
    },
  });

  const onSubmit = (data: NormalizationAdjustmentFormValues) => {
    addAdjustment.mutate(
      {
        bidId: data.bidId,
        category: data.category,
        description: data.description,
        amount: data.amount,
        justification: data.justification,
      },
      {
        onSuccess: () => {
          reset();
          setShowAddForm(false);
        },
      },
    );
  };

  const vendorOptions = (checklist ?? []).map((item) => ({
    value: item.bidId,
    label: item.vendorName,
  }));

  const categoryOptions = NORMALIZATION_CATEGORIES.map((c) => ({
    value: c.value,
    label: c.label,
  }));

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-lg font-semibold text-secondary-900">
            Quotation Normalization
          </h2>
          <p className="text-sm text-secondary-600">
            Adjust vendor prices to the same scope basis for fair comparison.
          </p>
        </div>
        <Button onClick={() => setShowAddForm(!showAddForm)}>
          {showAddForm ? 'Cancel' : '+ Add Adjustment'}
        </Button>
      </div>

      {/* Scope Comparison Checklist */}
      <div className="space-y-3">
        <h3 className="text-sm font-medium text-secondary-700">Scope Comparison Checklist</h3>

        {checklistLoading ? (
          <div className="animate-pulse space-y-2">
            {[1, 2, 3].map((i) => (
              <div key={i} className="h-12 rounded bg-secondary-100" />
            ))}
          </div>
        ) : checklist && checklist.length > 0 ? (
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b border-secondary-200">
                  <th className="py-2 pr-4 text-left font-medium text-secondary-700">
                    Vendor
                  </th>
                  {NORMALIZATION_CATEGORIES.map((cat) => (
                    <th
                      key={cat.value}
                      className="px-2 py-2 text-center font-medium text-secondary-700"
                      title={cat.label}
                    >
                      <span className="text-xs">{cat.label}</span>
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {checklist.map((item) => (
                  <tr key={item.vendorId} className="border-b border-secondary-100">
                    <td className="py-2 pr-4 font-medium text-secondary-900">
                      {item.vendorName}
                    </td>
                    {NORMALIZATION_CATEGORIES.map((cat) => (
                      <td key={cat.value} className="px-2 py-2 text-center">
                        {item.categories[cat.value as NormalizationCategory] ? (
                          <span className="inline-flex h-5 w-5 items-center justify-center rounded-full bg-amber-100 text-amber-700 text-xs">
                            ⚠
                          </span>
                        ) : (
                          <span className="inline-flex h-5 w-5 items-center justify-center rounded-full bg-green-100 text-green-700 text-xs">
                            ✓
                          </span>
                        )}
                      </td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <div className="rounded-lg border border-dashed border-secondary-300 p-6 text-center">
            <p className="text-sm text-secondary-500">No checklist data available.</p>
          </div>
        )}
      </div>

      {/* Add Adjustment Form */}
      {showAddForm && (
        <form
          onSubmit={handleSubmit(onSubmit)}
          className="rounded-lg border border-primary-200 bg-primary-50 p-4 space-y-4"
          noValidate
        >
          <h3 className="text-sm font-medium text-secondary-800">Add Normalization Adjustment</h3>

          {addAdjustment.error && (
            <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
              Failed to add adjustment. Please check all fields.
            </div>
          )}

          <div className="grid grid-cols-2 gap-4">
            <Select
              label="Vendor"
              options={[{ value: '', label: 'Select vendor...' }, ...vendorOptions]}
              error={errors.bidId?.message}
              {...register('bidId')}
            />

            <Select
              label="Category"
              options={categoryOptions}
              error={errors.category?.message}
              {...register('category')}
            />
          </div>

          <Input
            label="Description"
            placeholder="Describe the adjustment..."
            error={errors.description?.message}
            {...register('description')}
          />

          <div className="grid grid-cols-2 gap-4">
            <Input
              label="Amount (positive = add, negative = deduct)"
              type="number"
              step="0.01"
              placeholder="e.g., 5000000 or -2000000"
              error={errors.amount?.message}
              {...register('amount')}
            />

            <div>
              <label className="mb-1 block text-sm font-medium text-secondary-700">
                Justification (min 10 characters)
              </label>
              <textarea
                className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                rows={2}
                placeholder="Explain why this adjustment is needed..."
                {...register('justification')}
              />
              {errors.justification && (
                <p className="mt-1 text-sm text-red-600">{errors.justification.message}</p>
              )}
            </div>
          </div>

          <div className="flex justify-end gap-3">
            <Button type="button" variant="outline" onClick={() => setShowAddForm(false)}>
              Cancel
            </Button>
            <Button type="submit" isLoading={addAdjustment.isPending}>
              Add Adjustment
            </Button>
          </div>
        </form>
      )}

      {/* Normalization Summary */}
      <div className="space-y-3">
        <h3 className="text-sm font-medium text-secondary-700">Normalization Summary</h3>

        {summaryLoading ? (
          <div className="animate-pulse space-y-2">
            {[1, 2, 3].map((i) => (
              <div key={i} className="h-20 rounded bg-secondary-100" />
            ))}
          </div>
        ) : summary && summary.vendors.length > 0 ? (
          <div className="space-y-3">
            {summary.vendors.map((vendor) => (
              <div
                key={vendor.vendorId}
                className="rounded-lg border border-secondary-200 p-4"
              >
                <div className="flex items-center justify-between mb-2">
                  <h4 className="font-medium text-secondary-900">{vendor.vendorName}</h4>
                  <div className="text-right">
                    <p className="text-xs text-secondary-500">Normalized Price</p>
                    <p className="text-lg font-semibold text-primary-700">
                      {vendor.normalizedPrice.toLocaleString(undefined, {
                        minimumFractionDigits: 2,
                        maximumFractionDigits: 2,
                      })}
                    </p>
                  </div>
                </div>

                <div className="grid grid-cols-3 gap-4 text-sm">
                  <div>
                    <p className="text-secondary-500">Original Price</p>
                    <p className="font-medium text-secondary-900">
                      {vendor.originalPrice.toLocaleString(undefined, {
                        minimumFractionDigits: 2,
                        maximumFractionDigits: 2,
                      })}
                    </p>
                  </div>
                  <div>
                    <p className="text-secondary-500">Total Adjustment</p>
                    <p
                      className={`font-medium ${
                        vendor.totalAdjustment >= 0 ? 'text-red-600' : 'text-green-600'
                      }`}
                    >
                      {vendor.totalAdjustment >= 0 ? '+' : ''}
                      {vendor.totalAdjustment.toLocaleString(undefined, {
                        minimumFractionDigits: 2,
                        maximumFractionDigits: 2,
                      })}
                    </p>
                  </div>
                  <div>
                    <p className="text-secondary-500">Adjustments</p>
                    <p className="font-medium text-secondary-900">
                      {vendor.adjustments.length} item(s)
                    </p>
                  </div>
                </div>

                {/* Adjustment Details */}
                {vendor.adjustments.length > 0 && (
                  <div className="mt-3 border-t border-secondary-100 pt-3">
                    <div className="space-y-1">
                      {vendor.adjustments.map((adj) => (
                        <div
                          key={adj.id}
                          className="flex items-center justify-between text-xs text-secondary-600"
                        >
                          <span>
                            <span className="inline-block rounded bg-secondary-100 px-1.5 py-0.5 mr-1">
                              {NORMALIZATION_CATEGORY_LABELS[adj.category]}
                            </span>
                            {adj.description}
                          </span>
                          <span
                            className={`font-medium ${
                              adj.amount >= 0 ? 'text-red-600' : 'text-green-600'
                            }`}
                          >
                            {adj.amount >= 0 ? '+' : ''}
                            {adj.amount.toLocaleString()}
                          </span>
                        </div>
                      ))}
                    </div>
                  </div>
                )}
              </div>
            ))}
          </div>
        ) : (
          <div className="rounded-lg border border-dashed border-secondary-300 p-6 text-center">
            <p className="text-sm text-secondary-500">
              No normalization adjustments yet. Add adjustments to normalize vendor prices.
            </p>
          </div>
        )}
      </div>
    </div>
  );
}
