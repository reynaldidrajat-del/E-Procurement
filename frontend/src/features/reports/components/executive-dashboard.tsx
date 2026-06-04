import { useState } from 'react';
import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  PieChart,
  Pie,
  Cell,
  Legend,
} from 'recharts';
import { Card, CardHeader, CardTitle, CardContent, Badge } from '@/components/ui';
import { formatDateTime } from '@/lib/utils';
import { useExecutiveDashboard } from '../hooks/use-dashboards';
import { DashboardFilterPanel } from './dashboard-filter-panel';
import { ExportButtons } from './export-buttons';
import type { DashboardFilter, ExecutiveDashboard as ExecutiveData } from '../types';

interface ExecutiveDashboardProps {
  projects?: Array<{ id: string; name: string }>;
  categories?: string[];
  vendors?: Array<{ id: string; name: string }>;
}

const CHART_COLORS = [
  '#3b82f6', '#10b981', '#f59e0b', '#ef4444', '#8b5cf6',
  '#06b6d4', '#ec4899', '#84cc16', '#f97316', '#6366f1',
];

/**
 * Executive Dashboard (Req 17.3)
 * Shows procurement analytics: value by project/category, cost savings,
 * direct appointment ratio, single bidder ratio, vendor concentration,
 * top vendors, cycle time, and fraud red flags.
 */
