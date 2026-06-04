import { useEffect } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Badge, Button, Card, CardHeader, CardTitle, CardContent, Input, Select } from '@/components/ui';
import { useUpdatePaymentStatus } from '../hooks/use-invoices';
import { updatePaymentStatusSchema, type UpdatePaymentStatusFormValues } from '../schemas/invoice-schema';
import { INVOICE_STATUS_SEQUENCE, INVOICE_STATUS_LABELS, INVOICE_STATUS_VARIANTS } from '../types';
import type { InvoiceStatus } from '../types';

interface PaymentStatusTrackerProps {
  invoiceId: string;
  currentStatus: InvoiceStatus;
  canUpdateStatus?: boolean | undefined;
  onStatusUpdated?: (() => void) | undefined;
}

type PaymentStatusUpdate = UpdatePaymentStatusFormValues['status'];
type PaymentStatusOption = {
  value: '' | PaymentStatusUpdate;
  label: string;
};

function getNextStatusOptions(currentStatus: InvoiceStatus): PaymentStatusOption[] {
  const options: PaymentStatusOption[] = [{ value: '', label: 'Select new status...' }];

  if (currentStatus === 'verified') {
    options.push({ value: 'approved_for_payment', label: 'Approved for Payment' });
  }

  if (currentStatus === 'approved_for_payment') {
    options.push({ value: 'paid', label: 'Paid' });
  }

  if (currentStatus !== 'paid') {
    options.push(
      { value: 'rejected', label: 'Rejected' },
      { value: 'on_hold', label: 'On Hold' },
    );
  }

  return options;
}

export function PaymentStatusTracker({
  invoiceId,
  currentStatus,
  canUpdateStatus = false,
  onStatusUpdated,
}: PaymentStatusTrackerProps) {
  const updateStatus = useUpdatePaymentStatus(invoiceId);

  const {
    register,
    handleSubmit,
    watch,
    setValue,
    formState: { errors },
  } = useForm<UpdatePaymentStatusFormValues>({
    resolver: zodResolver(updatePaymentStatusSchema),
    defaultValues: {
      status: currentStatus === 'approved_for_payment' ? 'paid' : 'approved_for_payment',
      notes: '',
      paymentReference: '',
      paymentDate: '',
    },
  });

  const nextStatusOptions = getNextStatusOptions(currentStatus);
  const firstAvailableStatus = nextStatusOptions.find(
    (option): option is PaymentStatusOption & { value: PaymentStatusUpdate } => option.value !== '',
  )?.value;
  const selectedStatus = watch('status');

  useEffect(() => {
    if (firstAvailableStatus) {
      setValue('status', firstAvailableStatus);
    }
  }, [firstAvailableStatus, setValue]);

  const onSubmit = (data: UpdatePaymentStatusFormValues) => {
    updateStatus.mutate(
      {
        status: data.status as InvoiceStatus,
        notes: data.notes,
        paymentReference: data.paymentReference,
        paymentDate: data.paymentDate,
      },
      {
        onSuccess: () => {
          onStatusUpdated?.();
        },
      },
    );
  };

  const currentStepIndex = INVOICE_STATUS_SEQUENCE.indexOf(currentStatus);

  return (
    <Card>
      <CardHeader>
        <CardTitle>Payment Status</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="space-y-4">
          {/* Status Timeline */}
          <div className="flex items-center gap-1 overflow-x-auto pb-2">
            {INVOICE_STATUS_SEQUENCE.map((status, index) => {
              const isActive = index <= currentStepIndex;
              const isCurrent = status === currentStatus;

              return (
                <div key={status} className="flex items-center">
                  <div className="flex flex-col items-center">
                    <div
                      className={`flex h-8 w-8 items-center justify-center rounded-full text-xs font-medium ${
                        isCurrent
                          ? 'bg-primary-600 text-white'
                          : isActive
                            ? 'bg-green-100 text-green-700'
                            : 'bg-secondary-100 text-secondary-400'
                      }`}
                    >
                      {isActive && !isCurrent ? '✓' : index + 1}
                    </div>
                    <span
                      className={`mt-1 text-center text-xs ${
                        isCurrent
                          ? 'font-medium text-primary-700'
                          : isActive
                            ? 'text-green-700'
                            : 'text-secondary-400'
                      }`}
                    >
                      {INVOICE_STATUS_LABELS[status]}
                    </span>
                  </div>
                  {index < INVOICE_STATUS_SEQUENCE.length - 1 && (
                    <div
                      className={`mx-1 h-0.5 w-8 ${
                        index < currentStepIndex ? 'bg-green-300' : 'bg-secondary-200'
                      }`}
                    />
                  )}
                </div>
              );
            })}
          </div>

          {/* Current Status Display */}
          <div className="flex items-center gap-2">
            <span className="text-sm text-secondary-600">Current:</span>
            <Badge variant={INVOICE_STATUS_VARIANTS[currentStatus]}>
              {INVOICE_STATUS_LABELS[currentStatus]}
            </Badge>
          </div>

          {/* Status Update Form */}
          {canUpdateStatus && firstAvailableStatus && (
            <form onSubmit={handleSubmit(onSubmit)} className="space-y-3 border-t border-secondary-200 pt-4" noValidate>
              <h5 className="text-sm font-medium text-secondary-700">Update Payment Status</h5>

              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="mb-1 block text-sm font-medium text-secondary-700">
                    New Status *
                  </label>
                  <Select
                    options={nextStatusOptions}
                    {...register('status')}
                  />
                  {errors.status && (
                    <p className="mt-1 text-sm text-red-600">{errors.status.message}</p>
                  )}
                </div>

                {selectedStatus === 'paid' && (
                  <>
                    <div>
                      <label className="mb-1 block text-sm font-medium text-secondary-700">
                        Payment Reference
                      </label>
                      <Input {...register('paymentReference')} placeholder="Transfer ref no." />
                      {errors.paymentReference && (
                        <p className="mt-1 text-sm text-red-600">{errors.paymentReference.message}</p>
                      )}
                    </div>
                    <div>
                      <label className="mb-1 block text-sm font-medium text-secondary-700">
                        Payment Date
                      </label>
                      <Input type="date" {...register('paymentDate')} />
                    </div>
                  </>
                )}

                <div className="col-span-2">
                  <label className="mb-1 block text-sm font-medium text-secondary-700">
                    Notes
                  </label>
                  <textarea
                    {...register('notes')}
                    className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                    rows={2}
                    placeholder="Optional notes..."
                  />
                  {errors.notes && (
                    <p className="mt-1 text-sm text-red-600">{errors.notes.message}</p>
                  )}
                </div>
              </div>

              <Button type="submit" size="sm" isLoading={updateStatus.isPending}>
                Update Status
              </Button>

              {updateStatus.isError && (
                <p className="text-sm text-red-600">
                  Failed to update payment status. Please try again.
                </p>
              )}
            </form>
          )}
        </div>
      </CardContent>
    </Card>
  );
}
