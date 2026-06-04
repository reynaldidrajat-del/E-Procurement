import { useState } from 'react';
import { Button, Card, CardContent, CardHeader, CardTitle, Modal, Badge } from '@/components/ui';
import { formatLocaleDate } from '@/lib/utils';
import { GRNList } from '../components/grn-list';
import { useGRNs } from '../hooks/use-delivery';
import { GRN_STATUS_LABELS, QUALITY_STATUS_LABELS, type GRN } from '../types';

export function DeliveryPage() {
  const [selectedGRN, setSelectedGRN] = useState<GRN | undefined>(undefined);
  const [showNewModal, setShowNewModal] = useState(false);
  const { data, isLoading } = useGRNs();

  const grns = data?.data ?? [];

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-secondary-900">Delivery & GRN</h1>
          <p className="text-sm text-secondary-500">
            Manage goods receipt notes and track deliveries
          </p>
        </div>
        <Button onClick={() => setShowNewModal(true)}>
          + New GRN
        </Button>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Goods Receipt Notes</CardTitle>
        </CardHeader>
        <CardContent>
          <GRNList
            grns={grns}
            isLoading={isLoading}
            onSelect={(grn) => setSelectedGRN(grn)}
          />
        </CardContent>
      </Card>

      {selectedGRN && (
        <Card>
          <CardHeader>
            <div className="flex items-center justify-between">
              <CardTitle>{selectedGRN.grnNumber}</CardTitle>
              <Badge variant={selectedGRN.status === 'approved' ? 'success' : 'info'}>
                {GRN_STATUS_LABELS[selectedGRN.status]}
              </Badge>
            </div>
          </CardHeader>
          <CardContent>
            <dl className="mb-4 grid grid-cols-2 gap-3 text-sm md:grid-cols-4">
              <div>
                <dt className="text-secondary-500">PO</dt>
                <dd className="font-medium text-secondary-900">{selectedGRN.poNumber ?? selectedGRN.poId}</dd>
              </div>
              <div>
                <dt className="text-secondary-500">Vendor</dt>
                <dd className="font-medium text-secondary-900">{selectedGRN.vendorName ?? selectedGRN.vendorId}</dd>
              </div>
              <div>
                <dt className="text-secondary-500">Project</dt>
                <dd className="font-medium text-secondary-900">{selectedGRN.projectCode ?? selectedGRN.projectId}</dd>
              </div>
              <div>
                <dt className="text-secondary-500">Received</dt>
                <dd className="font-medium text-secondary-900">{formatLocaleDate(selectedGRN.receivedDate)}</dd>
              </div>
            </dl>

            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b border-secondary-200">
                    <th className="px-3 py-2 text-left font-medium text-secondary-600">Item</th>
                    <th className="px-3 py-2 text-right font-medium text-secondary-600">Received</th>
                    <th className="px-3 py-2 text-right font-medium text-secondary-600">Accepted</th>
                    <th className="px-3 py-2 text-right font-medium text-secondary-600">Rejected</th>
                    <th className="px-3 py-2 text-left font-medium text-secondary-600">Quality</th>
                  </tr>
                </thead>
                <tbody>
                  {selectedGRN.lineItems.map((item) => (
                    <tr key={item.id} className="border-b border-secondary-100">
                      <td className="px-3 py-2">{item.itemCode ? `${item.itemCode} - ${item.description}` : item.description}</td>
                      <td className="px-3 py-2 text-right">{item.receivedQuantity}</td>
                      <td className="px-3 py-2 text-right">{item.acceptedQuantity}</td>
                      <td className="px-3 py-2 text-right">{item.rejectedQuantity}</td>
                      <td className="px-3 py-2">{QUALITY_STATUS_LABELS[item.qualityStatus]}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </CardContent>
        </Card>
      )}

      <Modal
        isOpen={showNewModal}
        onClose={() => setShowNewModal(false)}
        title="Create GRN"
      >
        <div className="space-y-4">
          <p className="text-sm text-secondary-600">
            GRN creation is based on issued PO line items. Open a purchase order from the Orders menu and use its receiving workflow to create a new GRN.
          </p>
          <div className="flex justify-end">
            <Button onClick={() => setShowNewModal(false)}>Close</Button>
          </div>
        </div>
      </Modal>
    </div>
  );
}
