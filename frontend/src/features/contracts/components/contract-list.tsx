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
import { useContracts } from '../hooks/use-contracts';
import { ContractStatusBadge } from './contract-status-badge';
import { CONTRACT_STATUS_LABELS } from '../types';
import type { Contract, ContractStatus, ContractListFilters } from '../types';
import type { ListQueryParams } from '@/types';

interface ContractListProps {
  onCreateContract: () => void;
  onSelectContract: (contract: Contract) => void;
}

const statusFilterOptions = [
  { value: '', label: 'All Statuses' },
  ...Object.entries(CONTRACT_STATUS_LABELS).map(([value, label]) => ({ value, label })),
];

export function ContractList({ onCreateContract, onSelectContract }: ContractListProps) {
  const [params, setParams] = useState<ListQueryParams & ContractListFilters>({
    page: 1,
    pageSize: 10,
    search: '',
    status: undefined,
  });

  const { data, isLoading } = useContracts(params);

  const handleSearch = (value: string) => {
    setParams((prev) => ({ ...prev, search: value, page: 1 }));
  };

  const handleStatusFilter = (value: string) => {
    setParams((prev) => ({
      ...prev,
      status: value === '' ? undefined : (value as ContractStatus),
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

  const contracts = data?.data?.contracts ?? [];

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-xl font-semibold text-secondary-900">Contracts</h1>
        <Button onClick={onCreateContract}>Create Contract</Button>
      </div>

      {/* Filters */}
      <div className="flex items-center gap-3">
        <div className="max-w-sm flex-1">
          <Input
            placeholder="Search contract number, title, vendor..."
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
      </div>

      {isLoading ? (
        <div className="flex justify-center py-8">
          <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
        </div>
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Contract No.</TableHead>
              <TableHead>Title</TableHead>
              <TableHead>Vendor</TableHead>
              <TableHead>Type</TableHead>
              <TableHead className="text-right">Current Value</TableHead>
              <TableHead>Status</TableHead>
              <TableHead>End Date</TableHead>
              <TableHead>Actions</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {contracts.map((contract) => (
              <TableRow key={contract.id}>
                <TableCell className="font-mono text-sm">
                  {contract.contractNumber}
                </TableCell>
                <TableCell className="max-w-[200px] truncate">
                  {contract.title}
                </TableCell>
                <TableCell className="max-w-[150px] truncate">
                  {contract.vendorName ?? '—'}
                </TableCell>
                <TableCell className="text-sm">{contract.contractType}</TableCell>
                <TableCell className="text-right text-sm">
                  {formatCurrency(contract.currentValue)}
                </TableCell>
                <TableCell>
                  <ContractStatusBadge status={contract.status} />
                </TableCell>
                <TableCell className="text-sm text-secondary-600">
                  {formatLocaleDate(contract.revisedEndDate ?? contract.endDate)}
                </TableCell>
                <TableCell>
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() => onSelectContract(contract)}
                  >
                    View
                  </Button>
                </TableCell>
              </TableRow>
            ))}
            {contracts.length === 0 && (
              <TableRow>
                <TableCell colSpan={8} className="text-center text-secondary-500">
                  No contracts found.
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      )}
    </div>
  );
}
