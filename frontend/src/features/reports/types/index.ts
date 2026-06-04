// --- Fraud Detection & Exception Report Types (Req 18.1–18.6) ---

/** Fraud flag severity levels */
export const FRAUD_SEVERITIES = ['critical', 'high', 'medium', 'low'] as const;
export type FraudSeverity = (typeof FRAUD_SEVERITIES)[number];

/** Fraud flag status */
export const FRAUD_FLAG_STATUSES = ['open', 'investigating', 'resolved', 'dismissed'] as const;
export type FraudFlagStatus = (typeof FRAUD_FLAG_STATUSES)[number];

/** Fraud flag types (Req 18.1) */
export const FRAUD_FLAG_TYPES = [
  'multiple_awards_same_project',
  'vendor_concentration_risk',
  'bid_price_collusion',
  'shared_bank_account',
  'shared_contact_info',
  'late_vendor_registration',
  'threshold_manipulation',
  'split_order_pattern',
  'frequent_direct_appointment',
  'post_deadline_scope_change',
] as const;
export type FraudFlagType = (typeof FRAUD_FLAG_TYPES)[number];

/** Human-readable labels for fraud flag types */
export const FRAUD_FLAG_TYPE_LABELS: Record<FraudFlagType, string> = {
  multiple_awards_same_project: 'Multiple Awards (Same Project)',
  vendor_concentration_risk: 'Vendor Concentration Risk',
  bid_price_collusion: 'Bid Price Collusion',
  shared_bank_account: 'Shared Bank Account',
  shared_contact_info: 'Shared Contact Info',
  late_vendor_registration: 'Late Vendor Registration',
  threshold_manipulation: 'Threshold Manipulation',
  split_order_pattern: 'Split Order Pattern',
  frequent_direct_appointment: 'Frequent Direct Appointment',
  post_deadline_scope_change: 'Post-Deadline Scope Change',
};

/** Severity display configuration */
export const SEVERITY_CONFIG: Record<FraudSeverity, { label: string; color: string; bgColor: string; borderColor: string }> = {
  critical: { label: 'Critical', color: 'text-red-800', bgColor: 'bg-red-100', borderColor: 'border-red-300' },
  high: { label: 'High', color: 'text-orange-800', bgColor: 'bg-orange-100', borderColor: 'border-orange-300' },
  medium: { label: 'Medium', color: 'text-yellow-800', bgColor: 'bg-yellow-100', borderColor: 'border-yellow-300' },
  low: { label: 'Low', color: 'text-blue-800', bgColor: 'bg-blue-100', borderColor: 'border-blue-300' },
};

/** Fraud flag response from API (Req 18.1) */
export interface FraudFlag {
  id: string;
  flag_type: FraudFlagType;
  severity: FraudSeverity;
  object_type: string;
  object_id: string;
  vendor_id: string | undefined;
  description: string;
  evidence: Record<string, unknown>;
  status: FraudFlagStatus;
  detected_at: string;
  resolved_at: string | undefined;
  resolved_by: string | undefined;
}

/** Risk level classification (Req 18.5) */
export const RISK_LEVELS = ['low', 'medium', 'high', 'restricted'] as const;
export type RiskLevel = (typeof RISK_LEVELS)[number];

/** Risk level display configuration */
export const RISK_LEVEL_CONFIG: Record<RiskLevel, { label: string; color: string; bgColor: string; range: string }> = {
  low: { label: 'Low Risk', color: 'text-green-700', bgColor: 'bg-green-100', range: '75–100' },
  medium: { label: 'Medium Risk', color: 'text-yellow-700', bgColor: 'bg-yellow-100', range: '50–74' },
  high: { label: 'High Risk', color: 'text-orange-700', bgColor: 'bg-orange-100', range: '25–49' },
  restricted: { label: 'Restricted', color: 'text-red-700', bgColor: 'bg-red-100', range: '0–24' },
};

/** Risk score parameters (Req 18.4) */
export interface RiskParameters {
  legal_docs_complete: number;
  tax_compliance: number;
  financial_stability: number;
  technical_capability: number;
  delivery_performance: number;
  quality_performance: number;
  claim_history: number;
  document_expiry: number;
  concentration_risk: number;
}

/** Risk weights configuration */
export interface RiskWeights {
  legal_completeness: number;
  tax_compliance: number;
  financial_stability: number;
  technical_capability: number;
  delivery_performance: number;
  quality_performance: number;
  claim_history: number;
  document_expiry: number;
  concentration_risk: number;
}

/** Vendor risk score response (Req 18.4, 18.5) */
export interface VendorRiskScore {
  vendor_id: string;
  vendor_name: string;
  risk_score: number;
  risk_level: RiskLevel;
  parameters: RiskParameters;
  weights: RiskWeights;
}

/** Risk parameter labels for display */
export const RISK_PARAMETER_LABELS: Record<keyof RiskParameters, string> = {
  legal_docs_complete: 'Legal Completeness',
  tax_compliance: 'Tax Compliance',
  financial_stability: 'Financial Stability',
  technical_capability: 'Technical Capability',
  delivery_performance: 'Delivery Performance',
  quality_performance: 'Quality Performance',
  claim_history: 'Claim History',
  document_expiry: 'Document Expiry',
  concentration_risk: 'Concentration Risk',
};

