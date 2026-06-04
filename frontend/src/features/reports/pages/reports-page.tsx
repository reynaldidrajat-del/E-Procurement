import { useState } from 'react';
import { OperationalDashboard } from '../components/operational-dashboard';
import { ProjectControlDashboard } from '../components/project-control-dashboard';
import { ExecutiveDashboard } from '../components/executive-dashboard';
import { ExceptionReportList } from '../components/exception-report-list';
import { FraudFlagsDashboard } from '../components/fraud-flags-dashboard';
import { ProcurementHealthOverview } from '../components/procurement-health-overview';
import { DashboardFilterPanel } from '../components/dashboard-filter-panel';
import { ExportButtons } from '../components/export-buttons';
import { DocumentSection, KpiCard, KpiGrid, PageHeader } from '@/components/shared/operational-layout';
import { useExecutiveDashboard } from '../hooks/use-dashboards';
import { useProjects } from '@/features/projects/hooks/use-projects';
import { useVendors } from '@/features/vendors/hooks/use-vendors';
import type { DashboardFilter, ExecutiveDashboard as ExecutiveData } from '../types';

type ReportTab = 'purchase-analysis' | 'operational' | 'project-control' | 'executive' | 'exceptions' | 'fraud';

const REPORT_TABS: Array<{ id: ReportTab; label: string }> = [
  { id: 'purchase-analysis', label: 'Purchase Analysis' },
  { id: 'operational', label: 'Operational' },
  { id: 'project-control', label: 'Project Control' },
  { id: 'executive', label: 'Executive' },
  { id: 'exceptions', label: 'Exceptions' },
  { id: 'fraud', label: 'Fraud Flags' },
];

export function ReportsPage() {
  const [activeTab, setActiveTab] = useState<ReportTab>('purchase-analysis');
  const { data: projectsResponse, isLoading: isProjectsLoading } = useProjects();
  const { data: vendorsResponse } = useVendors();

  const projects =
    projectsResponse?.data.map((project) => ({
      id: project.id,
      name: project.name,
    })) ?? [];
  const vendors =
    vendorsResponse?.data.map((vendor) => ({
      id: vendor.id,
      name: vendor.vendorName,
    })) ?? [];

  return (
    <div className="space-y-6">
      <PageHeader
        eyebrow="Reporting and Governance"
        title="Reports"
        description="Purchase analysis, operational dashboards, exceptions, fraud flags, and exportable report views."
      />

      <ProcurementHealthOverview />

      <div className="border-b border-secondary-200">
        <nav className="-mb-px flex flex-wrap gap-6" aria-label="Report views">
          {REPORT_TABS.map((tab) => (
            <button
              key={tab.id}
              type="button"
              onClick={() => setActiveTab(tab.id)}
              className={`border-b-2 pb-3 text-sm font-medium transition-colors ${
                activeTab === tab.id
                  ? 'border-primary-500 text-primary-600'
                  : 'border-transparent text-secondary-500 hover:border-secondary-300 hover:text-secondary-700'
              }`}
            >
              {tab.label}
            </button>
          ))}
        </nav>
      </div>

      {activeTab === 'purchase-analysis' && (
        <PurchaseAnalysisReport projects={projects} vendors={vendors} />
      )}

      {activeTab === 'operational' && (
        <OperationalDashboard projects={projects} vendors={vendors} />
      )}

      {activeTab === 'project-control' && (
        isProjectsLoading ? (
          <div className="h-64 animate-pulse rounded-lg bg-secondary-100" />
        ) : (
          <ProjectControlDashboard projects={projects} vendors={vendors} />
        )
      )}

      {activeTab === 'executive' && (
        <ExecutiveDashboard projects={projects} vendors={vendors} />
      )}

      {activeTab === 'exceptions' && <ExceptionReportList />}

      {activeTab === 'fraud' && <FraudFlagsDashboard />}
    </div>
  );
}

