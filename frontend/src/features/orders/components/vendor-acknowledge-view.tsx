import { useState } from 'react';
import { Button, Card, CardContent } from '@/components/ui';
import { SupplierCollaborationPanel } from '@/features/supplier-collaboration/components/supplier-collaboration-panel';
import { formatLocaleDate, formatLocaleDateTime } from '@/lib/utils';
import { useAcknowledgePO } from '../hooks/use-purchase-orders';
import { POStatusBadge } from './po-status-badge';
import { POLineItemsTable } from './po-line-items-table';
import type { PurchaseOrder, POLineItem } from '../types';

interface VendorAcknowledgeViewProps {
  po: PurchaseOrder;
  lineItems: POLineItem[];
}

export function VendorAcknowledgeView({ po, lineItems }: VendorAcknowledgeViewProps) {
  const [notes, setNotes] = useState('');
  const [acknowledged, setAcknowledged] = useState(false);

  const acknowledgePO = useAcknowledgePO(po.id);

  const canAcknowledge = po.status === 'issued';

  const handleAcknowledge = () => {
    acknowledgePO.mutate(
      { notes: notes || undefined },
      {
        onSuccess: () => {
          setAcknowledged(true);
        },
      },
    );
  };

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: po.currency ?? 'IDR',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0,
    }).format(value);
  };

  return (
    <div className="space-y-6">
      {/* PO Header */}
      <Card>
        <CardContent className="p-6">
          <div className="flex items-start justify-between">
            <div>
              <h2 className="text-lg font-semibold text-secondary-900">
                Purchase Order: {po.poNumber}
              </h2>
              <p className="mt-1 text-sm text-secondary-600">
                Issued on{' '}
                {po.issuedAt
                  ? formatLocaleDate(po.issuedAt, 'id-ID', {
                      year: 'numeric',
                      month: 'long',
                      day: 'numeric',
                    })
                  : '—'}
              </p>
            </div>
            <POStatusBadge status={po.status} />
          </div>

          <div className="mt-4 grid grid-cols-2 gap-x-6 gap-y-3 text-sm md:grid-cols-3">
            <div>
              <dt className="text-secondary-500">Project</dt>
              <dd className="font-medium">{po.projectCode ?? '—'}</dd>
            </div>
            <div>
              <dt className="text-secondary-500">Total Value</dt>
              <dd className="font-medium">{formatCurrency(po.grandTotal)}</dd>
            </div>
            <div>
              <dt className="text-secondary-500">Payment Terms</dt>
              <dd className="font-medium">{po.paymentTerms ?? '—'}</dd>
            </div>
            <div>
              <dt className="text-secondary-500">Warranty</dt>
              <dd className="font-medium">
                {po.warrantyMonths ? `${po.warrantyMonths} months` : '—'}
              </dd>
            </div>
            <div>
              <dt className="text-secondary-500">Retention</dt>
              <dd className="font-medium">
                {po.retentionPercentage !== undefined ? `${po.retentionPercentage}%` : '—'}
              </dd>
            </div>
            <div>
              <dt className="text-secondary-500">Delivery Schedule</dt>
              <dd className="font-medium">{po.deliverySchedule ?? '—'}</dd>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* Line Items */}
      <Card>
        <CardContent className="p-6">
          <POLineItemsTable lineItems={lineItems} currency={po.currency} />
        </CardContent>
      </Card>

      <SupplierCollaborationPanel po={po} lineItems={lineItems} />

      {/* Acknowledgment Section */}
      {canAcknowledge && !acknowledged && (
        <Card>
          <CardContent className="p-6">
            <h3 className="mb-3 text-base font-semibold text-secondary-900">
              Acknowledge Purchase Order
            </h3>
            <p className="mb-4 text-sm text-secondary-600">
              By acknowledging this PO, you confirm receipt and acceptance of the order
              terms, quantities, and delivery schedule.
            </p>

            <div className="mb-4">
              <label className="mb-1 block text-sm font-medium text-secondary-700">
                Notes (optional)
              </label>
              <textarea
                className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                rows={3}
                placeholder="Add any notes regarding this acknowledgment..."
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
              />
            </div>

            <Button
              onClick={handleAcknowledge}
              isLoading={acknowledgePO.isPending}
            >
              Acknowledge PO
            </Button>

            {acknowledgePO.isError && (
              <p className="mt-2 text-sm text-red-600">
                Failed to acknowledge PO. Please try again.
              </p>
            )}
          </CardContent>
        </Card>
      )}

      {/* Already acknowledged */}
      {(po.status === 'acknowledged' || acknowledged) && (
        <Card>
          <CardContent className="p-4">
            <div className="rounded-md bg-green-50 border border-green-200 p-3">
              <p className="text-sm font-medium text-green-800">
                ✓ This PO has been acknowledged
              </p>
              {po.acknowledgedAt && (
                <p className="mt-1 text-xs text-green-600">
                  Acknowledged on{' '}
                  {formatLocaleDateTime(po.acknowledgedAt, 'id-ID', {
                    year: 'numeric',
                    month: 'long',
                    day: 'numeric',
                    hour: '2-digit',
                    minute: '2-digit',
                  })}
                </p>
              )}
            </div>
          </CardContent>
        </Card>
      )}
    </div>
  );
}
