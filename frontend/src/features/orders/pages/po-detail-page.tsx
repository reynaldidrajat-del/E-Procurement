import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Modal } from '@/components/ui';
import {
  DocumentSection,
  PageHeader,
  WorkflowStageBar,
} from '@/components/shared/operational-layout';
import { formatLocaleDate } from '@/lib/utils';
import {
  usePurchaseOrder,
  usePOLineItems,
  useIssuePO,
  useCancelPO,
} from '../hooks/use-purchase-orders';
import { POStatusBadge } from '../components/po-status-badge';
import { POLineItemsTable } from '../components/po-line-items-table';
import { cancelPOSchema, type CancelPOFormValues } from '../schemas/purchase-order-schema';

interface PODetailPageProps {
  poId: string;
  onBack: () => void;
}

const poWorkflowStages = [
  { label: 'Draft', value: 'draft' },
  { label: 'Issued', value: 'issued' },
  { label: 'Acknowledged', value: 'acknowledged' },
  { label: 'Received', value: 'received' },
  { label: 'Invoiced', value: 'invoiced' },
  { label: 'Closed', value: 'closed' },
];

export function PODetailPage({ poId, onBack }: PODetailPageProps) {
  const [showCancelModal, setShowCancelModal] = useState(false);

  const { data: po, isLoading: poLoading } = usePurchaseOrder(poId);
  const { data: lineItems, isLoading: itemsLoading } = usePOLineItems(poId);

  const issuePO = useIssuePO(poId);
  const cancelPO = useCancelPO(poId);

  const {
    register,
    handleSubmit: handleCancelSubmit,
    formState: { errors: cancelErrors },
    reset: resetCancelForm,
  } = useForm<CancelPOFormValues>({
    resolver: zodResolver(cancelPOSchema),
    defaultValues: { reason: '' },
  });

  const canIssue = po?.status === 'draft';
  const canCancel =
    po?.status === 'draft' || po?.status === 'issued' || po?.status === 'acknowledged';

  const handleIssuePO = () => {
    issuePO.mutate(undefined);
  };

  const onCancelSubmit = (data: CancelPOFormValues) => {
    cancelPO.mutate(
      { reason: data.reason },
      {
        onSuccess: () => {
          setShowCancelModal(false);
          resetCancelForm();
        },
      },
    );
  };

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: po?.currency ?? 'IDR',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0,
    }).format(value);
  };

  if (poLoading) {
    return (
      <div className="flex justify-center py-12">
        <div className="h-8 w-8 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
      </div>
    );
  }

  if (!po) {
    return (
      <div className="py-12 text-center">
        <p className="text-secondary-600">Purchase order not found.</p>
        <Button variant="outline" className="mt-4" onClick={onBack}>
          Back to List
        </Button>
      </div>
    );
  }

  return (
    <div className="w-full">
      <PageHeader
        eyebrow="Purchase / Goods Order / Purchase Orders"
        title={po.poNumber}
        description="Controlled supplier order with line acknowledgement, receiving, invoice, and closure tracking."
        meta={
          <>
            <POStatusBadge status={po.status} />
            <span className="text-sm text-secondary-600">
              Created {formatLocaleDate(po.createdAt)}
            </span>
            {po.vendorName && (
              <span className="text-sm text-secondary-600">Vendor: {po.vendorName}</span>
            )}
          </>
        }
        actions={
          <>
            <Button variant="ghost" onClick={onBack}>
              Back to List
            </Button>
            <Button variant="outline">Print PO</Button>
            {canIssue && (
              <Button
                onClick={handleIssuePO}
                isLoading={issuePO.isPending}
                className="bg-amber-500 text-slate-950 hover:bg-amber-400 focus:ring-amber-500"
              >
                Issue PO
              </Button>
            )}
            {canCancel && (
              <Button variant="outline" onClick={() => setShowCancelModal(true)}>
                Cancel PO
              </Button>
            )}
          </>
        }
      />

      <div className="mb-6">
        <WorkflowStageBar current={po.status} stages={poWorkflowStages} />
      </div>

      {issuePO.isError && (
        <div className="mb-6 rounded-md border border-red-200 bg-red-50 p-4">
          <p className="text-sm font-medium text-red-800">
            Failed to issue PO. Please check budget availability.
          </p>
        </div>
      )}

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
        <div className="space-y-6 lg:col-span-2">
          <DocumentSection
            title="Order Header"
            description="Supplier, project, RFQ, award, and commercial terms."
          >
            <dl className="grid grid-cols-2 gap-x-4 gap-y-2 text-sm">
              <dt className="text-secondary-600">Vendor</dt>
              <dd className="font-medium">{po.vendorName ?? '-'}</dd>
              <dt className="text-secondary-600">Project</dt>
              <dd className="font-medium">{po.projectCode ?? '-'}</dd>
              <dt className="text-secondary-600">RFQ Reference</dt>
              <dd className="font-mono">{po.rfqNumber ?? '-'}</dd>
              <dt className="text-secondary-600">Award Reference</dt>
              <dd className="font-mono">{po.awardReference ?? '-'}</dd>
              <dt className="text-secondary-600">Total Value</dt>
              <dd className="font-medium">{formatCurrency(po.totalValue)}</dd>
              <dt className="text-secondary-600">Tax</dt>
              <dd className="font-medium">{formatCurrency(po.taxAmount)}</dd>
              <dt className="text-secondary-600">Grand Total</dt>
              <dd className="font-semibold text-primary-700">{formatCurrency(po.grandTotal)}</dd>
              <dt className="text-secondary-600">Payment Terms</dt>
              <dd>{po.paymentTerms ?? '-'}</dd>
              <dt className="text-secondary-600">Warranty</dt>
              <dd>{po.warrantyMonths ? `${po.warrantyMonths} months` : '-'}</dd>
              <dt className="text-secondary-600">Retention</dt>
              <dd>
                {po.retentionPercentage !== undefined ? `${po.retentionPercentage}%` : '-'}
              </dd>
              <dt className="text-secondary-600">Delivery Schedule</dt>
              <dd>{po.deliverySchedule ?? '-'}</dd>
            </dl>
          </DocumentSection>

          <DocumentSection
            title="Purchase Order Lines"
            description="Line details committed to supplier and used by receiving and invoice matching."
          >
            {itemsLoading ? (
              <div className="flex justify-center py-4">
                <div className="h-5 w-5 animate-spin rounded-full border-2 border-primary-600 border-t-transparent" />
              </div>
            ) : (
              <POLineItemsTable lineItems={lineItems ?? []} currency={po.currency} />
            )}
          </DocumentSection>
        </div>

        <div className="space-y-4">
          <DocumentSection title="Document Timeline">
            <div className="space-y-2 text-sm">
              <div className="flex justify-between gap-3">
                <span className="text-secondary-500">Created</span>
                <span>{formatLocaleDate(po.createdAt)}</span>
              </div>
              {po.issuedAt && (
                <div className="flex justify-between gap-3">
                  <span className="text-secondary-500">Issued</span>
                  <span>{formatLocaleDate(po.issuedAt)}</span>
                </div>
              )}
              {po.acknowledgedAt && (
                <div className="flex justify-between gap-3">
                  <span className="text-secondary-500">Acknowledged</span>
                  <span>{formatLocaleDate(po.acknowledgedAt)}</span>
                </div>
              )}
              {po.cancelledAt && (
                <div className="flex justify-between gap-3">
                  <span className="text-red-500">Cancelled</span>
                  <span className="text-red-600">{formatLocaleDate(po.cancelledAt)}</span>
                </div>
              )}
            </div>
          </DocumentSection>

          {po.status === 'cancelled' && po.cancellationReason && (
            <DocumentSection title="Cancellation Reason">
              <p className="text-sm text-secondary-700">{po.cancellationReason}</p>
            </DocumentSection>
          )}
        </div>
      </div>

      <Modal
        isOpen={showCancelModal}
        onClose={() => setShowCancelModal(false)}
        title="Cancel Purchase Order"
        size="md"
      >
        <form onSubmit={handleCancelSubmit(onCancelSubmit)} className="space-y-4" noValidate>
          <p className="text-sm text-secondary-600">
            Please provide a reason for cancellation. The PO value will be deducted from committed cost and the vendor will be notified.
          </p>

          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Cancellation Reason
            </label>
            <textarea
              className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
              rows={4}
              placeholder="Enter cancellation reason..."
              {...register('reason')}
            />
            {cancelErrors.reason && (
              <p className="mt-1 text-sm text-red-600">{cancelErrors.reason.message}</p>
            )}
          </div>

          <div className="flex justify-end gap-3">
            <Button type="button" variant="outline" onClick={() => setShowCancelModal(false)}>
              Keep PO
            </Button>
            <Button type="submit" isLoading={cancelPO.isPending}>
              Cancel PO
            </Button>
          </div>
        </form>
      </Modal>
    </div>
  );
}
