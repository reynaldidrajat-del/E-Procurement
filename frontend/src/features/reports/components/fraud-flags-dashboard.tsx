import { useState } from 'react';
import { Badge, Card, CardHeader, CardTitle, CardContent, Select } from '@/components/ui';
import { formatDateTime } from '@/lib/utils';
import { useFraudFlags } from '../hooks/use-fraud';
import {
  FRAUD_SEVERITIES,
  FRAUD_FLAG_TYPES,
  FRAUD_FLAG_TYPE_LABELS,
  SEVERITY_CONFIG,
  type FraudFlag,
  type FraudSeverity,
  type FraudFlagType,
  type FraudFlagsFilter,
} from '../types';

const PAGE_SIZE = 20;

/**
 * Fraud Flags Dashboard (Req 18.1, 18.3)
 * Displays active fraud flags with severity indicators and filtering.
 */
export function FraudFlagsDashboard() {
  const [filter, setFilter] = useState<FraudFlagsFilter>({
    limit: PAGE_SIZE,
    offset: 0,
  });

  const { data: flags, isLoading, error } = useFraudFlags(filter);

  const handleSeverityChange = (e: React.ChangeEvent<HTMLSelectElement>) => {
    const value = e.target.value;
    setFilter((prev) => ({
      ...prev,
      severity: value ? (value as FraudSeverity) : undefined,
      offset: 0,
    }));
  };

  const handleTypeChange = (e: React.ChangeEvent<HTMLSelectElement>) => {
    const value = e.target.value;
    setFilter((prev) => ({
      ...prev,
      flagType: value ? (value as FraudFlagType) : undefined,
      offset: 0,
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
        Failed to load fraud flags. Please try again.
      </div>
    );
  }

  const severityOptions = [
    { value: '', label: 'All Severities' },
    ...FRAUD_SEVERITIES.map((s) => ({ value: s, label: SEVERITY_CONFIG[s].label })),
  ];

  const typeOptions = [
    { value: '', label: 'All Flag Types' },
    ...FRAUD_FLAG_TYPES.map((t) => ({ value: t, label: FRAUD_FLAG_TYPE_LABELS[t] })),
  ];

  // Severity summary counts
  const severityCounts = countBySeverity(flags ?? []);

  return (
    <div className="space-y-6">
      {/* Severity Summary Cards */}
      <div className="grid grid-cols-2 gap-3 md:grid-cols-4">
        {FRAUD_SEVERITIES.map((severity) => {
          const config = SEVERITY_CONFIG[severity];
          return (
            <div
              key={severity}
              className={`rounded-lg border p-4 ${config.bgColor} ${config.borderColor}`}
            >
              <p className={`text-xs font-medium ${config.color}`}>{config.label}</p>
              <p className={`text-2xl font-bold ${config.color}`}>
                {severityCounts[severity]}
              </p>
              <p className="text-xs text-secondary-500">active flags</p>
            </div>
          );
        })}
      </div>

      {/* Filters */}
      <Card>
        <CardHeader>
          <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
            <CardTitle>Fraud Red Flags</CardTitle>
            <div className="flex gap-3">
              <div className="w-44">
                <Select
                  options={severityOptions}
                  value={filter.severity ?? ''}
                  onChange={handleSeverityChange}
                  aria-label="Filter by severity"
                />
              </div>
              <div className="w-56">
                <Select
                  options={typeOptions}
                  value={filter.flagType ?? ''}
                  onChange={handleTypeChange}
                  aria-label="Filter by flag type"
                />
              </div>
            </div>
          </div>
        </CardHeader>
        <CardContent>
          {!flags || flags.length === 0 ? (
            <div className="rounded-lg border border-dashed border-secondary-300 p-8 text-center">
              <p className="text-sm text-secondary-500">No fraud flags detected.</p>
            </div>
          ) : (
            <div className="space-y-3">
              {flags.map((flag) => (
                <FraudFlagRow key={flag.id} flag={flag} />
              ))}
            </div>
          )}

          {/* Pagination */}
          {flags && flags.length >= PAGE_SIZE && (
            <div className="mt-4 flex justify-center gap-2">
              <button
                type="button"
                className="rounded-md border border-secondary-300 px-3 py-1.5 text-sm text-secondary-700 hover:bg-secondary-50 disabled:opacity-50"
                disabled={(filter.offset ?? 0) === 0}
                onClick={() =>
                  setFilter((prev) => ({
                    ...prev,
                    offset: Math.max(0, (prev.offset ?? 0) - PAGE_SIZE),
                  }))
                }
              >
                Previous
              </button>
              <button
                type="button"
                className="rounded-md border border-secondary-300 px-3 py-1.5 text-sm text-secondary-700 hover:bg-secondary-50"
                onClick={() =>
                  setFilter((prev) => ({
                    ...prev,
                    offset: (prev.offset ?? 0) + PAGE_SIZE,
                  }))
                }
              >
                Next
              </button>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

// --- Sub-components ---

function FraudFlagRow({ flag }: { flag: FraudFlag }) {
  const severityConfig = SEVERITY_CONFIG[flag.severity];
  const badgeVariant = getBadgeVariant(flag.severity);

  return (
    <div className={`rounded-lg border p-4 ${severityConfig.borderColor}`}>
      <div className="flex items-start justify-between gap-3">
        <div className="flex-1">
          <div className="flex items-center gap-2 mb-1">
            <SeverityIcon severity={flag.severity} />
            <Badge variant={badgeVariant} size="sm">
              {severityConfig.label}
            </Badge>
            <span className="text-xs text-secondary-500">
              {FRAUD_FLAG_TYPE_LABELS[flag.flag_type]}
            </span>
          </div>
          <p className="text-sm font-medium text-secondary-900">{flag.description}</p>
          <div className="mt-2 flex flex-wrap items-center gap-3 text-xs text-secondary-500">
            <span>
              Detected: {formatDateTime(flag.detected_at)}
            </span>
            <span>Object: {flag.object_type}</span>
            {flag.vendor_id && (
              <span>Vendor: {flag.vendor_id.slice(0, 8)}...</span>
            )}
            <Badge variant={flag.status === 'open' ? 'warning' : flag.status === 'investigating' ? 'info' : 'default'} size="sm">
              {flag.status}
            </Badge>
          </div>
        </div>
      </div>

      {/* Evidence preview */}
      {flag.evidence && Object.keys(flag.evidence).length > 0 && (
        <div className="mt-3 rounded bg-secondary-50 p-2">
          <p className="text-xs font-medium text-secondary-600 mb-1">Evidence:</p>
          <div className="flex flex-wrap gap-2">
            {Object.entries(flag.evidence).slice(0, 4).map(([key, value]) => (
              <span key={key} className="inline-flex rounded bg-white px-2 py-0.5 text-xs text-secondary-600 border border-secondary-200">
                {formatEvidenceKey(key)}: {String(value)}
              </span>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}

function SeverityIcon({ severity }: { severity: FraudSeverity }) {
  const colorClass = SEVERITY_CONFIG[severity].color;

  if (severity === 'critical') {
    return (
      <svg className={`h-5 w-5 ${colorClass}`} fill="none" viewBox="0 0 24 24" strokeWidth={2} stroke="currentColor" aria-hidden="true">
        <path strokeLinecap="round" strokeLinejoin="round" d="M12 9v3.75m-9.303 3.376c-.866 1.5.217 3.374 1.948 3.374h14.71c1.73 0 2.813-1.874 1.948-3.374L13.949 3.378c-.866-1.5-3.032-1.5-3.898 0L2.697 16.126ZM12 15.75h.007v.008H12v-.008Z" />
      </svg>
    );
  }

  return (
    <svg className={`h-5 w-5 ${colorClass}`} fill="none" viewBox="0 0 24 24" strokeWidth={2} stroke="currentColor" aria-hidden="true">
      <path strokeLinecap="round" strokeLinejoin="round" d="M12 9v3.75m9-.75a9 9 0 1 1-18 0 9 9 0 0 1 18 0Zm-9 3.75h.008v.008H12v-.008Z" />
    </svg>
  );
}

// --- Helpers ---

function countBySeverity(flags: FraudFlag[]): Record<FraudSeverity, number> {
  const counts: Record<FraudSeverity, number> = {
    critical: 0,
    high: 0,
    medium: 0,
    low: 0,
  };
  for (const flag of flags) {
    counts[flag.severity]++;
  }
  return counts;
}

function getBadgeVariant(severity: FraudSeverity): 'danger' | 'warning' | 'info' | 'default' {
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

function formatEvidenceKey(key: string): string {
  return key.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase());
}
