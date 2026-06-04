import { useState } from 'react';
import { Card, CardHeader, CardTitle, CardContent, Badge } from '@/components/ui';
import { formatDate, formatDateTime } from '@/lib/utils';
import { useOperationalDashboard } from '../hooks/use-dashboards';
import { DashboardFilterPanel } from './dashboard-filter-panel';
import { ExportButtons } from './export-buttons';
import type { DashboardFilter, OperationalDashboard as OperationalData } from '../types';

interface OperationalDashboardProps {
  projects?: Array<{ id: string; name: string }>;
  categories?: string[];
  vendors?: Array<{ id: string; name: string }>;
}

/**
 * Operational Dashboard (Req 17.1)
 * Shows PR pending, RFQ active/overdue, vendor response rate,
 * PO pending issuance, invoice pending verification, and vendor document expiry.
 */
export function OperationalDashboard({
  projects = [],
  categories = [],
  vendors = [],
}: OperationalDashboardProps) {
  const [filter, setFilter] = useState<DashboardFilter>({});
  const { data, isLoading, error } = useOperationalDashboard(filter);

  if (isLoading) {
    return <DashboardSkeleton />;
  }

  if (error) {
    return (
      <div className="rounded-md bg-red-50 p-4 text-sm text-red-700" role="alert">
        Failed to load operational dashboard. Please try again.
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Filter Panel */}
      <DashboardFilterPanel
        filter={filter}
        onFilterChange={setFilter}
        projects={projects}
        categories={categories}
        vendors={vendors}
      />

      {/* Header with export */}
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-xl font-semibold text-secondary-900">Operational Dashboard</h2>
          {data?.last_updated && (
            <p className="text-xs text-secondary-500">
              Last updated: {formatDateTime(data.last_updated)}
            </p>
          )}
        </div>
        <ExportButtons reportType="operational" filters={filter} />
      </div>

      {/* KPI Cards */}
      {data && <KpiCards data={data} />}

      {/* Vendor Document Expiry */}
      {data && <DocumentExpiryTable data={data} />}
    </div>
  );
}

// --- KPI Cards ---

function KpiCards({ data }: { data: OperationalData }) {
  const kpis = [
    {
      label: 'PR Pending',
      value: data.pr_pending_count,
      variant: data.pr_pending_count > 0 ? 'warning' : 'success',
      icon: ClipboardIcon,
    },
    {
      label: 'RFQ Active',
      value: data.rfq_active_count,
      variant: 'info',
      icon: DocumentIcon,
    },
    {
      label: 'RFQ Overdue',
      value: data.rfq_overdue_count,
      variant: data.rfq_overdue_count > 0 ? 'danger' : 'success',
      icon: ClockIcon,
    },
    {
      label: 'Vendor Response Rate',
      value: `${data.vendor_response_rate.toFixed(1)}%`,
      variant: data.vendor_response_rate >= 70 ? 'success' : 'warning',
      icon: UsersIcon,
    },
    {
      label: 'PO Pending Issuance',
      value: data.po_pending_issuance_count,
      variant: data.po_pending_issuance_count > 0 ? 'warning' : 'success',
      icon: ShoppingCartIcon,
    },
    {
      label: 'Invoice Pending Verification',
      value: data.invoice_pending_verification_count,
      variant: data.invoice_pending_verification_count > 0 ? 'warning' : 'success',
      icon: ReceiptIcon,
    },
    {
      label: 'Vendor Docs Expiring',
      value: data.vendor_document_expiry_count,
      variant: data.vendor_document_expiry_count > 0 ? 'warning' : 'success',
      icon: DocumentIcon,
    },
  ] as const;

  return (
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-7">
      {kpis.map((kpi) => (
        <KpiCard key={kpi.label} {...kpi} />
      ))}
    </div>
  );
}

function KpiCard({
  label,
  value,
  variant,
  icon: Icon,
}: {
  label: string;
  value: number | string;
  variant: 'success' | 'warning' | 'danger' | 'info';
  icon: React.FC<{ className?: string }>;
}) {
  const variantStyles = {
    success: 'border-green-200 bg-green-50',
    warning: 'border-yellow-200 bg-yellow-50',
    danger: 'border-red-200 bg-red-50',
    info: 'border-blue-200 bg-blue-50',
  };

  const iconStyles = {
    success: 'text-green-600',
    warning: 'text-yellow-600',
    danger: 'text-red-600',
    info: 'text-blue-600',
  };

  return (
    <div className={`rounded-lg border p-4 ${variantStyles[variant]}`}>
      <div className="flex items-center gap-2">
        <Icon className={`h-5 w-5 ${iconStyles[variant]}`} />
        <p className="text-xs font-medium text-secondary-600">{label}</p>
      </div>
      <p className="mt-2 text-2xl font-bold text-secondary-900">{value}</p>
    </div>
  );
}

// --- Document Expiry Table ---

