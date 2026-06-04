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
import { formatLocaleDate, getDocumentActionLabel } from '@/lib/utils';
import { useRfqs } from '../hooks/use-rfq';
import type { Rfq, RfqStatus, ProcurementRoute } from '../types';
import type { ListQueryParams } from '@/types';

interface RfqListProps {
  onCreateRfq: () => void;
  onSelectRfq: (rfq: Rfq) => void;
}

const statusVariant: Record<RfqStatus, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
  draft: 'default',
  published: 'info',
  clarification: 'info',
  closed: 'warning',
  evaluation: 'warning',
  awarded: 'success',
  cancelled: 'danger',
};

const statusLabel: Record<RfqStatus, string> = {
  draft: 'Draft',
  published: 'Published',
  clarification: 'Clarification',
  closed: 'Closed',
  evaluation: 'Evaluation',
  awarded: 'Awarded',
  cancelled: 'Cancelled',
};

const routeLabel: Record<ProcurementRoute, string> = {
  simple_rfq: 'Simple RFQ',
  competitive_rfq: 'Competitive RFQ',
  technical_commercial_rfq: 'Tech & Commercial',
  formal_tender: 'Formal Tender',
  two_envelope_tender: 'Two-Envelope',
  direct_appointment: 'Direct Appointment',
  emergency_purchase: 'Emergency',
};

export function RfqList({ onCreateRfq, onSelectRfq }: RfqListProps) {
  const [params, setParams] = useState<ListQueryParams>({
    page: 1,
    pageSize: 10,
    search: '',
  });
  const [statusFilter, setStatusFilter] = useState('');

  const { data, isLoading } = useRfqs(params);

  const handleSearch = (value: string) => {
    setParams((prev) => ({ ...prev, search: value, page: 1 }));
  };

  const allRfqs = data?.data ?? [];
  const rfqs = statusFilter ? allRfqs.filter((rfq) => rfq.status === statusFilter) : allRfqs;
  const statusCounts = allRfqs.reduce<Record<string, number>>((counts, rfq) => {
    counts[rfq.status] = (counts[rfq.status] ?? 0) + 1;
    return counts;
  }, {});

  return (
    <div className="space-y-5">
      <PageHeader
        eyebrow="Purchase / Goods Order"
        title="RFQ & Tenders"
        description="Create RFQs from approved demand, invite vendors, publish tender documents, and prepare comparison."
        actions={
          <>
            <Button variant="outline">Export</Button>
            <Button onClick={onCreateRfq}>Create RFQ</Button>
          </>
        }
      />

      <KpiGrid columns="six">
        <KpiCard label="Draft" value={statusCounts.draft ?? 0} helper="Not sent" />
        <KpiCard label="Published" value={statusCounts.published ?? 0} tone="info" helper="Sent to vendors" />
        <KpiCard label="Clarification" value={statusCounts.clarification ?? 0} tone="info" helper="Vendor questions" />
        <KpiCard label="Evaluation" value={statusCounts.evaluation ?? 0} tone="warning" helper="Compare offers" />
        <KpiCard label="Awarded" value={statusCounts.awarded ?? 0} tone="success" helper="Ready for PO" />
        <KpiCard label="Cancelled" value={statusCounts.cancelled ?? 0} tone="danger" helper="Stopped events" />
      </KpiGrid>

      <FilterBar>
        <div className="min-w-[18rem] flex-1">
          <Input
            label="Search"
            placeholder="Search RFQ number, title, supplier..."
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
              { value: 'published', label: 'Published' },
              { value: 'clarification', label: 'Clarification' },
              { value: 'closed', label: 'Closed' },
              { value: 'evaluation', label: 'Evaluation' },
              { value: 'awarded', label: 'Awarded' },
              { value: 'cancelled', label: 'Cancelled' },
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
                <TableHead>RFQ Number</TableHead>
                <TableHead>Title</TableHead>
                <TableHead>Route</TableHead>
                <TableHead>Level</TableHead>
                <TableHead>Deadline</TableHead>
                <TableHead>Status</TableHead>
                <TableHead className="text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {rfqs.map((rfq) => (
                <TableRow key={rfq.id}>
                  <TableCell>
                    <input
                      type="checkbox"
                      className="h-4 w-4 rounded border-secondary-300 text-primary-600 focus:ring-primary-500"
                      aria-label={`Select ${rfq.rfqNumber}`}
                    />
                  </TableCell>
                  <TableCell className="font-mono text-sm">{rfq.rfqNumber}</TableCell>
                  <TableCell className="max-w-[260px] truncate">
                    <button
                      type="button"
                      onClick={() => onSelectRfq(rfq)}
                      className="font-medium text-secondary-950 hover:text-primary-700"
                    >
                      {rfq.title}
                    </button>
                  </TableCell>
                  <TableCell>
                    <span className="text-sm text-secondary-700">
                      {routeLabel[rfq.procurementRoute]}
                    </span>
                  </TableCell>
                  <TableCell>
                    <span className="text-sm">L{rfq.level}</span>
                  </TableCell>
                  <TableCell className="text-sm text-secondary-600">
                    {formatLocaleDate(rfq.submissionDeadline)}
                  </TableCell>
                  <TableCell>
                    <Badge variant={statusVariant[rfq.status]}>
                      {statusLabel[rfq.status]}
                    </Badge>
                  </TableCell>
                  <TableCell className="text-right">
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => onSelectRfq(rfq)}
                    >
                      {getDocumentActionLabel(rfq.status)}
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
              {rfqs.length === 0 && (
                <TableRow>
                  <TableCell colSpan={8}>
                    <EmptyState
                      title="No RFQs found"
                      description="Create an RFQ, invite suppliers, and publish it to begin quotation collection."
                      action={<Button onClick={onCreateRfq}>Create RFQ</Button>}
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
