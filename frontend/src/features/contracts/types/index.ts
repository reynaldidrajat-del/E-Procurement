import type { BaseEntity } from '@/types';

export type ContractStatus =
  | 'draft'
  | 'pending_legal'
  | 'issued'
  | 'active'
  | 'completed'
  | 'terminated'
  | 'suspended';

export type VOStatus = 'draft' | 'submitted' | 'approved' | 'rejected';

export type MilestoneStatus = 'pending' | 'in_progress' | 'completed' | 'overdue';

export const CONTRACT_STATUS_SEQUENCE: ContractStatus[] = [
  'draft',
  'pending_legal',
  'issued',
  'active',
  'completed',
];

export interface Contract extends BaseEntity {
  contractNumber: string;
  title: string;
  vendorId: string;
  vendorName: string | undefined;
  projectId: string;
  projectCode: string | undefined;
  scope: string;
  originalValue: number;
  currentValue: number;
  contractType: string;
  startDate: string;
  endDate: string;
  revisedEndDate: string | undefined;
  paymentTerms: string | undefined;
  retentionPercentage: number | undefined;
  liquidatedDamagesRate: number | undefined;
  defectLiabilityDays: number | undefined;
  insuranceRequirements: string | undefined;
  performanceBondPercentage: number | undefined;
  advancePaymentBondPercentage: number | undefined;
  changeOrderRules: string | undefined;
  terminationClause: string | undefined;
  status: ContractStatus;
  legalReviewerId: string | undefined;
  createdBy: string;
  milestones: ContractMilestone[] | undefined;
}

export interface ContractMilestone {
  id: string;
  contractId: string;
  description: string;
  dueDate: string;
  deliverable: string | undefined;
  status: MilestoneStatus;
  completionPercentage: number | undefined;
  completedAt: string | undefined;
  createdAt: string;
}

export interface VariationOrder {
  id: string;
  voNumber: string;
  contractId: string;
  reason: string;
  scopeChange: string;
  quantityChange: number;
  priceChange: number;
  scheduleImpactDays: number;
  status: VOStatus;
  rejectionReason: string | undefined;
  fraudFlag: boolean;
  createdBy: string;
  createdAt: string;
  updatedAt: string;
}

export interface ContractAuditEntry {
  id: string;
  contractId: string;
  action: string;
  actor: string;
  previousValue: string | undefined;
  newValue: string | undefined;
  details: string | undefined;
  createdAt: string;
}

export interface CreateContractRequest {
  title: string;
  vendorId: string;
  projectId: string;
  scope: string;
  originalValue: number;
  contractType: string;
  startDate: string;
  endDate: string;
  paymentTerms?: string | undefined;
  retentionPercentage?: number | undefined;
  liquidatedDamagesRate?: number | undefined;
  defectLiabilityDays?: number | undefined;
  insuranceRequirements?: string | undefined;
  performanceBondPercentage?: number | undefined;
  advancePaymentBondPercentage?: number | undefined;
  changeOrderRules?: string | undefined;
  terminationClause?: string | undefined;
  milestones?: MilestoneInput[] | undefined;
}

export interface MilestoneInput {
  description: string;
  dueDate: string;
  deliverable?: string | undefined;
}

export interface CreateVORequest {
  reason: string;
  scopeChange: string;
  quantityChange?: number | undefined;
  priceChange: number;
  scheduleImpactDays?: number | undefined;
}

export interface RejectVORequest {
  reason: string;
}

export interface ContractListFilters {
  status?: ContractStatus | undefined;
  projectId?: string | undefined;
  vendorId?: string | undefined;
}

export interface ContractAuditTrailResponse {
  entries: ContractAuditEntry[];
  total: number;
}

export const CONTRACT_STATUS_LABELS: Record<ContractStatus, string> = {
  draft: 'Draft',
  pending_legal: 'Pending Legal',
  issued: 'Issued',
  active: 'Active',
  completed: 'Completed',
  terminated: 'Terminated',
  suspended: 'Suspended',
};

export const CONTRACT_STATUS_VARIANTS: Record<ContractStatus, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
  draft: 'default',
  pending_legal: 'warning',
  issued: 'info',
  active: 'success',
  completed: 'success',
  terminated: 'danger',
  suspended: 'danger',
};

export const VO_STATUS_LABELS: Record<VOStatus, string> = {
  draft: 'Draft',
  submitted: 'Submitted',
  approved: 'Approved',
  rejected: 'Rejected',
};

export const VO_STATUS_VARIANTS: Record<VOStatus, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
  draft: 'default',
  submitted: 'warning',
  approved: 'success',
  rejected: 'danger',
};

export const MILESTONE_STATUS_LABELS: Record<MilestoneStatus, string> = {
  pending: 'Pending',
  in_progress: 'In Progress',
  completed: 'Completed',
  overdue: 'Overdue',
};

export const MILESTONE_STATUS_VARIANTS: Record<MilestoneStatus, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
  pending: 'default',
  in_progress: 'info',
  completed: 'success',
  overdue: 'danger',
};
