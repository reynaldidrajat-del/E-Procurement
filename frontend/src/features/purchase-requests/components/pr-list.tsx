import { useState } from 'react';
import {
  Button,
  Badge,
  Input,
  Select,
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from '@/components/ui';
import { EmptyState, FilterBar, KpiCard, KpiGrid, PageHeader } from '@/components/shared/operational-layout';
import {
  formatLocaleDate,
  getDocumentActionLabel,
  getDocumentStatusLabel,
  getDocumentStatusVariant,
} from '@/lib/utils';
import { usePurchaseRequests } from '../hooks/use-purchase-requests';
import type { PurchaseRequest } from '../types';
import type { ListQueryParams } from '@/types';

interface PRListProps {
  onCreatePR: () => void;
  onSelectPR: (pr: PurchaseRequest) => void;
}

const priorityVariant: Record<string, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
  low: 'default',
  normal: 'info',
  high: 'warning',
  urgent: 'danger',
};

export function PRList({ onCreatePR, onSelectPR }: PRListProps) {
  const [params, setParams] = useState<ListQueryParams>({
    page: 1,
    pageSize: 10,
    search: '',
  });

  const { data, isLoading } = usePurchaseRequests(params);
  const [statusFilter, setStatusFilter] = useState('');

  const handleSearch = (value: string) => {
    setParams((prev) => ({ ...prev, search: value, page: 1 }));
  };

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0,
    }).format(value);
  };

  const allPurchaseRequests = data?.data ?? [];
  const purchaseRequests = statusFilter
    ? allPurchaseRequests.filter((pr) => pr.status === statusFilter)
    : allPurchaseRequests;

  const statusCounts = allPurchaseRequests.reduce<Record<string, number>>((counts, pr) => {
    counts[pr.status] = (counts[pr.status] ?? 0) + 1;
    return counts;
  }, {});

  const totalEstimatedValue = allPurchaseRequests.reduce(
    (sum, pr) => sum + pr.estimatedValue,
    0,
  );

  return (
    <div className="space-y-5">
      <PageHeader
        eyebrow="Purchase / Goods Order"
        title="Purchase Requests"
        description="Create request headers, add product lines, and route drafts through approval before RFQ."
        actions={
          <>
            <Button variant="outline">Export</Button>
            <Button onClick={onCreatePR}>Create PR</Button>
          </>
        }
      />

      <KpiGrid columns="six">
        <KpiCard label="Draft" value={statusCounts.draft ?? 0} helper="Ready for line entry" />
        <KpiCard label="Submitted" value={statusCounts.submitted ?? 0} tone="info" helper="No approval yet" />
        <KpiCard label="Partially Approved" value={statusCounts.partially_approved ?? 0} tone="warning" helper="Some approvers done" />
        <KpiCard label="Approved" value={statusCounts.approved ?? 0} tone="success" helper="Ready for RFQ" />
        <KpiCard label="Rejected" value={statusCounts.rejected ?? 0} tone="danger" helper="Rejected by approver" />
        <KpiCard label="Page Value" value={formatCurrency(totalEstimatedValue)} tone="info" helper="Visible PR estimate" />
      </KpiGrid>

      <FilterBar>
        <div className="min-w-[18rem] flex-1">
          <Input
            label="Search"
            placeholder="Search PR number, title, requester..."
            value={params.search ?? ''}
            onChange={(e) => handleSearch(e.target.value)}
          />
        </div>
        <div className="w-full lg:w-56">
          <Select
            label="Status"
            value={statusFilter}
            options={[
              { value: '', label: 'All statuses' },
              { value: 'draft', label: 'Draft' },
              { value: 'submitted', label: 'Submitted' },
              { value: 'partially_approved', label: 'Partially Approved' },
              { value: 'budget_checked', label: 'Budget Checked' },
              { value: 'approved', label: 'Approved' },
              { value: 'rejected', label: 'Rejected' },
            ]}
            onChange={(event) => setStatusFilter(event.target.value)}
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
                <TableHead>PR Number</TableHead>
                <TableHead>Title</TableHead>
                <TableHead>Priority</TableHead>
                <TableHead className="text-right">Estimated Value</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {purchaseRequests.map((pr) => (
                <TableRow key={pr.id}>
                  <TableCell>
                    <input
                      type="checkbox"
                      className="h-4 w-4 rounded border-secondary-300 text-primary-600 focus:ring-primary-500"
                      aria-label={`Select ${pr.prNumber}`}
                    />
                  </TableCell>
                  <TableCell className="font-mono text-sm">{pr.prNumber}</TableCell>
                  <TableCell className="max-w-[260px] truncate">
                    <button
                      type="button"
                      onClick={() => onSelectPR(pr)}
                      className="font-medium text-secondary-950 hover:text-primary-700"
                    >
                      {pr.title}
                    </button>
                  </TableCell>
                  <TableCell>
                    <Badge variant={priorityVariant[pr.priority] ?? 'default'}>
                      {pr.priority.charAt(0).toUpperCase() + pr.priority.slice(1)}
                    </Badge>
                  </TableCell>
                  <TableCell className="text-right">{formatCurrency(pr.estimatedValue)}</TableCell>
                  <TableCell>
                    <Badge variant={getDocumentStatusVariant(pr.status)}>
                      {getDocumentStatusLabel(pr.status)}
                    </Badge>
                  </TableCell>
                  <TableCell className="text-sm text-secondary-600">
                    {formatLocaleDate(pr.createdAt)}
                  </TableCell>
                  <TableCell className="text-right">
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => onSelectPR(pr)}
                    >
                      {getDocumentActionLabel(pr.status)}
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
              {purchaseRequests.length === 0 && (
                <TableRow>
                  <TableCell colSpan={8}>
                    <EmptyState
                      title="No purchase requests found"
                      description="Create a draft PR, add product lines, then request approval."
                      action={<Button onClick={onCreatePR}>Create PR</Button>}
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
