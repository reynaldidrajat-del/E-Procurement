import { useState } from 'react';
import {
  Badge,
  Card,
  CardHeader,
  CardTitle,
  CardContent,
  Select,
  Modal,
} from '@/components/ui';
import { formatDate, formatDateTime } from '@/lib/utils';
import { useExceptionReports, useExceptionDetail } from '../hooks/use-fraud';
import {
  FRAUD_SEVERITIES,
  EXCEPTION_TYPES,
  EXCEPTION_TYPE_LABELS,
  SEVERITY_CONFIG,
  type ExceptionReport,
  type ExceptionsFilter,
  type FraudSeverity,
  type ExceptionType,
} from '../types';

/**
 * Exception Report List (Req 18.2, 18.6)
 * Displays exception reports with filtering by type, severity, and status,
 * plus drill-down into individual exception details.
 */
export function ExceptionReportList() {
  const [filter, setFilter] = useState<ExceptionsFilter>({
    page: 1,
    perPage: 20,
  });
  const [selectedExceptionId, setSelectedExceptionId] = useState<string | null>(null);

  const { data: result, isLoading, error } = useExceptionReports(filter);

  const handleTypeChange = (e: React.ChangeEvent<HTMLSelectElement>) => {
    const value = e.target.value;
    setFilter((prev) => ({
      ...prev,
      type: value ? (value as ExceptionType) : undefined,
      page: 1,
    }));
  };

  const handleSeverityChange = (e: React.ChangeEvent<HTMLSelectElement>) => {
    const value = e.target.value;
    setFilter((prev) => ({
      ...prev,
      severity: value ? (value as FraudSeverity) : undefined,
      page: 1,
    }));
  };

  const handleStatusChange = (e: React.ChangeEvent<HTMLSelectElement>) => {
    const value = e.target.value;
    setFilter((prev) => ({
      ...prev,
      status: value || undefined,
      page: 1,
    }));
  };

  if (isLoading) {
    return (
      <div className="animate-pulse space-y-4">
        <div className="h-10 rounded-lg bg-secondary-100" />
        <div className="h-64 rounded-lg bg-secondary-100" />
      </div>
    );
  }

  if (error) {
    return (
      <div className="rounded-md bg-red-50 p-4 text-sm text-red-700" role="alert">
        Failed to load exception reports. Please try again.
      </div>
    );
  }

  const exceptions = result?.data ?? [];
  const pagination = result?.pagination;

  const typeOptions = [
    { value: '', label: 'All Exception Types' },
    ...EXCEPTION_TYPES.map((t) => ({ value: t, label: EXCEPTION_TYPE_LABELS[t] })),
  ];

  const severityOptions = [
    { value: '', label: 'All Severities' },
    ...FRAUD_SEVERITIES.map((s) => ({ value: s, label: SEVERITY_CONFIG[s].label })),
  ];

  const statusOptions = [
    { value: '', label: 'All Statuses' },
    { value: 'open', label: 'Open' },
    { value: 'acknowledged', label: 'Acknowledged' },
    { value: 'resolved', label: 'Resolved' },
  ];

  return (
    <>
      <Card>
        <CardHeader>
          <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
            <CardTitle>Exception Reports</CardTitle>
            <div className="flex flex-wrap gap-3">
              <div className="w-52">
                <Select
                  options={typeOptions}
                  value={filter.type ?? ''}
                  onChange={handleTypeChange}
                  aria-label="Filter by exception type"
                />
              </div>
              <div className="w-40">
                <Select
                  options={severityOptions}
                  value={filter.severity ?? ''}
                  onChange={handleSeverityChange}
                  aria-label="Filter by severity"
                />
              </div>
              <div className="w-40">
                <Select
                  options={statusOptions}
                  value={filter.status ?? ''}
                  onChange={handleStatusChange}
                  aria-label="Filter by status"
                />
              </div>
            </div>
          </div>
        </CardHeader>
        <CardContent>
          {exceptions.length === 0 ? (
            <div className="rounded-lg border border-dashed border-secondary-300 p-8 text-center">
              <p className="text-sm text-secondary-500">No exceptions found.</p>
            </div>
          ) : (
            <div className="space-y-3">
              {exceptions.map((exc) => (
                <ExceptionRow
                  key={exc.id}
                  exception={exc}
                  onDrillDown={() => setSelectedExceptionId(exc.id)}
                />
              ))}
            </div>
          )}

          {/* Pagination */}
          {pagination && pagination.totalPages > 1 && (
            <div className="mt-4 flex items-center justify-between">
              <p className="text-xs text-secondary-500">
                Page {pagination.page} of {pagination.totalPages} ({pagination.totalItems} total)
              </p>
              <div className="flex gap-2">
                <button
                  type="button"
                  className="rounded-md border border-secondary-300 px-3 py-1.5 text-sm text-secondary-700 hover:bg-secondary-50 disabled:opacity-50"
                  disabled={!pagination.hasPrevious}
                  onClick={() =>
                    setFilter((prev) => ({
                      ...prev,
                      page: (prev.page ?? 1) - 1,
                    }))
                  }
                >
                  Previous
                </button>
                <button
                  type="button"
                  className="rounded-md border border-secondary-300 px-3 py-1.5 text-sm text-secondary-700 hover:bg-secondary-50 disabled:opacity-50"
                  disabled={!pagination.hasNext}
                  onClick={() =>
                    setFilter((prev) => ({
                      ...prev,
                      page: (prev.page ?? 1) + 1,
                    }))
                  }
                >
                  Next
                </button>
              </div>
            </div>
          )}
        </CardContent>
      </Card>

      {/* Drill-down Modal */}
      <Modal
        isOpen={selectedExceptionId !== null}
        onClose={() => setSelectedExceptionId(null)}
        title="Exception Detail"
      >
        {selectedExceptionId && (
          <ExceptionDetailView
            exceptionId={selectedExceptionId}
            onClose={() => setSelectedExceptionId(null)}
          />
        )}
      </Modal>
    </>
  );
}

