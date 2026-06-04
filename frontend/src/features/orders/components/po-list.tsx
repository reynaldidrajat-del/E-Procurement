import { useState } from 'react';
import {
  Button,
  Input,
  Select,
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from '@/components/ui';
import {
  EmptyState,
  FilterBar,
  KpiCard,
  KpiGrid,
  PageHeader,
} from '@/components/shared/operational-layout';
import { formatLocaleDate, getDocumentActionLabel } from '@/lib/utils';
import { usePurchaseOrders } from '../hooks/use-purchase-orders';
import { POStatusBadge } from './po-status-badge';
import { PO_STATUS_LABELS } from '../types';
import type { PurchaseOrder, POStatus, POListFilters } from '../types';
import type { ListQueryParams } from '@/types';

interface POListProps {
  onCreatePO: () => void;
  onSelectPO: (po: PurchaseOrder) => void;
}

const statusFilterOptions = [
  { value: '', label: 'All Statuses' },
  ...Object.entries(PO_STATUS_LABELS).map(([value, label]) => ({ value, label })),
];

export function POList({ onCreatePO, onSelectPO }: POListProps) {
  const [params, setParams] = useState<ListQueryParams & POListFilters>({
    page: 1,
    pageSize: 10,
    search: '',
    status: undefined,
  });

  const { data, isLoading } = usePurchaseOrders(params);

  const handleSearch = (value: string) => {
    setParams((prev) => ({ ...prev, search: value, page: 1 }));
  };

  const handleStatusFilter = (value: string) => {
    setParams((prev) => ({
      ...prev,
      status: value === '' ? undefined : (value as POStatus),
      page: 1,
    }));
  };

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0,
    }).format(value);
  };

  const purchaseOrders = data?.data ?? [];
  const statusCounts = purchaseOrders.reduce<Record<string, number>>((counts, po) => {
    counts[po.status] = (counts[po.status] ?? 0) + 1;
    return counts;
  }, {});
  const pageValue = purchaseOrders.reduce((sum, po) => sum + po.grandTotal, 0);

  return (
    <div className="space-y-5">
      <PageHeader
        eyebrow="Purchase / Goods Order"
        title="Purchase Orders"
        description="Issue awarded purchases, track supplier acknowledgement, receiving, invoice, and closure."
        actions={
          <>
            <Button variant="outline">Export</Button>
            <Button onClick={onCreatePO}>Create PO</Button>
          </>
        }
      />

      <KpiGrid columns="five">
        <KpiCard label="Draft" value={statusCounts.draft ?? 0} helper="Not issued" />
        <KpiCard label="Issued" value={statusCounts.issued ?? 0} tone="info" helper="Sent to vendor" />
        <KpiCard label="Acknowledged" value={statusCounts.acknowledged ?? 0} tone="success" helper="Vendor accepted" />
        <KpiCard label="Cancelled" value={statusCounts.cancelled ?? 0} tone="danger" helper="Stopped orders" />
        <KpiCard label="Page Value" value={formatCurrency(pageValue)} tone="info" helper="Visible PO total" />
      </KpiGrid>

      <FilterBar>
        <div className="min-w-[18rem] flex-1">
          <Input
            label="Search"
            placeholder="Search PO number, vendor..."
            value={params.search ?? ''}
            onChange={(e) => handleSearch(e.target.value)}
          />
        </div>
        <div className="w-full lg:w-56">
          <Select
            label="Status"
            options={statusFilterOptions}
            value={params.status ?? ''}
            onChange={(e) => handleStatusFilter(e.target.value)}
          />
        </div>
      </FilterBar>

      {isLoading ? (
        <div className="flex justify-center py-8">
          <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
        </div>
      ) : (
        <div className="overflow-hidden rounded-md border border-secondary-200 bg-white shadow-sm">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="w-10">
                  <span className="sr-only">Select</span>
                </TableHead>
                <TableHead>PO Number</TableHead>
                <TableHead>Vendor</TableHead>
                <TableHead>Project</TableHead>
                <TableHead className="text-right">Total Value</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {purchaseOrders.map((po) => (
                <TableRow key={po.id}>
                  <TableCell>
                    <input
                      type="checkbox"
                      className="h-4 w-4 rounded border-secondary-300 text-primary-600 focus:ring-primary-500"
                      aria-label={`Select ${po.poNumber}`}
                    />
                  </TableCell>
                  <TableCell className="font-mono text-sm">{po.poNumber}</TableCell>
                  <TableCell className="max-w-[220px] truncate">
                    {po.vendorName ?? '-'}
                  </TableCell>
                  <TableCell className="font-mono text-sm">
                    {po.projectCode ?? '-'}
                  </TableCell>
                  <TableCell className="text-right text-sm">
                    {formatCurrency(po.grandTotal)}
                  </TableCell>
                  <TableCell>
                    <POStatusBadge status={po.status} />
                  </TableCell>
                  <TableCell className="text-sm text-secondary-600">
                    {formatLocaleDate(po.createdAt)}
                  </TableCell>
                  <TableCell className="text-right">
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => onSelectPO(po)}
                    >
                      {getDocumentActionLabel(po.status)}
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
              {purchaseOrders.length === 0 && (
                <TableRow>
                  <TableCell colSpan={8}>
                    <EmptyState
                      title="No purchase orders found"
                      description="Create a PO from an award or draft a controlled order manually."
                      action={<Button onClick={onCreatePO}>Create PO</Button>}
                    />
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        </div>
      )}
    </div>
  );
}
