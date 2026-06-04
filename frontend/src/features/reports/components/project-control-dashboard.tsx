import { useEffect, useState } from 'react';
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
import { Card, CardHeader, CardTitle, CardContent, Badge, Select } from '@/components/ui';
import { formatDateTime } from '@/lib/utils';
import { useProjectControlDashboard } from '../hooks/use-dashboards';
import { DashboardFilterPanel } from './dashboard-filter-panel';
import { ExportButtons } from './export-buttons';
import type { DashboardFilter, ProjectControlDashboard as ProjectControlData } from '../types';

interface ProjectControlDashboardProps {
  projects: Array<{ id: string; name: string }>;
  categories?: string[];
  vendors?: Array<{ id: string; name: string }>;
}

const AGING_COLORS = ['#22c55e', '#eab308', '#f97316', '#ef4444'];

/**
 * Project Control Dashboard (Req 17.2)
 * Shows budget charts, cost metrics, schedule variance, and invoice aging.
 */
export function ProjectControlDashboard({
  projects,
  categories = [],
  vendors = [],
}: ProjectControlDashboardProps) {
  const [selectedProjectId, setSelectedProjectId] = useState<string>(
    projects[0]?.id ?? '',
  );
  const [filter, setFilter] = useState<DashboardFilter>({});
  const { data, isLoading, error } = useProjectControlDashboard(selectedProjectId, filter);

  const projectOptions = projects.map((p) => ({ value: p.id, label: p.name }));

  useEffect(() => {
    if (!selectedProjectId && projects[0]) {
      setSelectedProjectId(projects[0].id);
    }
  }, [projects, selectedProjectId]);

  if (projects.length === 0) {
    return (
      <div className="rounded-lg border border-dashed border-secondary-300 p-8 text-center">
        <p className="text-sm text-secondary-500">
          Project control dashboard requires at least one project.
        </p>
      </div>
    );
  }

  if (isLoading) {
    return <DashboardSkeleton />;
  }

  if (error) {
    return (
      <div className="rounded-md bg-red-50 p-4 text-sm text-red-700" role="alert">
        Failed to load project control dashboard. Please try again.
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Project Selector */}
      <div className="flex items-center gap-4">
        <div className="w-64">
          <Select
            label="Select Project"
            options={projectOptions}
            value={selectedProjectId}
            onChange={(e) => setSelectedProjectId(e.target.value)}
            aria-label="Select project for dashboard"
          />
        </div>
      </div>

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
          <h2 className="text-xl font-semibold text-secondary-900">Project Control Dashboard</h2>
          {data?.last_updated && (
            <p className="text-xs text-secondary-500">
              Last updated: {formatDateTime(data.last_updated)}
            </p>
          )}
        </div>
        <ExportButtons
          reportType="project_control"
          filters={filter}
          projectId={selectedProjectId}
        />
      </div>

      {data && (
        <>
          {/* Budget Metrics */}
          <BudgetMetrics data={data} />

          {/* Charts Row */}
          <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
            <BudgetChart data={data} />
            <InvoiceAgingChart data={data} />
          </div>

          {/* Additional Metrics */}
          <AdditionalMetrics data={data} />
        </>
      )}
    </div>
  );
}

// --- Budget Metrics Cards ---

function BudgetMetrics({ data }: { data: ProjectControlData }) {
  const metrics = [
    { label: 'Approved Budget', value: data.approved_budget, format: 'currency' },
    { label: 'Committed Cost', value: data.committed_cost, format: 'currency' },
    { label: 'Actual Cost', value: data.actual_cost, format: 'currency' },
    { label: 'Forecast Final Cost', value: data.forecast_final_cost, format: 'currency' },
    {
      label: 'Budget Variance',
      value: data.budget_variance,
      format: 'currency',
      variant: data.budget_variance >= 0 ? 'positive' : 'negative',
    },
    {
      label: 'Cost Overrun Risk',
      value: data.cost_overrun_risk,
      format: 'currency',
      variant: data.cost_overrun_risk <= 0 ? 'positive' : 'negative',
    },
  ] as const;

  return (
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-6">
      {metrics.map((metric) => (
        <Card key={metric.label}>
          <CardContent className="p-4">
            <p className="text-xs font-medium text-secondary-500">{metric.label}</p>
            <p
              className={`mt-1 text-lg font-bold ${
                'variant' in metric
                  ? metric.variant === 'positive'
                    ? 'text-green-700'
                    : 'text-red-700'
                  : 'text-secondary-900'
              }`}
            >
              {formatCurrency(metric.value)}
            </p>
          </CardContent>
        </Card>
      ))}
    </div>
  );
}

// --- Budget Bar Chart ---

