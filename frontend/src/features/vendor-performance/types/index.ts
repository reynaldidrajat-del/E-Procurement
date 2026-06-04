// --- Vendor Performance Types ---

/** Performance dimension keys */
export const PERFORMANCE_DIMENSIONS = [
  'delivery_timeliness',
  'quality_compliance',
  'document_completeness',
  'communication',
  'hse_compliance',
  'claim_dispute_history',
] as const;

export type PerformanceDimension = (typeof PERFORMANCE_DIMENSIONS)[number];

export const PERFORMANCE_DIMENSION_LABELS: Record<PerformanceDimension, string> = {
  delivery_timeliness: 'Delivery Timeliness',
  quality_compliance: 'Quality Compliance',
  document_completeness: 'Document Completeness',
  communication: 'Communication Responsiveness',
  hse_compliance: 'HSE Compliance',
  claim_dispute_history: 'Claim/Dispute History',
};

export const PERFORMANCE_DIMENSION_DESCRIPTIONS: Record<PerformanceDimension, string> = {
  delivery_timeliness: 'On-time delivery of goods or completion of work milestones',
  quality_compliance: 'Adherence to specifications, standards, and quality requirements',
  document_completeness: 'Timely and complete submission of required documentation',
  communication: 'Responsiveness to queries, proactive updates, and issue resolution',
  hse_compliance: 'Compliance with health, safety, and environmental requirements',
  claim_dispute_history: 'Frequency and severity of claims, disputes, or non-conformances',
};

/** Score labels for 1-5 rating */
export const SCORE_LABELS: Record<number, string> = {
  1: 'Unacceptable',
  2: 'Below Average',
  3: 'Average',
  4: 'Good',
  5: 'Excellent',
};

/** Review status */
export type ReviewStatus = 'pending' | 'submitted' | 'overdue';

/** Performance review response from API */
export interface PerformanceReview {
  id: string;
  vendorId: string;
  poId: string | undefined;
  contractId: string | undefined;
  reviewerId: string;
  deliveryTimeliness: number;
  qualityCompliance: number;
  documentCompleteness: number;
  communication: number;
  hseCompliance: number;
  claimDisputeHistory: number;
  overallScore: number;
  remarks: string | undefined;
  status: ReviewStatus;
  triggeredAt: string;
  submittedAt: string | undefined;
  createdAt: string;
}

/** Vendor performance summary */
export interface VendorPerformanceSummary {
  vendorId: string;
  vendorName: string;
  cumulativeScore: number | null;
  totalEngagements: number;
  mostRecentScore: number | undefined;
  mostRecentDate: string | undefined;
  isRestricted: boolean;
  restrictionThreshold: number;
  pendingReviews: number;
}

/** Engagement history item */
export interface EngagementHistoryItem {
  id: string;
  poId: string | undefined;
  contractId: string | undefined;
  reviewerId: string;
  deliveryTimeliness: number;
  qualityCompliance: number;
  documentCompleteness: number;
  communication: number;
  hseCompliance: number;
  claimDisputeHistory: number;
  overallScore: number;
  remarks: string | undefined;
  status: ReviewStatus;
  submittedAt: string | undefined;
  triggeredAt: string;
}

// --- Request Types ---

export interface SubmitPerformanceReviewRequest {
  vendorId: string;
  poId?: string | undefined;
  contractId?: string | undefined;
  deliveryTimeliness: number;
  qualityCompliance: number;
  documentCompleteness: number;
  communication: number;
  hseCompliance: number;
  claimDisputeHistory: number;
  remarks?: string | undefined;
}

// --- RFQ Vendor Selection Types ---

/** Vendor performance info displayed during RFQ vendor selection (Req 16.7) */
export interface VendorPerformanceForSelection {
  vendorId: string;
  vendorName: string;
  cumulativeScore: number | null;
  totalEngagements: number;
  mostRecentScore: number | undefined;
  isRestricted: boolean;
}
