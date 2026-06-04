import { useQuery, useMutation } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type {
  OperationalDashboard,
  ProjectControlDashboard,
  ExecutiveDashboard,
  DashboardFilter,
  ExportRequest,
  InvoiceAging,
  ProcurementByCategory,
  ProcurementByProject,
  TopVendor,
  VendorConcentrationRisk,
} from '../types';

const OPERATIONAL_KEY = 'reports-operational';
const PROJECT_CONTROL_KEY = 'reports-project-control';
const EXECUTIVE_KEY = 'reports-executive';

interface ReportMetric<T> {
  value: T | null;
  available: boolean;
  unavailable?: string;
}

interface BackendInvoiceAging {
  bracket_0_to_30?: number | undefined;
  bracket0To30?: number | undefined;
  bracket_31_to_60?: number | undefined;
  bracket31To60?: number | undefined;
  bracket_61_to_90?: number | undefined;
  bracket61To90?: number | undefined;
  bracket_over_90?: number | undefined;
  bracketOver90?: number | undefined;
}

interface BackendOperationalDashboard {
  prPending?: ReportMetric<number> | undefined;
  rfqActive?: ReportMetric<number> | undefined;
  rfqOverdue?: ReportMetric<number> | undefined;
  vendorResponseRate?: ReportMetric<number> | undefined;
  poPending?: ReportMetric<number> | undefined;
  invoicePending?: ReportMetric<number> | undefined;
  documentExpiry?: ReportMetric<number> | undefined;
}

interface BackendProjectControlDashboard {
  approvedBudget?: ReportMetric<number> | undefined;
  committedCost?: ReportMetric<number> | undefined;
  actualCost?: ReportMetric<number> | undefined;
  forecastFinalCost?: ReportMetric<number> | undefined;
  budgetVariance?: ReportMetric<number> | undefined;
  costOverrunRisk?: ReportMetric<number> | undefined;
  scheduleVariance?: ReportMetric<number> | undefined;
  contractBalance?: ReportMetric<number> | undefined;
  voValue?: ReportMetric<number> | undefined;
  retentionBalance?: ReportMetric<number> | undefined;
  invoiceAging?: ReportMetric<BackendInvoiceAging> | undefined;
}

interface BackendVendorConcentration {
  vendorId?: string | undefined;
  vendorName?: string | undefined;
  projectId?: string | undefined;
  projectName?: string | undefined;
  percentage?: number | undefined;
}

interface BackendExecutiveDashboard {
  procurementByProject?: ReportMetric<ProcurementByProject[]> | undefined;
  procurementByCategory?: ReportMetric<ProcurementByCategory[]> | undefined;
  costSavings?: ReportMetric<number> | undefined;
  directAppointmentRatio?: ReportMetric<number> | undefined;
  singleBidderRatio?: ReportMetric<number> | undefined;
  vendorConcentration?: ReportMetric<BackendVendorConcentration[]> | undefined;
  top10Vendors?: ReportMetric<TopVendor[]> | undefined;
  cycleTime?: ReportMetric<number> | undefined;
  fraudFlags?: ReportMetric<number> | undefined;
}

interface BackendExportRequest {
  report_type: ExportRequest['report_type'];
  format: ExportRequest['format'];
  filter: DashboardFilter;
  project_id?: string | undefined;
}

/** Build query string from dashboard filter */
function buildFilterParams(filter?: DashboardFilter): string {
  if (!filter) return '';
  const params = new URLSearchParams();
  if (filter.projectId !== undefined) params.set('project_id', filter.projectId);
  if (filter.category !== undefined) params.set('category', filter.category);
  if (filter.vendorId !== undefined) params.set('vendor_id', filter.vendorId);
  if (filter.dateFrom !== undefined) params.set('date_from', filter.dateFrom);
  if (filter.dateTo !== undefined) params.set('date_to', filter.dateTo);
  if (filter.status !== undefined) params.set('status', filter.status);
  const str = params.toString();
  return str ? `?${str}` : '';
}

function metricNumber(metric: ReportMetric<number> | undefined, fallback = 0): number {
  if (!metric?.available || metric.value === null || metric.value === undefined) {
    return fallback;
  }

  return Number(metric.value) || fallback;
}

function metricArray<T>(metric: ReportMetric<T[]> | undefined): T[] {
  if (!metric?.available || !Array.isArray(metric.value)) {
    return [];
  }

  return metric.value;
}

function normalizeInvoiceAging(metric: ReportMetric<BackendInvoiceAging> | undefined): InvoiceAging {
  const value = metric?.available ? metric.value : null;

  return {
    bracket_0_30: Number(value?.bracket_0_to_30 ?? value?.bracket0To30 ?? 0),
    bracket_31_60: Number(value?.bracket_31_to_60 ?? value?.bracket31To60 ?? 0),
    bracket_61_90: Number(value?.bracket_61_to_90 ?? value?.bracket61To90 ?? 0),
    bracket_over_90: Number(value?.bracket_over_90 ?? value?.bracketOver90 ?? 0),
  };
}

