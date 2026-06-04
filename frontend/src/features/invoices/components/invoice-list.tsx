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
import { formatLocaleDate } from '@/lib/utils';
import { useInvoices } from '../hooks/use-invoices';
import { InvoiceStatusBadge } from './invoice-status-badge';
import { INVOICE_STATUS_LABELS } from '../types';
import type { Invoice, InvoiceStatus, InvoiceType, InvoiceListFilters } from '../types';
import type { ListQueryParams } from '@/types';

interface InvoiceListProps {
  onCreateInvoice?: (() => void) | undefined;
  onSelectInvoice: (invoice: Invoice) => void;
  showCreateButton?: boolean | undefined;
}

const statusFilterOptions = [
  { value: '', label: 'All Statuses' },
  ...Object.entries(INVOICE_STATUS_LABELS).map(([value, label]) => ({ value, label })),
];

const typeFilterOptions = [
  { value: '', label: 'All Types' },
  { value: 'material', label: 'Material' },
  { value: 'service', label: 'Service' },
];

export function InvoiceList({ onCreateInvoice, onSelectInvoice, showCreateButton = true }: InvoiceListProps) {
  const [params, setParams] = useState<ListQueryParams & InvoiceListFilters>({
    page: 1,
    pageSize: 10,
    search: '',
    status: undefined,
    invoiceType: undefined,
  });

  const { data, isLoading } = useInvoices(params);

  const handleSearch = (value: string) => {
    setParams((prev) => ({ ...prev, search: value, page: 1 }));
  };

  const handleStatusFilter = (value: string) => {
    setParams((prev) => ({
      ...prev,
      status: value === '' ? undefined : (value as InvoiceStatus),
      page: 1,
    }));
  };

  const handleTypeFilter = (value: string) => {
    setParams((prev) => ({
      ...prev,
      invoiceType: value === '' ? undefined : (value as InvoiceType),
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

  const invoices = data?.data ?? [];

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-xl font-semibold text-secondary-900">Invoices</h1>
        {showCreateButton && onCreateInvoice && (
          <Button onClick={onCreateInvoice}>Submit Invoice</Button>
        )}
      </div>

      {/* Filters */}
      <div className="flex items-center gap-3">
        <div className="max-w-sm flex-1">
          <Input
            placeholder="Search invoice number, vendor..."
            value={params.search ?? ''}
            onChange={(e) => handleSearch(e.target.value)}
          />
        </div>
        <div className="w-48">
          <Select
            options={statusFilterOptions}
            value={params.status ?? ''}
            onChange={(e) => handleStatusFilter(e.target.value)}
          />
        </div>
        <div className="w-40">
          <Select
            options={typeFilterOptions}
            value={params.invoiceType ?? ''}
            onChange={(e) => handleTypeFilter(e.target.value)}
          />
        </div>
      </div>

      {isLoading ? (
        <div className="flex justify-center py-8">
          <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
        </div>
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Invoice No.</TableHead>
              <TableHead>Vendor</TableHead>
              <TableHead>PO / Contract</TableHead>
              <TableHead>Type</TableHead>
              <TableHead className="text-right">Total Value</TableHead>
              <TableHead>Status</TableHead>
              <TableHead>Date</TableHead>
              <TableHead>Actions</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {invoices.map((invoice) => (
              <TableRow key={invoice.id}>
                <TableCell className="font-mono text-sm">{invoice.invoiceNumber}</TableCell>
                <TableCell className="max-w-[160px] truncate">
                  {invoice.vendorName ?? '—'}
                </TableCell>
                <TableCell className="font-mono text-sm">
                  {invoice.poNumber ?? invoice.contractNumber ?? '—'}
                </TableCell>
                <TableCell className="text-sm capitalize">
                  {invoice.invoiceType}
                </TableCell>
                <TableCell className="text-right text-sm">
                  {formatCurrency(invoice.totalValue)}
                </TableCell>
                <TableCell>
                  <InvoiceStatusBadge status={invoice.status} />
                </TableCell>
                <TableCell className="text-sm text-secondary-600">
                  {formatLocaleDate(invoice.invoiceDate)}
                </TableCell>
                <TableCell>
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() => onSelectInvoice(invoice)}
                  >
                    View
                  </Button>
                </TableCell>
              </TableRow>
            ))}
            {invoices.length === 0 && (
              <TableRow>
                <TableCell colSpan={8} className="text-center text-secondary-500">
                  No invoices found.
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      )}
    </div>
  );
}
