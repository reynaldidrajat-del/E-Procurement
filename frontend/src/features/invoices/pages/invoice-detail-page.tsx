import { Button, Card, CardHeader, CardTitle, CardContent } from '@/components/ui';
import { formatLocaleDate } from '@/lib/utils';
import { useInvoice } from '../hooks/use-invoices';
import { InvoiceStatusBadge } from '../components/invoice-status-badge';
import { ThreeWayMatchDisplay } from '../components/three-way-match-display';
import { FinanceVerificationForm } from '../components/finance-verification-form';
import { PaymentStatusTracker } from '../components/payment-status-tracker';
import { InvoiceNotifications } from '../components/invoice-notifications';

interface InvoiceDetailPageProps {
  invoiceId: string;
  onBack: () => void;
  /** Whether the current user is Finance and can verify */
  canVerify?: boolean | undefined;
  /** Whether the current user can update payment status */
  canUpdatePayment?: boolean | undefined;
  /** Whether the current user can trigger three-way match */
  canTriggerMatch?: boolean | undefined;
}

export function InvoiceDetailPage({
  invoiceId,
  onBack,
  canVerify = false,
  canUpdatePayment = false,
  canTriggerMatch = false,
}: InvoiceDetailPageProps) {
  const { data: invoice, isLoading, refetch } = useInvoice(invoiceId);

  if (isLoading) {
    return (
      <div className="flex justify-center py-12">
        <div className="h-8 w-8 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
      </div>
    );
  }

  if (!invoice) {
    return (
      <div className="space-y-4">
        <Button variant="ghost" onClick={onBack}>← Back to Invoices</Button>
        <p className="text-center text-secondary-500">Invoice not found.</p>
      </div>
    );
  }

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: invoice.currency,
      minimumFractionDigits: 0,
      maximumFractionDigits: 2,
    }).format(value);
  };

  const showVerification =
    canVerify && invoice.status === 'pending_verification';

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-4">
          <Button variant="ghost" onClick={onBack}>← Back</Button>
          <div>
            <h1 className="text-xl font-semibold text-secondary-900">
              Invoice {invoice.invoiceNumber}
            </h1>
            <p className="text-sm text-secondary-500">
              {invoice.vendorName ?? 'Unknown Vendor'}
            </p>
          </div>
        </div>
        <InvoiceStatusBadge status={invoice.status} />
      </div>

      {/* Invoice Details */}
      <Card>
        <CardHeader>
          <CardTitle>Invoice Details</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-2 gap-4 md:grid-cols-3">
            <div>
              <p className="text-xs font-medium uppercase text-secondary-500">Invoice Number</p>
              <p className="text-sm font-mono text-secondary-900">{invoice.invoiceNumber}</p>
            </div>
            <div>
              <p className="text-xs font-medium uppercase text-secondary-500">Type</p>
              <p className="text-sm capitalize text-secondary-900">{invoice.invoiceType}</p>
            </div>
            <div>
              <p className="text-xs font-medium uppercase text-secondary-500">Invoice Date</p>
              <p className="text-sm text-secondary-900">
                {formatLocaleDate(invoice.invoiceDate)}
              </p>
            </div>
            {invoice.dueDate && (
              <div>
                <p className="text-xs font-medium uppercase text-secondary-500">Due Date</p>
                <p className="text-sm text-secondary-900">
                  {formatLocaleDate(invoice.dueDate)}
                </p>
              </div>
            )}
            <div>
              <p className="text-xs font-medium uppercase text-secondary-500">PO Reference</p>
              <p className="text-sm font-mono text-secondary-900">
                {invoice.poNumber ?? '—'}
              </p>
            </div>
            <div>
              <p className="text-xs font-medium uppercase text-secondary-500">Contract Reference</p>
              <p className="text-sm font-mono text-secondary-900">
                {invoice.contractNumber ?? '—'}
              </p>
            </div>
            {invoice.taxInvoiceNumber && (
              <div>
                <p className="text-xs font-medium uppercase text-secondary-500">Tax Invoice No.</p>
                <p className="text-sm font-mono text-secondary-900">{invoice.taxInvoiceNumber}</p>
              </div>
            )}
          </div>

          {/* Financial Summary */}
          <div className="mt-4 border-t border-secondary-200 pt-4">
            <div className="grid grid-cols-3 gap-4">
              <div>
                <p className="text-xs font-medium uppercase text-secondary-500">Subtotal</p>
                <p className="text-sm font-medium text-secondary-900">
                  {formatCurrency(invoice.subtotal)}
                </p>
              </div>
              <div>
                <p className="text-xs font-medium uppercase text-secondary-500">Tax</p>
                <p className="text-sm font-medium text-secondary-900">
                  {formatCurrency(invoice.taxAmount)}
                </p>
              </div>
              <div>
                <p className="text-xs font-medium uppercase text-secondary-500">Total Value</p>
                <p className="text-lg font-semibold text-secondary-900">
                  {formatCurrency(invoice.totalValue)}
                </p>
              </div>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* Attachments */}
      {invoice.attachments.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle>Supporting Documents ({invoice.attachments.length})</CardTitle>
          </CardHeader>
          <CardContent>
            <ul className="space-y-2">
              {invoice.attachments.map((attachment) => (
                <li
                  key={attachment.id}
                  className="flex items-center justify-between rounded-md border border-secondary-200 px-3 py-2"
                >
                  <div className="flex items-center gap-2">
                    <span className="text-sm text-secondary-700">{attachment.fileName}</span>
                    <span className="text-xs text-secondary-400">
                      ({(attachment.fileSize / (1024 * 1024)).toFixed(1)} MB)
                    </span>
                  </div>
                  <span className="text-xs text-secondary-500">
                    {formatLocaleDate(attachment.uploadedAt)}
                  </span>
                </li>
              ))}
            </ul>
          </CardContent>
        </Card>
      )}

      {/* Three-Way Match */}
      <ThreeWayMatchDisplay
        invoiceId={invoiceId}
        matchResult={invoice.matchResult}
        canTriggerMatch={canTriggerMatch}
      />

      {/* Payment Status Tracker */}
      <PaymentStatusTracker
        invoiceId={invoiceId}
        currentStatus={invoice.status}
        canUpdateStatus={canUpdatePayment}
        onStatusUpdated={() => void refetch()}
      />

      {/* Finance Verification */}
      {showVerification && (
        <FinanceVerificationForm
          invoiceId={invoiceId}
          invoiceNumber={invoice.invoiceNumber}
          onSuccess={() => void refetch()}
        />
      )}

      {/* Rejection Info */}
      {invoice.status === 'rejected' && invoice.rejectionReason && (
        <Card>
          <CardHeader>
            <CardTitle>Rejection Details</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="rounded-md bg-red-50 p-3">
              <p className="text-sm text-red-800">{invoice.rejectionReason}</p>
            </div>
          </CardContent>
        </Card>
      )}

      {/* Notifications */}
      <InvoiceNotifications />
    </div>
  );
}
