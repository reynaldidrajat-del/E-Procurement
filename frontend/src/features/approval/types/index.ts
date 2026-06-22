import type { BaseEntity } from '@/types';

export type ApprovalStatus =
  | 'submitted'
  | 'in_review'
  | 'approved'
  | 'rejected'
  | 'need_revision'
  | 'escalated';

export type ApprovalObjectType =
  | 'project'
  | 'purchase_request'
  | 'rfq'
  | 'award'
  | 'purchase_order'
  | 'contract'
  | 'variation_order'
  | 'invoice'
  | 'budget_revision';

export type StepDecision = 'approved' | 'rejected' | 'revision_requested';

export interface ApprovalMatrixStep {
  id: string;
  stepOrder: number;
  approverRoleId: string;
  slaHours: number;
}

export interface ApprovalMatrix extends BaseEntity {
  objectType: ApprovalObjectType;
  minValue: number | undefined;
  maxValue: number | undefined;
  riskLevel: string | undefined;
  procurementRoute: string | undefined;
  projectId: string | undefined;
  isActive: boolean;
  steps: ApprovalMatrixStep[];
}

export interface ApprovalStep {
  id: string;
  stepOrder: number;
  approverRoleId: string;
  approverId: string | undefined;
  delegateId: string | undefined;
  decision: StepDecision | undefined;
  remarks: string | undefined;
  slaDeadline: string;
  decidedAt: string | undefined;
  createdAt: string;
}

export interface ApprovalRequest extends BaseEntity {
  objectType: ApprovalObjectType;
  objectId: string;
  matrixId: string;
  status: ApprovalStatus;
  submittedBy: string;
  submittedAt: string;
  completedAt: string | undefined;
  steps: ApprovalStep[];
}

// --- Request Types ---

export interface SubmitApprovalRequest {
  objectType: ApprovalObjectType;
  objectId: string;
  value: number;
  riskLevel?: string | undefined;
  procurementRoute?: string | undefined;
}

export interface ApproveRequest {
  remarks?: string | undefined;
  delegateOf?: string | undefined;
}

export interface RejectRequest {
  reason: string;
}

export interface ReviseRequest {
  comments?: string | undefined;
}

export interface ConfigureMatrixRequest {
  objectType: ApprovalObjectType;
  minValue?: number | undefined;
  maxValue?: number | undefined;
  riskLevel?: string | undefined;
  procurementRoute?: string | undefined;
  projectId?: string | undefined;
  isActive: boolean;
  steps: MatrixStepInput[];
}

export interface MatrixStepInput {
  stepOrder: number;
  approverRoleId: string;
  slaHours: number;
}

export interface Delegate {
  id: string;
  userId: string;
  userName: string;
  delegateUserId: string;
  delegateUserName: string;
  roleId: string;
  roleName: string;
  startDate: string;
  endDate: string | undefined;
  isActive: boolean;
  createdAt: string;
}

export interface CreateDelegateRequest {
  delegateUserId: string;
  roleId: string;
  startDate: string;
  endDate?: string | undefined;
}

// --- Constants ---

export const APPROVAL_OBJECT_TYPE_OPTIONS: Array<{ value: ApprovalObjectType; label: string }> = [
  { value: 'project', label: 'Project' },
  { value: 'purchase_request', label: 'Purchase Request' },
  { value: 'rfq', label: 'RFQ' },
  { value: 'award', label: 'Award' },
  { value: 'purchase_order', label: 'Purchase Order' },
  { value: 'contract', label: 'Contract' },
  { value: 'variation_order', label: 'Variation Order' },
  { value: 'invoice', label: 'Invoice' },
  { value: 'budget_revision', label: 'Budget Revision' },
];

export const APPROVAL_STATUS_OPTIONS: Array<{ value: ApprovalStatus; label: string }> = [
  { value: 'submitted', label: 'Submitted' },
  { value: 'in_review', label: 'Partially Approved' },
  { value: 'approved', label: 'Approved' },
  { value: 'rejected', label: 'Rejected' },
  { value: 'need_revision', label: 'Need Revision' },
  { value: 'escalated', label: 'Escalated' },
];

export const DEFAULT_SLA_HOURS = 48;
export const MIN_SLA_HOURS = 1;
export const MAX_SLA_HOURS = 168;
export const MIN_STEPS = 1;
export const MAX_STEPS = 10;
export const MIN_REJECT_REASON_LENGTH = 10;