function BudgetChart({ data }: { data: ProjectControlData }) {
  const chartData = [
    { name: 'Approved', value: data.approved_budget },
    { name: 'Committed', value: data.committed_cost },
    { name: 'Actual', value: data.actual_cost },
    { name: 'Forecast', value: data.forecast_final_cost },
  ];

  return (
    <Card>
      <CardHeader>
        <CardTitle>Budget Overview</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="h-64">
          <ResponsiveContainer width="100%" height="100%">
            <BarChart data={chartData} margin={{ top: 10, right: 30, left: 20, bottom: 5 }}>
              <CartesianGrid strokeDasharray="3 3" />
              <XAxis dataKey="name" fontSize={12} />
              <YAxis fontSize={12} tickFormatter={(v: number) => formatCompact(v)} />
              <Tooltip formatter={(value: number) => formatCurrency(value)} />
              <Bar dataKey="value" fill="#3b82f6" radius={[4, 4, 0, 0]} />
            </BarChart>
          </ResponsiveContainer>
        </div>
      </CardContent>
    </Card>
  );
}

// --- Invoice Aging Pie Chart ---

function InvoiceAgingChart({ data }: { data: ProjectControlData }) {
  const agingData = [
    { name: '0-30 days', value: data.invoice_aging.bracket_0_30 },
    { name: '31-60 days', value: data.invoice_aging.bracket_31_60 },
    { name: '61-90 days', value: data.invoice_aging.bracket_61_90 },
    { name: '> 90 days', value: data.invoice_aging.bracket_over_90 },
  ];

  const hasData = agingData.some((d) => d.value > 0);

  return (
    <Card>
      <CardHeader>
        <CardTitle>Invoice Aging</CardTitle>
      </CardHeader>
      <CardContent>
        {hasData ? (
          <div className="h-64">
            <ResponsiveContainer width="100%" height="100%">
              <PieChart>
                <Pie
                  data={agingData}
                  cx="50%"
                  cy="50%"
                  outerRadius={80}
                  dataKey="value"
                  label={({ name, value }: { name: string; value: number }) =>
                    `${name}: ${formatCurrency(value)}`
                  }
                  labelLine={false}
                >
                  {agingData.map((_, index) => (
                    <Cell key={`cell-${index}`} fill={AGING_COLORS[index]} />
                  ))}
                </Pie>
                <Tooltip formatter={(value: number) => formatCurrency(value)} />
                <Legend />
              </PieChart>
            </ResponsiveContainer>
          </div>
        ) : (
          <div className="flex h-64 items-center justify-center">
            <p className="text-sm text-secondary-500">No invoice aging data available</p>
          </div>
        )}
      </CardContent>
    </Card>
  );
}

// --- Additional Metrics ---

function AdditionalMetrics({ data }: { data: ProjectControlData }) {
  return (
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <Card>
        <CardContent className="p-4">
          <p className="text-xs font-medium text-secondary-500">Schedule Variance</p>
          <p className="mt-1 text-lg font-bold text-secondary-900">
            {data.procurement_schedule_variance_days} days
          </p>
          <Badge
            variant={data.procurement_schedule_variance_days <= 0 ? 'success' : 'danger'}
            size="sm"
          >
            {data.procurement_schedule_variance_days <= 0 ? 'On Track' : 'Delayed'}
          </Badge>
        </CardContent>
      </Card>
      <Card>
        <CardContent className="p-4">
          <p className="text-xs font-medium text-secondary-500">Contract Balance</p>
          <p className="mt-1 text-lg font-bold text-secondary-900">
            {formatCurrency(data.contract_balance)}
          </p>
        </CardContent>
      </Card>
      <Card>
        <CardContent className="p-4">
          <p className="text-xs font-medium text-secondary-500">VO Value</p>
          <p className="mt-1 text-lg font-bold text-secondary-900">
            {formatCurrency(data.vo_value)}
          </p>
        </CardContent>
      </Card>
      <Card>
        <CardContent className="p-4">
          <p className="text-xs font-medium text-secondary-500">Retention Balance</p>
          <p className="mt-1 text-lg font-bold text-secondary-900">
            {formatCurrency(data.retention_balance)}
          </p>
        </CardContent>
      </Card>
    </div>
  );
}

// --- Skeleton ---

function DashboardSkeleton() {
  return (
    <div className="animate-pulse space-y-6">
      <div className="h-16 rounded-lg bg-secondary-100" />
      <div className="h-20 rounded-lg bg-secondary-100" />
      <div className="grid grid-cols-6 gap-4">
        {Array.from({ length: 6 }).map((_, i) => (
          <div key={i} className="h-20 rounded-lg bg-secondary-100" />
        ))}
      </div>
      <div className="grid grid-cols-2 gap-6">
        <div className="h-72 rounded-lg bg-secondary-100" />
        <div className="h-72 rounded-lg bg-secondary-100" />
      </div>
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