/** Exception report types (Req 18.2) */
export const EXCEPTION_TYPES = [
  'rfq_fewer_vendors',
  'rfq_single_bid',
  'direct_no_justification',
  'po_after_work_start',
  'pr_after_invoice',
  'price_above_benchmark',
  'vendor_expired_documents',
  'invoice_without_grn',
] as const;
export type ExceptionType = (typeof EXCEPTION_TYPES)[number];

/** Human-readable labels for exception types */
export const EXCEPTION_TYPE_LABELS: Record<ExceptionType, string> = {
  rfq_fewer_vendors: 'RFQ Below Minimum Vendors',
  rfq_single_bid: 'Single Bid Received',
  direct_no_justification: 'Direct Appointment Without Justification',
  po_after_work_start: 'PO Created After Work Start',
  pr_after_invoice: 'PR Created After Invoice',
  price_above_benchmark: 'Price Above Benchmark (>15%)',
  vendor_expired_documents: 'Vendor Expired Documents',
  invoice_without_grn: 'Invoice Without GRN',
};

/** Exception report item (Req 18.6) */
export interface ExceptionReport {
  id: string;
  exception_type: ExceptionType;
  entity_type: string;
  entity_id: string;
  entity_reference: string;
  severity: FraudSeverity;
  description: string;
  evidence: ExceptionEvidence;
  detected_at: string;
  status: string;
}

/** Exception evidence data (Req 18.6) */
export interface ExceptionEvidence {
  details: Record<string, unknown>;
  threshold?: unknown;
  actual_value?: unknown;
}

/** Filter parameters for fraud flags list */
export interface FraudFlagsFilter {
  severity?: FraudSeverity | undefined;
  flagType?: FraudFlagType | undefined;
  limit?: number | undefined;
  offset?: number | undefined;
}

/** Filter parameters for exception reports list */
export interface ExceptionsFilter {
  type?: ExceptionType | undefined;
  severity?: FraudSeverity | undefined;
  entityType?: string | undefined;
  status?: string | undefined;
  page?: number | undefined;
  perPage?: number | undefined;
}


// --- Dashboard Types (Req 17.1–17.10) ---

/** Operational dashboard data (Req 17.1) */
export interface OperationalDashboard {
  pr_pending_count: number;
  rfq_active_count: number;
  rfq_overdue_count: number;
  vendor_response_rate: number;
  po_pending_issuance_count: number;
  invoice_pending_verification_count: number;
  vendor_document_expiry_count: number;
  vendor_document_expiry: VendorDocumentExpiry[];
  last_updated: string;
}

/** Vendor document expiry item */
export interface VendorDocumentExpiry {
  vendor_id: string;
  vendor_name: string;
  document_type: string;
  expiry_date: string;
  days_until_expiry: number;
}

/** Project control dashboard data (Req 17.2) */
export interface ProjectControlDashboard {
  project_id: string;
  project_name: string;
  approved_budget: number;
  committed_cost: number;
  actual_cost: number;
  forecast_final_cost: number;
  budget_variance: number;
  cost_overrun_risk: number;
  procurement_schedule_variance_days: number;
  contract_balance: number;
  vo_value: number;
  retention_balance: number;
  invoice_aging: InvoiceAging;
  last_updated: string;
}

/** Invoice aging brackets (Req 17.2) */
export interface InvoiceAging {
  bracket_0_30: number;
  bracket_31_60: number;
  bracket_61_90: number;
  bracket_over_90: number;
}

/** Executive dashboard data (Req 17.3) */
export interface ExecutiveDashboard {
  total_procurement_by_project: ProcurementByProject[];
  total_procurement_by_category: ProcurementByCategory[];
  cost_savings: number;
  direct_appointment_ratio: number;
  single_bidder_ratio: number;
  vendor_concentration_risks: VendorConcentrationRisk[];
  top_vendors: TopVendor[];
  procurement_cycle_time_days: number;
  fraud_red_flags: FraudRedFlagSummary;
  last_updated: string;
}

/** Procurement value by project */
export interface ProcurementByProject {
  project_id: string;
  project_name: string;
  total_value: number;
}

/** Procurement value by category */
export interface ProcurementByCategory {
  category: string;
  total_value: number;
}

/** Vendor concentration risk item (Req 17.3) */
export interface VendorConcentrationRisk {
  vendor_id: string;
  vendor_name: string;
  project_id: string;
  project_name: string;
  percentage: number;
}

/** Top vendor by awarded value (Req 17.3) */
export interface TopVendor {
  vendor_id: string;
  vendor_name: string;
  awarded_value: number;
}

/** Fraud red flag summary for executive dashboard (Req 17.3) */
export interface FraudRedFlagSummary {
  total_active: number;
}

/** Dashboard filter parameters (Req 17.6) */
export interface DashboardFilter {
  projectId?: string | undefined;
  category?: string | undefined;
  vendorId?: string | undefined;
  dateFrom?: string | undefined;
  dateTo?: string | undefined;
  status?: string | undefined;
}

/** Export format options (Req 17.7) */
export type ExportFormat = 'excel' | 'pdf';

/** Export request payload */
export interface ExportRequest {
  report_type: 'operational' | 'project_control' | 'executive';
  format: ExportFormat;
  filters: DashboardFilter;
  project_id?: string | undefined;
}

/** Data unavailable indicator (Req 17.10) */
export interface MetricValue<T> {
  value: T;
  available: boolean;
}