// --- Exception Row ---

function ExceptionRow({
  exception,
  onDrillDown,
}: {
  exception: ExceptionReport;
  onDrillDown: () => void;
}) {
  const severityConfig = SEVERITY_CONFIG[exception.severity];

  return (
    <button
      type="button"
      onClick={onDrillDown}
      className="w-full rounded-lg border border-secondary-200 p-4 text-left transition-colors hover:border-primary-300 hover:bg-primary-50/30"
    >
      <div className="flex items-start justify-between gap-3">
        <div className="flex-1">
          <div className="flex items-center gap-2 mb-1">
            <Badge variant={getSeverityBadgeVariant(exception.severity)} size="sm">
              {severityConfig.label}
            </Badge>
            <span className="text-xs font-medium text-secondary-700">
              {EXCEPTION_TYPE_LABELS[exception.exception_type]}
            </span>
          </div>
          <p className="text-sm text-secondary-900">{exception.description}</p>
          <div className="mt-2 flex flex-wrap items-center gap-3 text-xs text-secondary-500">
            <span>Ref: {exception.entity_reference}</span>
            <span>Entity: {exception.entity_type}</span>
            <span>
              Detected: {formatDate(exception.detected_at)}
            </span>
            <Badge variant={exception.status === 'open' ? 'warning' : 'default'} size="sm">
              {exception.status}
            </Badge>
          </div>
        </div>
        <svg className="h-5 w-5 flex-shrink-0 text-secondary-400" fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="currentColor" aria-hidden="true">
          <path strokeLinecap="round" strokeLinejoin="round" d="m8.25 4.5 7.5 7.5-7.5 7.5" />
        </svg>
      </div>
    </button>
  );
}

// --- Exception Detail View (Drill-down) ---

