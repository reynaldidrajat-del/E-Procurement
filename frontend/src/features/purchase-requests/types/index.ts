import type { BaseEntity } from '@/types';

export type PRStatus =
  | 'draft'
  | 'submitted'
  | 'partially_approved'
  | 'budget_checked'
  | 'approved'
  | 'rejected';

export type PRPriority = 'low' | 'normal' | 'high' | 'urgent';

export interface PurchaseRequest extends BaseEntity {
  prNumber: string;
  projectId: string;
  wbsId: string;
  costCodeId: string;
  budgetLineId: string;
  title: string;
  description: string | undefined;
  priority: PRPriority;
  requiredDate: string | undefined;
  estimatedValue: number;
  status: PRStatus;
  budgetCheckPassed: boolean | undefined;
  budgetCheckAt: string | undefined;
  submittedBy: string | undefined;
  submittedAt: string | undefined;
  createdBy: string;
  boqLines?: PRBOQLine[] | undefined;
  addendumLines?: PRAddendumLine[] | undefined;
}

export interface PRLineItem {
  id: string;
  prId: string;
  itemCode: string | undefined;
  description: string;
  specification: string | undefined;
  quantity: number;
  unit: string;
  estimatedUnitPrice: number;
  estimatedTotal: number;
  sortOrder: number;
  createdAt: string;
}

export interface PRBOQLine {
  id: string;
  prId: string;
  wbsId: string;
  boqLineId: string;
  quantity: number;
  unitPrice: number;
  total: number;
  createdAt: string;
}

export type PRAddendumType = 'addition' | 'reduction';

export interface PRAddendumLine {
  id: string;
  prId: string;
  boqLineId?: string | undefined;
  type: PRAddendumType;
  itemDescription: string;
  originalQuantity?: number | undefined;
  adjustedQuantity: number;
  originalUnitPrice?: number | undefined;
  adjustedUnitPrice: number;
  originalValue?: number | undefined;
  adjustedValue: number;
  reason: string;
  createdBy: string;
  createdAt: string;
}

export interface SubmitResult {
  purchase_request: PurchaseRequest;
  budget_check_passed: boolean;
  budget_shortfall: number | undefined;
  procurement_plan_linked: boolean;
  plan_linkage_warning: string | undefined;
  approval_routed: boolean;
}

export interface QueueResponse {
  purchase_requests: PurchaseRequest[];
  total: number;
}

export interface CreatePRRequest {
  projectId: string;
  wbsId: string;
  costCodeId: string;
  title: string;
  description?: string | undefined;
  priority?: PRPriority | undefined;
  requiredDate?: string | undefined;
  wbsItems?: PRBOQSelectionRequest[] | undefined;
  addendumItems?: PRAddendumRequest[] | undefined;
}

export interface PRBOQSelectionRequest {
  wbsId: string;
  boqLineId: string;
  quantity: number;
}

export interface PRAddendumRequest {
  type: PRAddendumType;
  boqLineId?: string | undefined;
  itemDescription: string;
  originalQuantity?: number | undefined;
  adjustedQuantity: number;
  originalUnitPrice?: number | undefined;
  adjustedUnitPrice: number;
  reason: string;
}

export interface AddLineItemsRequest {
  items: LineItemInput[];
}

export interface LineItemInput {
  itemCode?: string | undefined;
  description: string;
  specification?: string | undefined;
  quantity: number;
  unit: string;
  estimatedUnitPrice: number;
}

export interface RejectPRRequest {
  remarks: string;
}

export interface BudgetAvailability {
  availableBudget: number;
  committedCost: number;
  approvedBudget: number;
  estimatedValue: number;
  shortfall: number;
  isSufficient: boolean;
}

export interface PRAttachment {
  id: string;
  prId: string;
  fileId: string;
  fileName: string;
  fileSize: number;
  mimeType: string;
  uploadedAt: string;
}

export const ALLOWED_FILE_TYPES = [
  'application/pdf',
  'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
  'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
  'image/jpeg',
  'image/png',
] as const;

export const ALLOWED_EXTENSIONS = ['.pdf', '.docx', '.xlsx', '.jpg', '.jpeg', '.png'] as const;

export const MAX_FILE_SIZE = 25 * 1024 * 1024; // 25MB
export const MAX_ATTACHMENTS = 20;
