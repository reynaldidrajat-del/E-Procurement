import { useState, useCallback } from 'react';
import { Button, Select, Input, Card, CardContent } from '@/components/ui';
import type { DashboardFilter } from '../types';

interface DashboardFilterPanelProps {
  filter: DashboardFilter;
  onFilterChange: (filter: DashboardFilter) => void;
  projects?: Array<{ id: string; name: string }>;
  categories?: string[];
  vendors?: Array<{ id: string; name: string }>;
  statuses?: string[];
}

/**
 * Dashboard Filter Panel (Req 17.6)
 * Supports filtering by project, category, vendor, date range, and status.
 * Date range limited to 24 months maximum.
 */
export function DashboardFilterPanel({
  filter,
  onFilterChange,
  projects = [],
  categories = [],
  vendors = [],
  statuses = [],
}: DashboardFilterPanelProps) {
  const [dateError, setDateError] = useState<string | undefined>(undefined);

  const handleProjectChange = useCallback(
    (e: React.ChangeEvent<HTMLSelectElement>) => {
      onFilterChange({ ...filter, projectId: e.target.value || undefined });
    },
    [filter, onFilterChange],
  );

  const handleCategoryChange = useCallback(
    (e: React.ChangeEvent<HTMLSelectElement>) => {
      onFilterChange({ ...filter, category: e.target.value || undefined });
    },
    [filter, onFilterChange],
  );

  const handleVendorChange = useCallback(
    (e: React.ChangeEvent<HTMLSelectElement>) => {
      onFilterChange({ ...filter, vendorId: e.target.value || undefined });
    },
    [filter, onFilterChange],
  );

  const handleStatusChange = useCallback(
    (e: React.ChangeEvent<HTMLSelectElement>) => {
      onFilterChange({ ...filter, status: e.target.value || undefined });
    },
    [filter, onFilterChange],
  );

  const handleDateFromChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      const dateFrom = e.target.value || undefined;
      const newFilter = { ...filter, dateFrom };

      // Validate 24-month max span (Req 17.6)
      if (dateFrom && filter.dateTo) {
        const from = new Date(dateFrom);
        const to = new Date(filter.dateTo);
        const diffMonths =
          (to.getFullYear() - from.getFullYear()) * 12 + (to.getMonth() - from.getMonth());
        if (diffMonths > 24) {
          setDateError('Date range cannot exceed 24 months');
          return;
        }
      }
      setDateError(undefined);
      onFilterChange(newFilter);
    },
    [filter, onFilterChange],
  );

  const handleDateToChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      const dateTo = e.target.value || undefined;
      const newFilter = { ...filter, dateTo };

      // Validate 24-month max span (Req 17.6)
      if (filter.dateFrom && dateTo) {
        const from = new Date(filter.dateFrom);
        const to = new Date(dateTo);
        const diffMonths =
          (to.getFullYear() - from.getFullYear()) * 12 + (to.getMonth() - from.getMonth());
        if (diffMonths > 24) {
          setDateError('Date range cannot exceed 24 months');
          return;
        }
      }
      setDateError(undefined);
      onFilterChange(newFilter);
    },
    [filter, onFilterChange],
  );

  const handleReset = useCallback(() => {
    setDateError(undefined);
    onFilterChange({});
  }, [onFilterChange]);

  const projectOptions = [
    { value: '', label: 'All Projects' },
    ...projects.map((p) => ({ value: p.id, label: p.name })),
  ];

  const categoryOptions = [
    { value: '', label: 'All Categories' },
    ...categories.map((c) => ({ value: c, label: c })),
  ];

  const vendorOptions = [
    { value: '', label: 'All Vendors' },
    ...vendors.map((v) => ({ value: v.id, label: v.name })),
  ];

  const statusOptions = [
    { value: '', label: 'All Statuses' },
    ...statuses.map((s) => ({ value: s, label: s })),
  ];

  return (
    <Card>
      <CardContent>
        <div className="flex flex-col gap-4">
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5">
            <Select
              label="Project"
              options={projectOptions}
              value={filter.projectId ?? ''}
              onChange={handleProjectChange}
              aria-label="Filter by project"
            />
            <Select
              label="Category"
              options={categoryOptions}
              value={filter.category ?? ''}
              onChange={handleCategoryChange}
              aria-label="Filter by category"
            />
            <Select
              label="Vendor"
              options={vendorOptions}
              value={filter.vendorId ?? ''}
              onChange={handleVendorChange}
              aria-label="Filter by vendor"
            />
            <div>
              <label
                htmlFor="date-from"
                className="mb-1 block text-sm font-medium text-secondary-700"
              >
                Date From
              </label>
              <Input
                id="date-from"
                type="date"
                value={filter.dateFrom ?? ''}
                onChange={handleDateFromChange}
                aria-label="Filter date from"
              />
            </div>
            <div>
              <label
                htmlFor="date-to"
                className="mb-1 block text-sm font-medium text-secondary-700"
              >
                Date To
              </label>
              <Input
                id="date-to"
                type="date"
                value={filter.dateTo ?? ''}
                onChange={handleDateToChange}
                aria-label="Filter date to"
              />
            </div>
          </div>

          <div className="flex items-center gap-4">
            {statuses.length > 0 && (
              <div className="w-48">
                <Select
                  label="Status"
                  options={statusOptions}
                  value={filter.status ?? ''}
                  onChange={handleStatusChange}
                  aria-label="Filter by status"
                />
              </div>
            )}
            <div className="flex items-end gap-2 ml-auto">
              <Button variant="outline" size="sm" onClick={handleReset}>
                Reset Filters
              </Button>
            </div>
          </div>

          {dateError && (
            <p className="text-sm text-red-600" role="alert">
              {dateError}
            </p>
          )}
        </div>
      </CardContent>
    </Card>
  );
}
