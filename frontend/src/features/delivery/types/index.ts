import type { BaseEntity } from '@/types';

export type QualityStatus =
  | 'accepted'
  | 'accepted_with_deviation'
  | 'rejected'
  | 'pending_inspection';

export type GRNStatus = 'draft' | 'submitted' | 'approved';

export type ProgressClaimStatus =
  | 'draft'
  | 'submitted'
  | 'qs_verified'
  | 'approved'
  | 'rejected';

export interface GRN extends BaseEntity {
  grnNumber: string;
  poId: string;
  poNumber: string | undefined;
  vendorId: string;
  vendorName: string | undefined;
  projectId: string;
  projectCode: string | undefined;
  receivedDate: string;
  receiver: string;
  receiverName: string | undefined;
  status: GRNStatus;
  lineItems: GRNLineItem[];
  rejectionNotes: RejectionNote[];
}

export interface GRNLineItem {
  id: string;
  grnId: string;
  poLineItemId: string;
  itemCode: string | undefined;
  description: string;
  unit: string;
  orderedQuantity: number;
  previousReceivedQuantity: number;
  receivedQuantity: number;
  acceptedQuantity: number;
  rejectedQuantity: number;
  qualityStatus: QualityStatus;
  sortOrder: number;
}

export interface RejectionNote {
  id: string;
  grnId: string;
  grnLineItemId: string;
  itemReference: string;
  rejectedQuantity: number;
  reason: string;
}

export interface ProgressClaim extends BaseEntity {
  claimNumber: string;
  contractId: string;
  contractNumber: string | undefined;
  vendorId: string;
  vendorName: string | undefined;
  projectId: string;
  projectCode: string | undefined;
  periodStart: string;
  periodEnd: string;
  claimedProgressPercentage: number;
  previousCumulativeProgress: number;
  currentProgress: number;
  cumulativeProgress: number;
  retentionPercentage: number;
  claimedValue: number;
  retentionAmount: number;
  netClaimValue: number;
  status: ProgressClaimStatus;
  deductions: ProgressClaimDeduction[];
  qsVerifiedAt: string | undefined;
  qsVerifiedBy: string | undefined;
  qsNotes: string | undefined;
  pmApprovedAt: string | undefined;
  pmApprovedBy: string | undefined;
  pmNotes: string | undefined;
}

export interface ProgressClaimDeduction {
  id: string;
  claimId: string;
  description: string;
  amount: number;
}

export interface CreateGRNRequest {
  poId: string;
  receivedDate: string;
  lineItems: CreateGRNLineItemInput[];
  rejectionNotes?: RejectionNoteInput[] | undefined;
}

export interface CreateGRNLineItemInput {
  poLineItemId: string;
  receivedQuantity: number;
  acceptedQuantity: number;
  rejectedQuantity: number;
  qualityStatus: QualityStatus;
}

export interface RejectionNoteInput {
  grnLineItemId?: string | undefined;
  itemReference: string;
  rejectedQuantity: number;
  reason: string;
}

export interface CreateProgressClaimRequest {
  contractId: string;
  periodStart: string;
  periodEnd: string;
  claimedProgressPercentage: number;
  previousCumulativeProgress: number;
  currentProgress: number;
  retentionPercentage?: number | undefined;
  deductions?: ProgressClaimDeductionInput[] | undefined;
}

export interface ProgressClaimDeductionInput {
  description: string;
  amount: number;
}

export interface QSVerifyRequest {
  measuredVolume: number;
  calculatedValue: number;
  notes?: string | undefined;
}

export interface PMApproveRequest {
  notes?: string | undefined;
}

export interface GRNListFilters {
  poId?: string | undefined;
  projectId?: string | undefined;
  vendorId?: string | undefined;
  status?: GRNStatus | undefined;
}

export interface ProgressClaimListFilters {
  contractId?: string | undefined;
  projectId?: string | undefined;
  vendorId?: string | undefined;
  status?: ProgressClaimStatus | undefined;
}

export const QUALITY_STATUS_LABELS: Record<QualityStatus, string> = {
  accepted: 'Accepted',
  accepted_with_deviation: 'Accepted with Deviation',
  rejected: 'Rejected',
  pending_inspection: 'Pending Inspection',
};

export const QUALITY_STATUS_VARIANTS: Record<QualityStatus, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
  accepted: 'success',
  accepted_with_deviation: 'warning',
  rejected: 'danger',
  pending_inspection: 'info',
};

export const GRN_STATUS_LABELS: Record<GRNStatus, string> = {
  draft: 'Draft',
  submitted: 'Submitted',
  approved: 'Approved',
};

export const PROGRESS_CLAIM_STATUS_LABELS: Record<ProgressClaimStatus, string> = {
  draft: 'Draft',
  submitted: 'Submitted',
  qs_verified: 'QS Verified',
  approved: 'Approved',
  rejected: 'Rejected',
};

export const PROGRESS_CLAIM_STATUS_VARIANTS: Record<ProgressClaimStatus, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
  draft: 'default',
  submitted: 'info',
  qs_verified: 'warning',
  approved: 'success',
  rejected: 'danger',
};

export const QUALITY_STATUS_OPTIONS: QualityStatus[] = [
  'accepted',
  'accepted_with_deviation',
  'rejected',
  'pending_inspection',
];