function normalizeOperationalDashboard(data: BackendOperationalDashboard): OperationalDashboard {
  return {
    pr_pending_count: metricNumber(data.prPending),
    rfq_active_count: metricNumber(data.rfqActive),
    rfq_overdue_count: metricNumber(data.rfqOverdue),
    vendor_response_rate: metricNumber(data.vendorResponseRate),
    po_pending_issuance_count: metricNumber(data.poPending),
    invoice_pending_verification_count: metricNumber(data.invoicePending),
    vendor_document_expiry_count: metricNumber(data.documentExpiry),
    vendor_document_expiry: [],
    last_updated: new Date().toISOString(),
  };
}

function normalizeProjectControlDashboard(
  data: BackendProjectControlDashboard,
  projectId: string,
): ProjectControlDashboard {
  return {
    project_id: projectId,
    project_name: '',
    approved_budget: metricNumber(data.approvedBudget),
    committed_cost: metricNumber(data.committedCost),
    actual_cost: metricNumber(data.actualCost),
    forecast_final_cost: metricNumber(data.forecastFinalCost),
    budget_variance: metricNumber(data.budgetVariance),
    cost_overrun_risk: metricNumber(data.costOverrunRisk),
    procurement_schedule_variance_days: metricNumber(data.scheduleVariance),
    contract_balance: metricNumber(data.contractBalance),
    vo_value: metricNumber(data.voValue),
    retention_balance: metricNumber(data.retentionBalance),
    invoice_aging: normalizeInvoiceAging(data.invoiceAging),
    last_updated: new Date().toISOString(),
  };
}

function normalizeVendorConcentration(
  items: BackendVendorConcentration[],
): VendorConcentrationRisk[] {
  return items.map((item) => ({
    vendor_id: item.vendorId ?? '',
    vendor_name: item.vendorName ?? 'Unknown Vendor',
    project_id: item.projectId ?? '',
    project_name: item.projectName ?? item.projectId ?? 'Unknown Project',
    percentage: Number(item.percentage ?? 0),
  }));
}

function normalizeExecutiveDashboard(data: BackendExecutiveDashboard): ExecutiveDashboard {
  return {
    total_procurement_by_project: metricArray(data.procurementByProject),
    total_procurement_by_category: metricArray(data.procurementByCategory),
    cost_savings: metricNumber(data.costSavings),
    direct_appointment_ratio: metricNumber(data.directAppointmentRatio),
    single_bidder_ratio: metricNumber(data.singleBidderRatio),
    vendor_concentration_risks: normalizeVendorConcentration(metricArray(data.vendorConcentration)),
    top_vendors: metricArray(data.top10Vendors),
    procurement_cycle_time_days: metricNumber(data.cycleTime),
    fraud_red_flags: {
      total_active: metricNumber(data.fraudFlags),
    },
    last_updated: new Date().toISOString(),
  };
}

// --- Operational Dashboard (Req 17.1) ---

export function useOperationalDashboard(filter?: DashboardFilter) {
  return useQuery({
    queryKey: [OPERATIONAL_KEY, filter],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<BackendOperationalDashboard>>(
        `/reports/operational${buildFilterParams(filter)}`,
      );
      return normalizeOperationalDashboard(response.data.data);
    },
    staleTime: 5 * 60 * 1000, // 5 minutes (Req 17.8)
  });
}

// --- Project Control Dashboard (Req 17.2) ---

export function useProjectControlDashboard(projectId: string, filter?: DashboardFilter) {
  return useQuery({
    queryKey: [PROJECT_CONTROL_KEY, projectId, filter],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<BackendProjectControlDashboard>>(
        `/reports/project-control/${projectId}${buildFilterParams(filter)}`,
      );
      return normalizeProjectControlDashboard(response.data.data, projectId);
    },
    enabled: !!projectId,
    staleTime: 5 * 60 * 1000, // 5 minutes (Req 17.8)
  });
}

// --- Executive Dashboard (Req 17.3) ---

export function useExecutiveDashboard(filter?: DashboardFilter) {
  return useQuery({
    queryKey: [EXECUTIVE_KEY, filter],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<BackendExecutiveDashboard>>(
        `/reports/executive${buildFilterParams(filter)}`,
      );
      return normalizeExecutiveDashboard(response.data.data);
    },
    staleTime: 5 * 60 * 1000, // 5 minutes (Req 17.8)
  });
}

// --- Export (Req 17.7) ---

export function useReportExport() {
  return useMutation({
    mutationFn: async (request: ExportRequest) => {
      const payload: BackendExportRequest = {
        report_type: request.report_type,
        format: request.format,
        filter: request.filters,
        project_id: request.project_id,
      };
      const response = await apiClient.post<Blob>(
        '/reports/export',
        payload,
        { responseType: 'blob' },
      );
      return response.data;
    },
    onSuccess: (blob, variables) => {
      const extension = variables.format === 'excel' ? 'xlsx' : 'pdf';
      const filename = `${variables.report_type}_report.${extension}`;
      const url = window.URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.download = filename;
      document.body.appendChild(link);
      link.click();
      document.body.removeChild(link);
      window.URL.revokeObjectURL(url);
    },
  });
}
