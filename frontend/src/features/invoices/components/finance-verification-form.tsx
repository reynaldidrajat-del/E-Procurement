import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Card, CardHeader, CardTitle, CardContent } from '@/components/ui';
import { useVerifyInvoice } from '../hooks/use-invoices';
import { verifyInvoiceSchema, type VerifyInvoiceFormValues } from '../schemas/invoice-schema';

interface FinanceVerificationFormProps {
  invoiceId: string;
  invoiceNumber: string;
  onSuccess: () => void;
}

export function FinanceVerificationForm({
  invoiceId,
  invoiceNumber,
  onSuccess,
}: FinanceVerificationFormProps) {
  const verifyInvoice = useVerifyInvoice(invoiceId);
  const [action, setAction] = useState<'approve' | 'reject' | null>(null);

  const {
    register,
    handleSubmit,
    setValue,
    formState: { errors },
  } = useForm<VerifyInvoiceFormValues>({
    resolver: zodResolver(verifyInvoiceSchema),
    defaultValues: {
      approved: true,
      notes: '',
      rejectionReason: '',
    },
  });

  const handleApprove = () => {
    setAction('approve');
    setValue('approved', true);
  };

  const handleReject = () => {
    setAction('reject');
    setValue('approved', false);
  };

  const onSubmit = (data: VerifyInvoiceFormValues) => {
    verifyInvoice.mutate(
      {
        approved: data.approved,
        notes: data.notes,
        rejectionReason: data.rejectionReason,
      },
      { onSuccess },
    );
  };

  return (
    <Card>
      <CardHeader>
        <CardTitle>Finance Verification</CardTitle>
      </CardHeader>
      <CardContent>
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
          <p className="text-sm text-secondary-600">
            Verify invoice <span className="font-mono font-medium">{invoiceNumber}</span> for
            payment processing. Ensure all supporting documents are valid and the three-way
            match has passed.
          </p>

          {/* Action Selection */}
          {action === null && (
            <div className="flex gap-3">
              <Button type="button" onClick={handleApprove}>
                Approve for Payment
              </Button>
              <Button type="button" variant="outline" onClick={handleReject}>
                Reject
              </Button>
            </div>
          )}

          {/* Approval Notes */}
          {action === 'approve' && (
            <div className="space-y-3">
              <div className="rounded-md bg-green-50 p-3">
                <p className="text-sm font-medium text-green-800">
                  Approving invoice for payment
                </p>
              </div>
              <div>
                <label className="mb-1 block text-sm font-medium text-secondary-700">
                  Notes (optional)
                </label>
                <textarea
                  {...register('notes')}
                  className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                  rows={3}
                  placeholder="Any additional notes..."
                />
                {errors.notes && (
                  <p className="mt-1 text-sm text-red-600">{errors.notes.message}</p>
                )}
              </div>
              <div className="flex gap-3">
                <Button type="submit" isLoading={verifyInvoice.isPending}>
                  Confirm Approval
                </Button>
                <Button type="button" variant="ghost" onClick={() => setAction(null)}>
                  Back
                </Button>
              </div>
            </div>
          )}

          {/* Rejection Reason */}
          {action === 'reject' && (
            <div className="space-y-3">
              <div className="rounded-md bg-red-50 p-3">
                <p className="text-sm font-medium text-red-800">
                  Rejecting invoice
                </p>
              </div>
              <div>
                <label className="mb-1 block text-sm font-medium text-secondary-700">
                  Rejection Reason *
                </label>
                <textarea
                  {...register('rejectionReason')}
                  className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                  rows={3}
                  placeholder="Provide reason for rejection (min 10 characters)..."
                />
                {errors.rejectionReason && (
                  <p className="mt-1 text-sm text-red-600">{errors.rejectionReason.message}</p>
                )}
              </div>
              <div>
                <label className="mb-1 block text-sm font-medium text-secondary-700">
                  Notes (optional)
                </label>
                <textarea
                  {...register('notes')}
                  className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                  rows={2}
                  placeholder="Additional notes..."
                />
              </div>
              <div className="flex gap-3">
                <Button type="submit" variant="outline" isLoading={verifyInvoice.isPending}>
                  Confirm Rejection
                </Button>
                <Button type="button" variant="ghost" onClick={() => setAction(null)}>
                  Back
                </Button>
              </div>
            </div>
          )}

          {verifyInvoice.isError && (
            <p className="text-sm text-red-600">
              Failed to verify invoice. Please try again.
            </p>
          )}
        </form>
      </CardContent>
    </Card>
  );
}
