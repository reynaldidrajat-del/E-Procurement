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
import { useVendors } from '../hooks/use-vendors';
import { vendorStatusOptions } from '../schemas/vendor-schema';
import type { Vendor, VendorStatus, VendorListQueryParams } from '../types';

interface VendorListProps {
  onViewVendor: (vendor: Vendor) => void;
}

const statusVariant: Record<VendorStatus, 'default' | 'success' | 'warning' | 'danger' | 'info'> = {
  draft: 'default',
  submitted: 'info',
  under_review: 'warning',
  registered: 'success',
  qualified: 'success',
  preferred: 'success',
  restricted: 'warning',
  suspended: 'danger',
  blacklisted: 'danger',
};

const statusLabel: Record<VendorStatus, string> = {
  draft: 'Draft',
  submitted: 'Submitted',
  under_review: 'Under Review',
  registered: 'Registered',
  qualified: 'Qualified',
  preferred: 'Preferred',
  restricted: 'Restricted',
  suspended: 'Suspended',
  blacklisted: 'Blacklisted',
};

export function VendorList({ onViewVendor }: VendorListProps) {
  const [params, setParams] = useState<VendorListQueryParams>({
    page: 1,
    pageSize: 10,
    search: '',
    status: undefined,
  });

  const { data, isLoading } = useVendors(params);

  const handleSearch = (value: string) => {
    setParams((prev) => ({ ...prev, search: value, page: 1 }));
  };

  const handleStatusFilter = (value: string) => {
    setParams((prev) => ({
      ...prev,
      status: value === '' ? undefined : (value as VendorStatus),
      page: 1,
    }));
  };

  const filterOptions = [
    { value: '', label: 'All Statuses' },
    ...vendorStatusOptions.map((opt) => ({ value: opt.value, label: opt.label })),
  ];

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-xl font-semibold text-secondary-900">Vendor Management</h1>
      </div>

      <div className="flex flex-wrap items-center gap-3">
        <div className="w-64">
          <Input
            placeholder="Search vendors..."
            value={params.search ?? ''}
            onChange={(e) => handleSearch(e.target.value)}
          />
        </div>
        <div className="w-48">
          <Select
            options={filterOptions}
            value={params.status ?? ''}
            onChange={(e) => handleStatusFilter(e.target.value)}
            placeholder="Filter by status"
          />
        </div>
      </div>

      {isLoading ? (
        <div className="flex justify-center py-8">
          <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
        </div>
      ) : (
        <>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Vendor Name</TableHead>
                <TableHead>Email</TableHead>
                <TableHead>Entity Type</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Risk Level</TableHead>
                <TableHead>Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {data?.data.map((vendor) => (
                <TableRow key={vendor.id}>
                  <TableCell className="font-medium">{vendor.vendorName}</TableCell>
                  <TableCell>{vendor.companyEmail}</TableCell>
                  <TableCell>{vendor.entityType ?? '—'}</TableCell>
                  <TableCell>
                    <Badge variant={statusVariant[vendor.status]}>
                      {statusLabel[vendor.status]}
                    </Badge>
                  </TableCell>
                  <TableCell>
                    {vendor.riskLevel ? (
                      <Badge
                        variant={
                          vendor.riskLevel === 'low'
                            ? 'success'
                            : vendor.riskLevel === 'medium'
                              ? 'warning'
                              : 'danger'
                        }
                      >
                        {vendor.riskLevel}
                      </Badge>
                    ) : (
                      <span className="text-secondary-400">—</span>
                    )}
                  </TableCell>
                  <TableCell>
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => onViewVendor(vendor)}
                    >
                      Review
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
              {data?.data.length === 0 && (
                <TableRow>
                  <TableCell colSpan={6} className="text-center text-secondary-500">
                    No vendors found.
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>

          {data?.pagination && (
            <div className="flex items-center justify-between">
              <p className="text-sm text-secondary-600">
                Showing {data.data.length} of {data.pagination.totalItems} vendors
              </p>
              <div className="flex gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  disabled={!data.pagination.hasPrevious}
                  onClick={() => setParams((prev) => ({ ...prev, page: (prev.page ?? 1) - 1 }))}
                >
                  Previous
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={!data.pagination.hasNext}
                  onClick={() => setParams((prev) => ({ ...prev, page: (prev.page ?? 1) + 1 }))}
                >
                  Next
                </Button>
              </div>
            </div>
          )}
        </>
      )}
    </div>
  );
}