function PurchaseAnalysisReport({
  projects,
  vendors,
}: {
  projects: Array<{ id: string; name: string }>;
  vendors: Array<{ id: string; name: string }>;
}) {
  const [filter, setFilter] = useState<DashboardFilter>({});
  const { data, isLoading, error } = useExecutiveDashboard(filter);

  if (isLoading) {
    return <div className="h-96 animate-pulse rounded-md bg-secondary-100" />;
  }

  if (error || !data) {
    return (
      <div className="rounded-md bg-red-50 p-4 text-sm text-red-700" role="alert">
        Failed to load purchase analysis. Please try again.
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <DashboardFilterPanel
        filter={filter}
        onFilterChange={setFilter}
        projects={projects}
        vendors={vendors}
      />

      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h2 className="text-xl font-semibold text-secondary-950">Purchase Analysis</h2>
          <p className="text-sm text-secondary-600">
            Chart and table view for procurement value, suppliers, savings, and sourcing risk.
          </p>
        </div>
        <div className="flex gap-2">
          <button
            type="button"
            className="rounded-md border border-secondary-300 px-3 py-2 text-sm font-medium text-secondary-700 hover:bg-secondary-50"
          >
            Print Preview
          </button>
          <ExportButtons reportType="executive" filters={filter} />
        </div>
      </div>

      <PurchaseAnalysisSummary data={data} />

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <PurchaseValueBars
          title="Purchase Value by Project"
          rows={data.total_procurement_by_project.map((item) => ({
            label: item.project_name,
            value: item.total_value,
          }))}
        />
        <PurchaseValueBars
          title="Purchase Value by Category"
          rows={data.total_procurement_by_category.map((item) => ({
            label: item.category,
            value: item.total_value,
          }))}
        />
      </div>

      <DocumentSection
        title="Top Vendors by Awarded Value"
        description="Reference-style table output for review, print, and export."
      >
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b border-secondary-200">
                <th className="px-3 py-2 text-left font-medium text-secondary-600">Vendor</th>
                <th className="px-3 py-2 text-right font-medium text-secondary-600">Awarded Value</th>
              </tr>
            </thead>
            <tbody>
              {data.top_vendors.map((vendor) => (
                <tr key={vendor.vendor_id} className="border-b border-secondary-100">
                  <td className="px-3 py-2 text-secondary-900">{vendor.vendor_name}</td>
                  <td className="px-3 py-2 text-right font-medium text-secondary-900">
                    {formatCurrency(vendor.awarded_value)}
                  </td>
                </tr>
              ))}
              {data.top_vendors.length === 0 && (
                <tr>
                  <td colSpan={2} className="px-3 py-8 text-center text-secondary-500">
                    No vendor award data available.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </DocumentSection>
    </div>
  );
}

function PurchaseAnalysisSummary({ data }: { data: ExecutiveData }) {
  const projectValue = data.total_procurement_by_project.reduce((sum, item) => sum + item.total_value, 0);
  const categoryValue = data.total_procurement_by_category.reduce((sum, item) => sum + item.total_value, 0);

  return (
    <KpiGrid columns="five">
      <KpiCard label="Total Purchase Value" value={formatCurrency(Math.max(projectValue, categoryValue))} tone="info" />
      <KpiCard label="Cost Savings" value={formatCurrency(data.cost_savings)} tone="success" />
      <KpiCard label="Direct Appointment" value={`${data.direct_appointment_ratio.toFixed(1)}%`} tone={data.direct_appointment_ratio > 20 ? 'warning' : 'info'} />
      <KpiCard label="Single Bidder" value={`${data.single_bidder_ratio.toFixed(1)}%`} tone={data.single_bidder_ratio > 30 ? 'warning' : 'info'} />
      <KpiCard label="Cycle Time" value={`${data.procurement_cycle_time_days} days`} />
    </KpiGrid>
  );
}

function PurchaseValueBars({
  title,
  rows,
}: {
  title: string;
  rows: Array<{ label: string; value: number }>;
}) {
  const topRows = rows.slice(0, 10);
  const maxValue = Math.max(...topRows.map((row) => row.value), 1);

  return (
    <DocumentSection title={title}>
      <div className="space-y-3">
        {topRows.map((row) => (
          <div key={`${title}-${row.label}`}>
            <div className="mb-1 flex items-center justify-between gap-3 text-sm">
              <span className="truncate font-medium text-secondary-800">{row.label}</span>
              <span className="font-semibold text-secondary-950">{formatCurrency(row.value)}</span>
            </div>
            <div className="h-3 overflow-hidden rounded-full bg-secondary-100">
              <div
                className="h-full rounded-full bg-primary-600"
                style={{ width: `${Math.max(4, (row.value / maxValue) * 100)}%` }}
              />
            </div>
          </div>
        ))}
        {topRows.length === 0 && (
          <p className="py-8 text-center text-sm text-secondary-500">No purchase value data available.</p>
        )}
      </div>
    </DocumentSection>
  );
}

function formatCurrency(value: number): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(value);
}