export function ExecutiveDashboard({
  projects = [],
  categories = [],
  vendors = [],
}: ExecutiveDashboardProps) {
  const [filter, setFilter] = useState<DashboardFilter>({});
  const { data, isLoading, error } = useExecutiveDashboard(filter);

  if (isLoading) {
    return <DashboardSkeleton />;
  }

  if (error) {
    return (
      <div className="rounded-md bg-red-50 p-4 text-sm text-red-700" role="alert">
        Failed to load executive dashboard. Please try again.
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
          <h2 className="text-xl font-semibold text-secondary-900">Executive Dashboard</h2>
          {data?.last_updated && (
            <p className="text-xs text-secondary-500">
              Last updated: {formatDateTime(data.last_updated)}
            </p>
          )}
        </div>
        <ExportButtons reportType="executive" filters={filter} />
      </div>

      {data && (
        <>
          {/* Key Metrics */}
          <KeyMetrics data={data} />

          {/* Charts Row 1 */}
          <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
            <ProcurementByProjectChart data={data} />
            <ProcurementByCategoryChart data={data} />
          </div>

          {/* Top Vendors */}
          <TopVendorsChart data={data} />

          {/* Risk Indicators */}
          <RiskIndicators data={data} />
        </>
      )}
    </div>
  );
}

// --- Key Metrics ---

function KeyMetrics({ data }: { data: ExecutiveData }) {
  return (
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <MetricCard
        label="Cost Savings"
        value={formatCurrency(data.cost_savings)}
        description="Difference between highest bid and awarded bid"
        variant="success"
      />
      <MetricCard
        label="Direct Appointment Ratio"
        value={`${data.direct_appointment_ratio.toFixed(1)}%`}
        description="POs without competitive bidding"
        variant={data.direct_appointment_ratio > 20 ? 'danger' : 'info'}
      />
      <MetricCard
        label="Single Bidder Ratio"
        value={`${data.single_bidder_ratio.toFixed(1)}%`}
        description="RFQs with only one responsive bid"
        variant={data.single_bidder_ratio > 30 ? 'warning' : 'info'}
      />
      <MetricCard
        label="Procurement Cycle Time"
        value={`${data.procurement_cycle_time_days} days`}
        description="PR approval to PO issuance"
        variant="info"
      />
    </div>
  );
}

function MetricCard({
  label,
  value,
  description,
  variant,
}: {
  label: string;
  value: string;
  description: string;
  variant: 'success' | 'warning' | 'danger' | 'info';
}) {
  const borderColors = {
    success: 'border-l-green-500',
    warning: 'border-l-yellow-500',
    danger: 'border-l-red-500',
    info: 'border-l-blue-500',
  };

  return (
    <Card className={`border-l-4 ${borderColors[variant]}`}>
      <CardContent className="p-4">
        <p className="text-xs font-medium text-secondary-500">{label}</p>
        <p className="mt-1 text-xl font-bold text-secondary-900">{value}</p>
        <p className="mt-1 text-xs text-secondary-400">{description}</p>
      </CardContent>
    </Card>
  );
}

// --- Procurement by Project Chart ---

function ProcurementByProjectChart({ data }: { data: ExecutiveData }) {
  const chartData = data.total_procurement_by_project.slice(0, 10);

  if (chartData.length === 0) {
    return (
      <Card>
        <CardHeader>
          <CardTitle>Procurement Value by Project</CardTitle>
        </CardHeader>
        <CardContent>
          <DataUnavailable />
        </CardContent>
      </Card>
    );
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Procurement Value by Project</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="h-72">
          <ResponsiveContainer width="100%" height="100%">
            <BarChart
              data={chartData}
              layout="vertical"
              margin={{ top: 5, right: 30, left: 80, bottom: 5 }}
            >
              <CartesianGrid strokeDasharray="3 3" />
              <XAxis type="number" fontSize={11} tickFormatter={(v: number) => formatCompact(v)} />
              <YAxis
                type="category"
                dataKey="project_name"
                fontSize={11}
                width={75}
                tickFormatter={(v: string) => v.length > 12 ? `${v.slice(0, 12)}...` : v}
              />
              <Tooltip formatter={(value: number) => formatCurrency(value)} />
              <Bar dataKey="total_value" fill="#3b82f6" radius={[0, 4, 4, 0]} />
            </BarChart>
          </ResponsiveContainer>
        </div>
      </CardContent>
    </Card>
  );
}

// --- Procurement by Category Chart ---

function ProcurementByCategoryChart({ data }: { data: ExecutiveData }) {
  const chartData = data.total_procurement_by_category.slice(0, 8);

  if (chartData.length === 0) {
    return (
      <Card>
        <CardHeader>
          <CardTitle>Procurement Value by Category</CardTitle>
        </CardHeader>
        <CardContent>
          <DataUnavailable />
        </CardContent>
      </Card>
    );
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Procurement Value by Category</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="h-72">
          <ResponsiveContainer width="100%" height="100%">
            <PieChart>
              <Pie
                data={chartData}
                cx="50%"
                cy="50%"
                outerRadius={90}
                dataKey="total_value"
                nameKey="category"
                label={({ category, percent }: { category: string; percent: number }) =>
                  `${category}: ${(percent * 100).toFixed(0)}%`
                }
                labelLine={false}
              >
                {chartData.map((_, index) => (
                  <Cell key={`cell-${index}`} fill={CHART_COLORS[index % CHART_COLORS.length]} />
                ))}
              </Pie>
              <Tooltip formatter={(value: number) => formatCurrency(value)} />
              <Legend />
            </PieChart>
          </ResponsiveContainer>
        </div>
      </CardContent>
    </Card>
  );
}

// --- Top Vendors Chart ---

function TopVendorsChart({ data }: { data: ExecutiveData }) {
  const topVendors = data.top_vendors.slice(0, 10);

  if (topVendors.length === 0) {
    return null;
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Top 10 Vendors by Awarded Value</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="h-72">
          <ResponsiveContainer width="100%" height="100%">
            <BarChart
              data={topVendors}
              margin={{ top: 10, right: 30, left: 20, bottom: 40 }}
            >
              <CartesianGrid strokeDasharray="3 3" />
              <XAxis
                dataKey="vendor_name"
                fontSize={11}
                angle={-30}
                textAnchor="end"
                height={60}
                tickFormatter={(v: string) => v.length > 15 ? `${v.slice(0, 15)}...` : v}
              />
              <YAxis fontSize={11} tickFormatter={(v: number) => formatCompact(v)} />
              <Tooltip formatter={(value: number) => formatCurrency(value)} />
              <Bar dataKey="awarded_value" fill="#10b981" radius={[4, 4, 0, 0]} />
            </BarChart>
          </ResponsiveContainer>
        </div>
      </CardContent>
    </Card>
  );
}

// --- Risk Indicators ---

function RiskIndicators({ data }: { data: ExecutiveData }) {
  return (
    <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
      {/* Vendor Concentration Risks */}
      <Card>
        <CardHeader>
          <CardTitle>Vendor Concentration Risk</CardTitle>
        </CardHeader>
        <CardContent>
          {data.vendor_concentration_risks.length === 0 ? (
            <div className="rounded-lg border border-dashed border-secondary-300 p-6 text-center">
              <p className="text-sm text-secondary-500">No concentration risks detected</p>
            </div>
          ) : (
            <div className="space-y-3">
              {data.vendor_concentration_risks.map((risk) => (
                <div
                  key={`${risk.vendor_id}-${risk.project_id}`}
                  className="flex items-center justify-between rounded-lg border border-red-200 bg-red-50 p-3"
                >
                  <div>
                    <p className="text-sm font-medium text-secondary-900">{risk.vendor_name}</p>
                    <p className="text-xs text-secondary-500">{risk.project_name}</p>
                  </div>
                  <Badge variant="danger" size="sm">
                    {risk.percentage.toFixed(1)}%
                  </Badge>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>

      {/* Fraud Red Flags Summary */}
      <Card>
        <CardHeader>
          <CardTitle>Fraud Red Flags</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="space-y-3">
            <FraudFlagItem
              label="Active fraud flags"
              count={data.fraud_red_flags.total_active}
            />
          </div>
        </CardContent>
      </Card>
    </div>
  );
}

function FraudFlagItem({ label, count }: { label: string; count: number }) {
  return (
    <div className="flex items-center justify-between rounded-lg border border-secondary-200 p-3">
      <p className="text-sm text-secondary-700">{label}</p>
      <Badge variant={count > 0 ? 'danger' : 'success'} size="sm">
        {count}
      </Badge>
    </div>
  );
}

// --- Data Unavailable (Req 17.10) ---

function DataUnavailable() {
  return (
    <div className="flex h-64 items-center justify-center">
      <div className="text-center">
        <svg
          className="mx-auto h-10 w-10 text-secondary-300"
          fill="none"
          viewBox="0 0 24 24"
          strokeWidth={1.5}
          stroke="currentColor"
          aria-hidden="true"
        >
          <path
            strokeLinecap="round"
            strokeLinejoin="round"
            d="M3.75 3v11.25A2.25 2.25 0 0 0 6 16.5h2.25M3.75 3h-1.5m1.5 0h16.5m0 0h1.5m-1.5 0v11.25A2.25 2.25 0 0 1 18 16.5h-2.25m-7.5 0h7.5m-7.5 0-1 3m8.5-3 1 3m0 0 .5 1.5m-.5-1.5h-9.5m0 0-.5 1.5"
          />
        </svg>
        <p className="mt-2 text-sm text-secondary-500">Data unavailable</p>
      </div>
    </div>
  );
}

// --- Skeleton ---

function DashboardSkeleton() {
  return (
    <div className="animate-pulse space-y-6">
      <div className="h-20 rounded-lg bg-secondary-100" />
      <div className="grid grid-cols-4 gap-4">
        {Array.from({ length: 4 }).map((_, i) => (
          <div key={i} className="h-24 rounded-lg bg-secondary-100" />
        ))}
      </div>
      <div className="grid grid-cols-2 gap-6">
        <div className="h-80 rounded-lg bg-secondary-100" />
        <div className="h-80 rounded-lg bg-secondary-100" />
      </div>
      <div className="h-80 rounded-lg bg-secondary-100" />
    </div>
  );
}

// --- Helpers ---

function formatCurrency(value: number): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(value);
}

function formatCompact(value: number): string {
  if (value >= 1_000_000_000) return `${(value / 1_000_000_000).toFixed(1)}B`;
  if (value >= 1_000_000) return `${(value / 1_000_000).toFixed(1)}M`;
  if (value >= 1_000) return `${(value / 1_000).toFixed(1)}K`;
  return String(value);
}
