import { Button, Input, Select } from '@/components/ui';
import type { SelectOption } from '@/components/ui';
import type { AuditLogFilter } from '../types';
import { AUDIT_ACTION_OPTIONS, AUDIT_OBJECT_TYPE_OPTIONS } from '../types';

const actionSelectOptions: SelectOption[] = [
  { value: '', label: 'All actions' },
  ...AUDIT_ACTION_OPTIONS,
];

const objectTypeSelectOptions: SelectOption[] = [
  { value: '', label: 'All types' },
  ...AUDIT_OBJECT_TYPE_OPTIONS,
];

interface AuditLogFiltersProps {
  filter: AuditLogFilter;
  onFilterChange: (filter: AuditLogFilter) => void;
  onReset: () => void;
}

export function AuditLogFilters({ filter, onFilterChange, onReset }: AuditLogFiltersProps) {
  const handleChange = (key: keyof AuditLogFilter, value: string) => {
    onFilterChange({
      ...filter,
      [key]: value || undefined,
      page: 1, // Reset to first page on filter change
    });
  };

  const hasActiveFilters = !!(
    filter.actor ||
    filter.action ||
    filter.objectType ||
    filter.objectId ||
    filter.dateFrom ||
    filter.dateTo
  );

  return (
    <div className="space-y-3">
      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-6">
        {/* Actor search */}
        <div>
          <label htmlFor="audit-actor" className="mb-1 block text-xs font-medium text-secondary-700">
            Actor
          </label>
          <Input
            id="audit-actor"
            placeholder="Search by actor name..."
            value={filter.actor ?? ''}
            onChange={(e) => handleChange('actor', e.target.value)}
          />
        </div>

        {/* Action filter */}
        <div>
          <Select
            id="audit-action"
            label="Action"
            options={actionSelectOptions}
            value={filter.action ?? ''}
            onChange={(e) => handleChange('action', e.target.value)}
          />
        </div>

        {/* Object type filter */}
        <div>
          <Select
            id="audit-object-type"
            label="Object Type"
            options={objectTypeSelectOptions}
            value={filter.objectType ?? ''}
            onChange={(e) => handleChange('objectType', e.target.value)}
          />
        </div>

        {/* Object ID search */}
        <div>
          <label htmlFor="audit-object-id" className="mb-1 block text-xs font-medium text-secondary-700">
            Object ID
          </label>
          <Input
            id="audit-object-id"
            placeholder="Object ID..."
            value={filter.objectId ?? ''}
            onChange={(e) => handleChange('objectId', e.target.value)}
          />
        </div>

        {/* Date from */}
        <div>
          <label htmlFor="audit-date-from" className="mb-1 block text-xs font-medium text-secondary-700">
            Date From
          </label>
          <Input
            id="audit-date-from"
            type="date"
            value={filter.dateFrom ?? ''}
            onChange={(e) => handleChange('dateFrom', e.target.value)}
          />
        </div>

        {/* Date to */}
        <div>
          <label htmlFor="audit-date-to" className="mb-1 block text-xs font-medium text-secondary-700">
            Date To
          </label>
          <Input
            id="audit-date-to"
            type="date"
            value={filter.dateTo ?? ''}
            onChange={(e) => handleChange('dateTo', e.target.value)}
          />
        </div>
      </div>

      {hasActiveFilters && (
        <div className="flex justify-end">
          <Button variant="ghost" size="sm" onClick={onReset}>
            Clear Filters
          </Button>
        </div>
      )}
    </div>
  );
}