function DocumentExpiryTable({ data }: { data: OperationalData }) {
  if (!data.vendor_document_expiry || data.vendor_document_expiry.length === 0) {
    return null;
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Vendor Documents Expiring Within 30 Days</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b border-secondary-200">
                <th className="px-3 py-2 text-left font-medium text-secondary-600">Vendor</th>
                <th className="px-3 py-2 text-left font-medium text-secondary-600">Document</th>
                <th className="px-3 py-2 text-left font-medium text-secondary-600">Expiry Date</th>
                <th className="px-3 py-2 text-left font-medium text-secondary-600">Days Left</th>
              </tr>
            </thead>
            <tbody>
              {data.vendor_document_expiry.map((doc, idx) => (
                <tr key={`${doc.vendor_id}-${doc.document_type}-${idx}`} className="border-b border-secondary-100">
                  <td className="px-3 py-2 text-secondary-900">{doc.vendor_name}</td>
                  <td className="px-3 py-2 text-secondary-700">{doc.document_type}</td>
                  <td className="px-3 py-2 text-secondary-700">
                    {formatDate(doc.expiry_date)}
                  </td>
                  <td className="px-3 py-2">
                    <Badge
                      variant={doc.days_until_expiry <= 7 ? 'danger' : doc.days_until_expiry <= 14 ? 'warning' : 'default'}
                      size="sm"
                    >
                      {doc.days_until_expiry} days
                    </Badge>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </CardContent>
    </Card>
  );
}

// --- Skeleton ---

function DashboardSkeleton() {
  return (
    <div className="animate-pulse space-y-6">
      <div className="h-20 rounded-lg bg-secondary-100" />
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-6">
        {Array.from({ length: 6 }).map((_, i) => (
          <div key={i} className="h-24 rounded-lg bg-secondary-100" />
        ))}
      </div>
      <div className="h-48 rounded-lg bg-secondary-100" />
    </div>
  );
}

// --- Icons ---

function ClipboardIcon({ className }: { className?: string }) {
  return (
    <svg className={className} fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="currentColor" aria-hidden="true">
      <path strokeLinecap="round" strokeLinejoin="round" d="M9 12h3.75M9 15h3.75M9 18h3.75m3 .75H18a2.25 2.25 0 0 0 2.25-2.25V6.108c0-1.135-.845-2.098-1.976-2.192a48.424 48.424 0 0 0-1.123-.08m-5.801 0c-.065.21-.1.433-.1.664 0 .414.336.75.75.75h4.5a.75.75 0 0 0 .75-.75 2.25 2.25 0 0 0-.1-.664m-5.8 0A2.251 2.251 0 0 1 13.5 2.25H15a2.25 2.25 0 0 1 2.15 1.586m-5.8 0c-.376.023-.75.05-1.124.08C9.095 4.01 8.25 4.973 8.25 6.108V8.25m0 0H4.875c-.621 0-1.125.504-1.125 1.125v11.25c0 .621.504 1.125 1.125 1.125h9.75c.621 0 1.125-.504 1.125-1.125V9.375c0-.621-.504-1.125-1.125-1.125H8.25Z" />
    </svg>
  );
}

function DocumentIcon({ className }: { className?: string }) {
  return (
    <svg className={className} fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="currentColor" aria-hidden="true">
      <path strokeLinecap="round" strokeLinejoin="round" d="M19.5 14.25v-2.625a3.375 3.375 0 0 0-3.375-3.375h-1.5A1.125 1.125 0 0 1 13.5 7.125v-1.5a3.375 3.375 0 0 0-3.375-3.375H8.25m2.25 0H5.625c-.621 0-1.125.504-1.125 1.125v17.25c0 .621.504 1.125 1.125 1.125h12.75c.621 0 1.125-.504 1.125-1.125V11.25a9 9 0 0 0-9-9Z" />
    </svg>
  );
}

function ClockIcon({ className }: { className?: string }) {
  return (
    <svg className={className} fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="currentColor" aria-hidden="true">
      <path strokeLinecap="round" strokeLinejoin="round" d="M12 6v6h4.5m4.5 0a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" />
    </svg>
  );
}

function UsersIcon({ className }: { className?: string }) {
  return (
    <svg className={className} fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="currentColor" aria-hidden="true">
      <path strokeLinecap="round" strokeLinejoin="round" d="M15 19.128a9.38 9.38 0 0 0 2.625.372 9.337 9.337 0 0 0 4.121-.952 4.125 4.125 0 0 0-7.533-2.493M15 19.128v-.003c0-1.113-.285-2.16-.786-3.07M15 19.128v.106A12.318 12.318 0 0 1 8.624 21c-2.331 0-4.512-.645-6.374-1.766l-.001-.109a6.375 6.375 0 0 1 11.964-3.07M12 6.375a3.375 3.375 0 1 1-6.75 0 3.375 3.375 0 0 1 6.75 0Zm8.25 2.25a2.625 2.625 0 1 1-5.25 0 2.625 2.625 0 0 1 5.25 0Z" />
    </svg>
  );
}

function ShoppingCartIcon({ className }: { className?: string }) {
  return (
    <svg className={className} fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="currentColor" aria-hidden="true">
      <path strokeLinecap="round" strokeLinejoin="round" d="M2.25 3h1.386c.51 0 .955.343 1.087.835l.383 1.437M7.5 14.25a3 3 0 0 0-3 3h15.75m-12.75-3h11.218c1.121-2.3 2.1-4.684 2.924-7.138a60.114 60.114 0 0 0-16.536-1.84M7.5 14.25 5.106 5.272M6 20.25a.75.75 0 1 1-1.5 0 .75.75 0 0 1 1.5 0Zm12.75 0a.75.75 0 1 1-1.5 0 .75.75 0 0 1 1.5 0Z" />
    </svg>
  );
}

function ReceiptIcon({ className }: { className?: string }) {
  return (
    <svg className={className} fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="currentColor" aria-hidden="true">
      <path strokeLinecap="round" strokeLinejoin="round" d="M9 14.25l6-6m4.5-3.493V21.75l-3.75-1.5-3.75 1.5-3.75-1.5-3.75 1.5V4.757c0-1.108.806-2.057 1.907-2.185a48.507 48.507 0 0 1 11.186 0c1.1.128 1.907 1.077 1.907 2.185ZM9.75 9h.008v.008H9.75V9Zm.375 0a.375.375 0 1 1-.75 0 .375.375 0 0 1 .75 0Zm4.125 4.5h.008v.008h-.008V13.5Zm.375 0a.375.375 0 1 1-.75 0 .375.375 0 0 1 .75 0Z" />
    </svg>
  );
}
