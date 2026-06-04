import { useState, useMemo } from 'react';
import { useForm, useFieldArray } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Card, CardContent, CardHeader, CardTitle } from '@/components/ui';
import { parseValidDate } from '@/lib/utils';
import { bidFormSchema, type BidFormValues } from '../schemas/bid-schema';
import { useSubmitBid, useUpdateBid, useWithdrawBid } from '../hooks/use-bids';
import { DeadlineCountdown } from './deadline-countdown';
import { BidConfirmation } from './bid-confirmation';
import { WithdrawBidDialog } from './withdraw-bid-dialog';
import type { Bid, RfqDetail, BidSubmitRequest } from '../types';

interface BidSubmissionFormProps {
  rfq: RfqDetail;
  existingBid?: Bid | undefined;
}

export function BidSubmissionForm({ rfq, existingBid }: BidSubmissionFormProps) {
  const [showWithdrawDialog, setShowWithdrawDialog] = useState(false);
  const [submissionResult, setSubmissionResult] = useState<{
    referenceNumber: string;
    submittedAt: string;
  } | null>(null);

  const isDeadlinePassed = useMemo(() => {
    const deadline = parseValidDate(rfq.submissionDeadline);
    return deadline ? deadline.getTime() < Date.now() : false;
  }, [rfq.submissionDeadline]);
  const isSubmitted = existingBid?.status === 'submitted';
  const isLocked = existingBid?.status === 'locked';
  const isWithdrawn = existingBid?.status === 'withdrawn';
  const canEdit = !isDeadlinePassed && !isLocked;
  const canSubmit = !isDeadlinePassed && !isLocked;
  const canWithdraw = !isDeadlinePassed && isSubmitted;

  const submitBid = useSubmitBid(rfq.id);
  const updateBid = useUpdateBid(rfq.id, existingBid?.id ?? '');
  const withdrawBid = useWithdrawBid(rfq.id, existingBid?.id ?? '');

  const defaultItems = rfq.items.map((item) => {
    const existingItem = existingBid?.items.find((bi) => bi.rfqItemId === item.id);
    return {
      rfqItemId: item.id,
      unitPrice: existingItem?.unitPrice ?? 0,
      quantity: existingItem?.quantity ?? item.quantity,
    };
  });

  const {
    register,
    handleSubmit,
    control,
    watch,
    formState: { errors, isDirty },
  } = useForm<BidFormValues>({
    resolver: zodResolver(bidFormSchema),
    defaultValues: {
      technicalResponse: existingBid?.technicalResponse ?? '',
      items: defaultItems,
      totalPrice: existingBid?.totalPrice ?? 0,
      discountPercentage: existingBid?.discountPercentage ?? undefined,
      taxAmount: existingBid?.taxAmount ?? undefined,
      deliveryDays: existingBid?.deliveryDays ?? 0,
      paymentTerms: existingBid?.paymentTerms ?? '',
      warrantyMonths: existingBid?.warrantyMonths ?? undefined,
      validityDays: existingBid?.validityDays ?? 30,
      deviationStatement: existingBid?.deviationStatement ?? '',
    },
  });

  const { fields } = useFieldArray({ control, name: 'items' });
  const watchedItems = watch('items');

  const calculatedTotal = useMemo(() => {
    return watchedItems.reduce((sum, item) => sum + (item.unitPrice * item.quantity), 0);
  }, [watchedItems]);

  function buildPayload(data: BidFormValues): BidSubmitRequest {
    return {
      technical_response: data.technicalResponse,
      items: data.items.map((item) => ({
        rfq_item_id: item.rfqItemId,
        unit_price: item.unitPrice,
        quantity: item.quantity,
      })),
      total_price: data.totalPrice,
      discount_percentage: data.discountPercentage,
      tax_amount: data.taxAmount,
      delivery_days: data.deliveryDays,
      payment_terms: data.paymentTerms || undefined,
      warranty_months: data.warrantyMonths,
      validity_days: data.validityDays,
      deviation_statement: data.deviationStatement || undefined,
    };
  }

  const handleSaveDraft = (data: BidFormValues) => {
    const payload = buildPayload(data);

    if (existingBid) {
      updateBid.mutate({ ...payload, status: 'draft' });
    } else {
      submitBid.mutate(payload, {
        onSuccess: () => {
          // Draft saved, no confirmation needed
        },
      });
    }
  };

  const handleSubmitBid = (data: BidFormValues) => {
    const payload = buildPayload(data);

    if (existingBid && existingBid.status === 'draft') {
      updateBid.mutate(
        { ...payload, status: 'submitted' },
        {
          onSuccess: (bid) => {
            setSubmissionResult({
              referenceNumber: bid.referenceNumber,
              submittedAt: bid.submittedAt ?? new Date().toISOString(),
            });
          },
        },
      );
    } else {
      submitBid.mutate(payload, {
        onSuccess: (result) => {
          setSubmissionResult({
            referenceNumber: result.reference_number,
            submittedAt: result.submitted_at,
          });
        },
      });
    }
  };

  const handleWithdraw = () => {
    withdrawBid.mutate(undefined, {
      onSuccess: () => {
        setShowWithdrawDialog(false);
      },
    });
  };

  // Show confirmation after successful submission
  if (submissionResult) {
    return (
      <BidConfirmation
        referenceNumber={submissionResult.referenceNumber}
        submittedAt={submissionResult.submittedAt}
        rfqTitle={rfq.title}
        onClose={() => setSubmissionResult(null)}
      />
    );
  }

  const isSaving = submitBid.isPending || updateBid.isPending;

  return (
    <div className="space-y-6">
      {/* Deadline Countdown */}
      <DeadlineCountdown deadline={rfq.submissionDeadline} />

      {/* Status Banner */}
      {isSubmitted && !isDeadlinePassed && (
        <div className="rounded-md bg-green-50 px-4 py-3 text-sm text-green-700" role="status">
          <span className="font-medium">Bid submitted.</span> You can withdraw and resubmit before the deadline.
        </div>
      )}
      {isLocked && (
        <div className="rounded-md bg-secondary-50 px-4 py-3 text-sm text-secondary-700" role="status">
          <span className="font-medium">Bid locked.</span> The submission deadline has passed. No modifications allowed.
        </div>
      )}
      {isWithdrawn && !isDeadlinePassed && (
        <div className="rounded-md bg-amber-50 px-4 py-3 text-sm text-amber-700" role="status">
          <span className="font-medium">Bid withdrawn.</span> You can submit a new bid before the deadline.
        </div>
      )}

      {/* Error Display */}
      {(submitBid.error || updateBid.error) && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          {isDeadlinePassed
            ? 'The submission deadline has passed. No further modifications are allowed.'
            : 'Failed to save bid. Please try again.'}
        </div>
      )}

      {/* Bid Form */}
      <form className="space-y-6" noValidate>
        {/* Technical Response */}
        <Card>
          <CardHeader>
            <CardTitle>Technical Response</CardTitle>
          </CardHeader>
          <CardContent>
            <div>
              <label htmlFor="technicalResponse" className="mb-1 block text-sm font-medium text-secondary-700">
                Technical Response <span className="text-red-500">*</span>
              </label>
              <textarea
                id="technicalResponse"
                className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500 disabled:bg-secondary-50 disabled:text-secondary-500"
                rows={6}
                placeholder="Describe your technical approach, methodology, and capabilities..."
                disabled={!canEdit}
                {...register('technicalResponse')}
              />
              {errors.technicalResponse && (
                <p className="mt-1 text-sm text-red-600" role="alert">{errors.technicalResponse.message}</p>
              )}
            </div>
          </CardContent>
        </Card>

        {/* Line Items Pricing */}
        <Card>
          <CardHeader>
            <CardTitle>Item Pricing</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b border-secondary-200 text-left">
                    <th className="pb-2 pr-4 font-medium text-secondary-700">Item</th>
                    <th className="pb-2 pr-4 font-medium text-secondary-700">Qty</th>
                    <th className="pb-2 pr-4 font-medium text-secondary-700">Unit</th>
                    <th className="pb-2 pr-4 font-medium text-secondary-700">Unit Price *</th>
                    <th className="pb-2 font-medium text-secondary-700">Subtotal</th>
                  </tr>
                </thead>
                <tbody>
                  {fields.map((field, index) => {
                    const rfqItem = rfq.items.find((i) => i.id === field.rfqItemId);
                    const itemUnitPrice = watchedItems[index]?.unitPrice ?? 0;
                    const itemQty = watchedItems[index]?.quantity ?? 0;
                    const subtotal = itemUnitPrice * itemQty;

                    return (
                      <tr key={field.id} className="border-b border-secondary-100">
                        <td className="py-3 pr-4">
                          <div>
                            <p className="font-medium text-secondary-900">{rfqItem?.description ?? 'Item'}</p>
                            {rfqItem?.specification && (
                              <p className="text-xs text-secondary-500">{rfqItem.specification}</p>
                            )}
                          </div>
                          <input type="hidden" {...register(`items.${index}.rfqItemId`)} />
                        </td>
                        <td className="py-3 pr-4">
                          <input
                            type="number"
                            step="0.01"
                            className="w-24 rounded-md border border-secondary-300 px-2 py-1 text-sm disabled:bg-secondary-50"
                            disabled={!canEdit}
                            {...register(`items.${index}.quantity`, { valueAsNumber: true })}
                          />
                          {errors.items?.[index]?.quantity && (
                            <p className="mt-1 text-xs text-red-600">{errors.items[index]?.quantity?.message}</p>
                          )}
                        </td>
                        <td className="py-3 pr-4 text-secondary-600">{rfqItem?.unit ?? '-'}</td>
                        <td className="py-3 pr-4">
                          <input
                            type="number"
                            step="0.01"
                            className="w-32 rounded-md border border-secondary-300 px-2 py-1 text-sm disabled:bg-secondary-50"
                            placeholder="0.00"
                            disabled={!canEdit}
                            {...register(`items.${index}.unitPrice`, { valueAsNumber: true })}
                          />
                          {errors.items?.[index]?.unitPrice && (
                            <p className="mt-1 text-xs text-red-600">{errors.items[index]?.unitPrice?.message}</p>
                          )}
                        </td>
                        <td className="py-3 font-medium text-secondary-900">
                          {subtotal.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
                <tfoot>
                  <tr>
                    <td colSpan={4} className="pt-3 text-right font-medium text-secondary-700">
                      Calculated Total:
                    </td>
                    <td className="pt-3 font-semibold text-secondary-900">
                      {calculatedTotal.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}
                    </td>
                  </tr>
                </tfoot>
              </table>
            </div>
            {errors.items?.message && (
              <p className="mt-2 text-sm text-red-600" role="alert">{errors.items.message}</p>
            )}
          </CardContent>
        </Card>

        {/* Commercial Terms */}
        <Card>
          <CardHeader>
            <CardTitle>Commercial Terms</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
              <Input
                label="Total Price *"
                type="number"
                step="0.01"
                placeholder="0.00"
                error={errors.totalPrice?.message}
                disabled={!canEdit}
                helperText="Final bid price including all adjustments"
                {...register('totalPrice', { valueAsNumber: true })}
              />

              <Input
                label="Discount (%)"
                type="number"
                step="0.01"
                placeholder="0.00"
                error={errors.discountPercentage?.message}
                disabled={!canEdit}
                {...register('discountPercentage', { valueAsNumber: true })}
              />

              <Input
                label="Tax Amount"
                type="number"
                step="0.01"
                placeholder="0.00"
                error={errors.taxAmount?.message}
                disabled={!canEdit}
                {...register('taxAmount', { valueAsNumber: true })}
              />

              <Input
                label="Delivery Days *"
                type="number"
                step="1"
                placeholder="e.g. 30"
                error={errors.deliveryDays?.message}
                disabled={!canEdit}
                helperText="Calendar days from PO issuance"
                {...register('deliveryDays', { valueAsNumber: true })}
              />

              <Input
                label="Warranty (Months)"
                type="number"
                step="1"
                placeholder="e.g. 12"
                error={errors.warrantyMonths?.message}
                disabled={!canEdit}
                {...register('warrantyMonths', { valueAsNumber: true })}
              />

              <Input
                label="Validity Period (Days) *"
                type="number"
                step="1"
                placeholder="Minimum 30"
                error={errors.validityDays?.message}
                disabled={!canEdit}
                helperText="Minimum 30 calendar days"
                {...register('validityDays', { valueAsNumber: true })}
              />
            </div>

            <div className="mt-4">
              <label htmlFor="paymentTerms" className="mb-1 block text-sm font-medium text-secondary-700">
                Payment Terms
              </label>
              <textarea
                id="paymentTerms"
                className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500 disabled:bg-secondary-50 disabled:text-secondary-500"
                rows={3}
                placeholder="e.g. 30 days after invoice, 50% advance + 50% on delivery..."
                disabled={!canEdit}
                {...register('paymentTerms')}
              />
              {errors.paymentTerms && (
                <p className="mt-1 text-sm text-red-600">{errors.paymentTerms.message}</p>
              )}
            </div>
          </CardContent>
        </Card>

        {/* Deviation Statement */}
        <Card>
          <CardHeader>
            <CardTitle>Deviation Statement</CardTitle>
          </CardHeader>
          <CardContent>
            <div>
              <label htmlFor="deviationStatement" className="mb-1 block text-sm font-medium text-secondary-700">
                Deviations from RFQ Scope
              </label>
              <textarea
                id="deviationStatement"
                className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500 disabled:bg-secondary-50 disabled:text-secondary-500"
                rows={4}
                placeholder="List any deviations from the RFQ requirements, alternative specifications, or exclusions..."
                disabled={!canEdit}
                {...register('deviationStatement')}
              />
              {errors.deviationStatement && (
                <p className="mt-1 text-sm text-red-600">{errors.deviationStatement.message}</p>
              )}
            </div>
          </CardContent>
        </Card>

        {/* Action Buttons */}
        {canEdit && (
          <div className="flex flex-wrap items-center justify-between gap-3 border-t border-secondary-200 pt-4">
            <div>
              {canWithdraw && (
                <Button
                  type="button"
                  variant="danger"
                  onClick={() => setShowWithdrawDialog(true)}
                  disabled={isSaving}
                >
                  Withdraw Bid
                </Button>
              )}
            </div>
            <div className="flex gap-3">
              {canSubmit && (
                <Button
                  type="button"
                  variant="outline"
                  onClick={handleSubmit(handleSaveDraft)}
                  isLoading={isSaving}
                  disabled={!isDirty && !!existingBid}
                >
                  Save Draft
                </Button>
              )}
              {canSubmit && (
                <Button
                  type="button"
                  onClick={handleSubmit(handleSubmitBid)}
                  isLoading={isSaving}
                >
                  Submit Bid
                </Button>
              )}
            </div>
          </div>
        )}
      </form>

      {/* Withdraw Dialog */}
      <WithdrawBidDialog
        isOpen={showWithdrawDialog}
        onClose={() => setShowWithdrawDialog(false)}
        onConfirm={handleWithdraw}
        isLoading={withdrawBid.isPending}
        rfqTitle={rfq.title}
      />
    </div>
  );
}
