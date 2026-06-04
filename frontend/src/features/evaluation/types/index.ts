// --- Evaluation Types ---

export type EvalType = 'technical' | 'commercial';

export type EvaluationStatus = 'in_progress' | 'submitted';

/** Technical evaluation parameters (12 total) */
export const TECHNICAL_PARAMETERS = [
  'compliance_to_specification',
  'experience',
  'method_statement',
  'manpower',
  'equipment',
  'delivery_capability',
  'hse_compliance',
  'warranty',
  'quality_assurance',
  'after_sales_service',
  'document_completeness',
  'deviation',
] as const;

export type TechnicalParameter = (typeof TECHNICAL_PARAMETERS)[number];

export const TECHNICAL_PARAMETER_LABELS: Record<TechnicalParameter, string> = {
  compliance_to_specification: 'Compliance to Specification',
  experience: 'Experience',
  method_statement: 'Method Statement',
  manpower: 'Manpower',
  equipment: 'Equipment',
  delivery_capability: 'Delivery Capability',
  hse_compliance: 'HSE Compliance',
  warranty: 'Warranty',
  quality_assurance: 'Quality Assurance',
  after_sales_service: 'After-Sales Service',
  document_completeness: 'Document Completeness',
  deviation: 'Deviation',
};

/** Commercial evaluation parameters (12 total) */
export const COMMERCIAL_PARAMETERS = [
  'total_price',
  'unit_price',
  'discount',
  'tax',
  'payment_terms',
  'delivery_cost',
  'lead_time',
  'retention',
  'warranty_value',
  'commercial_deviation',
  'risk_allowance',
  'price_validity',
] as const;

export type CommercialParameter = (typeof COMMERCIAL_PARAMETERS)[number];

export const COMMERCIAL_PARAMETER_LABELS: Record<CommercialParameter, string> = {
  total_price: 'Total Price',
  unit_price: 'Unit Price',
  discount: 'Discount',
  tax: 'Tax',
  payment_terms: 'Payment Terms',
  delivery_cost: 'Delivery Cost',
  lead_time: 'Lead Time',
  retention: 'Retention',
  warranty_value: 'Warranty Value',
  commercial_deviation: 'Commercial Deviation',
  risk_allowance: 'Risk Allowance',
  price_validity: 'Price Validity',
};

/** Score entry for a single parameter */
export interface EvalScore {
  parameter: string;
  score: number;
  remarks: string | undefined;
}

/** Evaluation record */
export interface Evaluation {
  id: string;
  rfqId: string;
  bidId: string;
  evaluatorId: string;
  evalType: EvalType;
  status: EvaluationStatus;
  scores: EvalScore[];
  submittedAt: string | undefined;
  createdAt: string;
}

/** Vendor ranking entry */
export interface VendorRankEntry {
  vendorId: string;
  vendorName: string;
  bidId: string;
  technicalScore: number;
  commercialScore: number;
  technicalWeighted: number;
  commercialWeighted: number;
  totalWeightedScore: number;
  rank: number;
}

/** Comparative statement vendor data */
export interface ComparativeVendorData {
  vendorId: string;
  vendorName: string;
  bidId: string;
  technicalScores: Record<string, number>;
  commercialScores: Record<string, number>;
  technicalSubtotal: number;
  commercialSubtotal: number;
  technicalWeighted: number;
  commercialWeighted: number;
  totalWeightedScore: number;
  rank: number;
  originalPrice: number;
  normalizedPrice: number;
  adjustmentCount: number;
}

/** Full comparative statement */
export interface ComparativeStatement {
  rfqId: string;
  technicalWeight: number;
  commercialWeight: number;
  vendors: ComparativeVendorData[];
}

// --- Normalization Types ---

export type NormalizationCategory =
  | 'missing_delivery_costs'
  | 'installation'
  | 'payment_term_differences'
  | 'lead_time_variations'
  | 'alternative_specifications'
  | 'missing_warranty';

export const NORMALIZATION_CATEGORIES: Array<{ value: NormalizationCategory; label: string }> = [
  { value: 'missing_delivery_costs', label: 'Missing Delivery Costs' },
  { value: 'installation', label: 'Installation' },
  { value: 'payment_term_differences', label: 'Payment Term Differences' },
  { value: 'lead_time_variations', label: 'Lead Time Variations' },
  { value: 'alternative_specifications', label: 'Alternative Specifications' },
  { value: 'missing_warranty', label: 'Missing Warranty' },
];

export const NORMALIZATION_CATEGORY_LABELS: Record<NormalizationCategory, string> = {
  missing_delivery_costs: 'Missing Delivery Costs',
  installation: 'Installation',
  payment_term_differences: 'Payment Term Differences',
  lead_time_variations: 'Lead Time Variations',
  alternative_specifications: 'Alternative Specifications',
  missing_warranty: 'Missing Warranty',
};

/** Scope checklist item per vendor */
export interface ScopeChecklistItem {
  vendorId: string;
  vendorName: string;
  bidId: string;
  categories: Record<NormalizationCategory, boolean>;
}

/** Normalization adjustment line item */
export interface NormalizationAdjustment {
  id: string;
  rfqId: string;
  bidId: string;
  category: NormalizationCategory;
  description: string;
  amount: number;
  justification: string;
  createdBy: string;
  createdAt: string;
}

/** Normalization summary per vendor */
export interface NormalizationVendorSummary {
  vendorId: string;
  vendorName: string;
  bidId: string;
  originalPrice: number;
  adjustments: NormalizationAdjustment[];
  totalAdjustment: number;
  normalizedPrice: number;
}

/** Full normalization summary */
export interface NormalizationSummary {
  rfqId: string;
  vendors: NormalizationVendorSummary[];
}

// --- Request Types ---

export interface SubmitTechnicalEvaluationRequest {
  bidId: string;
  scores: Array<{
    parameter: TechnicalParameter;
    score: number;
    remarks?: string | undefined;
  }>;
}

export interface SubmitCommercialEvaluationRequest {
  bidId: string;
  scores: Array<{
    parameter: CommercialParameter;
    score: number;
    remarks?: string | undefined;
  }>;
}

export interface AddNormalizationAdjustmentRequest {
  bidId: string;
  category: NormalizationCategory;
  description: string;
  amount: number;
  justification: string;
}

// --- Two-Envelope Workflow ---

export type TwoEnvelopePhase = 'technical' | 'commercial_reveal' | 'completed';

export interface TwoEnvelopeStatus {
  rfqId: string;
  phase: TwoEnvelopePhase;
  technicalComplete: boolean;
  commercialRevealed: boolean;
  totalBids: number;
  evaluatedBids: number;
}