function ExceptionDetailView({
  exceptionId,
  onClose,
}: {
  exceptionId: string;
  onClose: () => void;
}) {
  const { data: exception, isLoading, error } = useExceptionDetail(exceptionId);

  if (isLoading) {
    return (
      <div className="animate-pulse space-y-3 p-4">
        <div className="h-6 w-48 rounded bg-secondary-100" />
        <div className="h-4 w-full rounded bg-secondary-100" />
        <div className="h-32 rounded bg-secondary-100" />
      </div>
    );
  }

  if (error || !exception) {
    return (
      <div className="p-4">
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          Failed to load exception details.
        </div>
        <div className="mt-4 flex justify-end">
          <button
            type="button"
            onClick={onClose}
            className="rounded-md border border-secondary-300 px-4 py-2 text-sm text-secondary-700 hover:bg-secondary-50"
          >
            Close
          </button>
        </div>
      </div>
    );
  }

  const severityConfig = SEVERITY_CONFIG[exception.severity];

  return (
    <div className="space-y-4">
      {/* Header */}
      <div className="flex items-center gap-2">
        <Badge variant={getSeverityBadgeVariant(exception.severity)}>
          {severityConfig.label}
        </Badge>
        <span className="text-sm font-medium text-secondary-700">
          {EXCEPTION_TYPE_LABELS[exception.exception_type]}
        </span>
      </div>

      {/* Description */}
      <p className="text-sm text-secondary-900">{exception.description}</p>

      {/* Metadata */}
      <div className="rounded-lg bg-secondary-50 p-4">
        <div className="grid grid-cols-2 gap-3 text-xs">
          <div>
            <p className="text-secondary-500">Entity Type</p>
            <p className="font-medium text-secondary-900">{exception.entity_type}</p>
          </div>
          <div>
            <p className="text-secondary-500">Entity Reference</p>
            <p className="font-medium text-secondary-900">{exception.entity_reference}</p>
          </div>
          <div>
            <p className="text-secondary-500">Detection Date</p>
            <p className="font-medium text-secondary-900">
              {formatDateTime(exception.detected_at)}
            </p>
          </div>
          <div>
            <p className="text-secondary-500">Status</p>
            <p className="font-medium text-secondary-900 capitalize">{exception.status}</p>
          </div>
        </div>
      </div>

      {/* Evidence (Req 18.6) */}
      {exception.evidence && (
        <div>
          <p className="text-sm font-medium text-secondary-700 mb-2">
            Supporting Evidence
          </p>
          <div className="rounded-lg border border-secondary-200 bg-white p-4">
            {exception.evidence.details && Object.keys(exception.evidence.details).length > 0 && (
              <div className="space-y-2">
                {Object.entries(exception.evidence.details).map(([key, value]) => (
                  <div key={key} className="flex items-baseline gap-2 text-xs">
                    <span className="font-medium text-secondary-600 min-w-[120px]">
                      {formatKey(key)}:
                    </span>
                    <span className="text-secondary-900">{String(value)}</span>
                  </div>
                ))}
              </div>
            )}

            {exception.evidence.threshold !== undefined && (
              <div className="mt-3 flex items-center gap-4 rounded bg-amber-50 px-3 py-2 text-xs">
                <span className="text-amber-700">
                  Threshold: <strong>{String(exception.evidence.threshold)}</strong>
                </span>
                {exception.evidence.actual_value !== undefined && (
                  <span className="text-amber-700">
                    Actual: <strong>{String(exception.evidence.actual_value)}</strong>
                  </span>
                )}
              </div>
            )}
          </div>
        </div>
      )}

      {/* Actions */}
      <div className="flex justify-end border-t border-secondary-200 pt-4">
        <button
          type="button"
          onClick={onClose}
          className="rounded-md border border-secondary-300 px-4 py-2 text-sm text-secondary-700 hover:bg-secondary-50"
        >
          Close
        </button>
      </div>
    </div>
  );
}

// --- Helpers ---

function getSeverityBadgeVariant(severity: FraudSeverity): 'danger' | 'warning' | 'info' | 'default' {
  switch (severity) {
    case 'critical':
    case 'high':
      return 'danger';
    case 'medium':
      return 'warning';
    case 'low':
      return 'info';
  }
}

function formatKey(key: string): string {
  return key.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase());
}
