import type { BaseEntity } from '@/types';

export type ProjectStatus =
  | 'draft'
  | 'submitted'
  | 'in_review'
  | 'need_revision'
  | 'rejected'
  | 'active'
  | 'on_hold'
  | 'completed'
  | 'cancelled';

export type ProjectApprovalStatus = 'submitted' | 'in_review' | 'approved' | 'rejected' | 'need_revision';

export interface Project extends BaseEntity {
  projectCode: string;
  name: string;
  location: string | undefined;
  startDate: string | undefined;
  endDate: string | undefined;
  status: ProjectStatus;
  createdBy: string;
  totalBudget: number;
  contingencyPercentage: number;
  currency: string;
}

export type ProjectBudgetAttentionLevel = 'normal' | 'watch' | 'critical';

export interface ProjectBudgetOverview {
  projectId: string;
  projectCode: string;
  name: string;
  location: string | undefined;
  startDate: string | undefined;
  endDate: string | undefined;
  status: ProjectStatus;
  currency: string;
  totalOriginalBudget: number;
  totalApprovedBudget: number;
  totalRevisedBudget: number;
  totalCommittedCost: number;
  totalActualCost: number;
  totalForecastFinalCost: number;
  totalAvailableBudget: number;
  totalForecastVariance: number;
  totalContingencyBudget: number;
  totalUnbudgetedExposure: number;
  budgetUtilization: number;
  contingencyReserveRatio: number;
  budgetLineCount: number;
  unbudgetedLineCount: number;
  isEndingSoon: boolean;
  attentionLevel: ProjectBudgetAttentionLevel;
  attentionReason: string;
}

export interface ProjectBudgetPortfolioOverview {
  totalProjects: number;
  activeProjects: number;
  draftProjects: number;
  onHoldProjects: number;
  completedProjects: number;
  projectsWithoutBudget: number;
  projectsEndingSoon: number;
  criticalProjects: number;
  watchProjects: number;
  totalOriginalBudget: number;
  totalApprovedBudget: number;
  totalRevisedBudget: number;
  totalCommittedCost: number;
  totalActualCost: number;
  totalForecastFinalCost: number;
  totalAvailableBudget: number;
  totalForecastVariance: number;
  totalUnbudgetedExposure: number;
  totalContingencyBudget: number;
  budgetUtilization: number;
  contingencyReserveRatio: number;
  unbudgetedExposureRatio: number;
  projects: ProjectBudgetOverview[];
}

export interface WBSNode {
  id: string;
  projectId: string;
  parentId: string | undefined;
  code: string;
  name: string;
  level: number;
  children: WBSNode[] | undefined;
  createdAt: string;
}

export interface CostCode {
  id: string;
  projectId: string;
  code: string;
  name: string;
  category: string;
  createdAt: string;
}

export interface BudgetLine {
  id: string;
  projectId: string;
  wbsId: string;
  costCodeId: string;
  wbsCode: string | undefined;
  costCodeCode: string | undefined;
  originalBudget: number;
  approvedBudget: number;
  revisedBudget: number;
  committedCost: number;
  actualCost: number;
  forecastFinalCost: number;
  availableBudget: number;
  forecastVariance: number;
  isContingency: boolean;
  isUnbudgeted: boolean;
  notes: string | undefined;
  isLocked: boolean;
  lockedAt: string | undefined;
  createdAt: string;
  updatedAt: string;
}

export interface BudgetSummary {
  projectId: string;
  totalOriginalBudget: number;
  totalApprovedBudget: number;
  totalRevisedBudget: number;
  totalCommittedCost: number;
  totalActualCost: number;
  totalForecastFinalCost: number;
  totalAvailableBudget: number;
  totalForecastVariance: number;
  totalUnbudgetedExposure: number;
  totalContingencyBudget: number;
  budgetUtilization: number;
  lineCount: number;
  lockedCount: number;
  unbudgetedCount: number;
  lines: BudgetLine[];
}

export interface BudgetUploadLine {
  wbsCode: string;
  costCodeCode: string;
  originalBudget: number;
  approvedBudget: number;
  revisedBudget: number;
  forecastFinalCost: number;
}

export interface BudgetUploadError {
  lineNumber: number;
  wbsCode: string;
  costCode: string;
  error: string;
}

export interface BudgetUploadResult {
  totalLines: number;
  successCount: number;
  errorCount: number;
  createdLines: BudgetLine[];
  errors: BudgetUploadError[] | undefined;
}

export interface CreateProjectRequest {
  projectCode: string;
  name: string;
  location?: string | undefined;
  startDate?: string | undefined;
  endDate?: string | undefined;
  status: ProjectStatus;
}

export interface UpdateProjectRequest {
  name: string;
  location?: string | undefined;
  startDate?: string | undefined;
  endDate?: string | undefined;
}

export interface ProjectApprovalSubmission {
  project: Project;
  approvalRequest: {
    id: string;
    objectType: 'project';
    objectId: string;
    status: ProjectApprovalStatus;
  };
}

export interface CreateWBSRequest {
  parentId?: string | undefined;
  code: string;
  name: string;
}

export interface CreateCostCodeRequest {
  code: string;
  name: string;
  category: string;
}

export interface BudgetUploadRequest {
  lines: BudgetUploadLine[];
}

export interface BudgetLockRequest {
  budgetLineIds?: string[] | undefined;
  lockAll: boolean;
}

export interface CreateBudgetLineRequest {
  wbsId: string;
  costCodeId: string;
  originalBudget: number;
  approvedBudget: number;
  revisedBudget: number;
  forecastFinalCost: number;
  isContingency: boolean;
  isUnbudgeted: boolean;
  notes?: string | undefined;
}

export interface BudgetRevisionRequest {
  budgetLineId: string;
  revisedBudget: number;
  forecastFinalCost: number;
  reason: string;
}

export type BudgetTransferStatus = 'draft' | 'submitted' | 'approved' | 'rejected' | 'cancelled';

export interface BudgetTransferItem {
  id: string;
  transferId: string;
  fromBudgetLineId: string;
  toBudgetLineId: string;
  fromBudgetLineLabel: string;
  toBudgetLineLabel: string;
  amount: number;
  notes: string | undefined;
  createdAt: string;
}

export interface BudgetTransfer {
  id: string;
  projectId: string;
  transferNumber: string;
  description: string;
  reason: string;
  status: BudgetTransferStatus;
  totalAmount: number;
  requestedBy: string;
  approvedBy: string | undefined;
  approvedAt: string | undefined;
  rejectedReason: string | undefined;
  items: BudgetTransferItem[];
  createdAt: string;
  updatedAt: string;
}

export interface CreateBudgetTransferItemRequest {
  fromBudgetLineId: string;
  toBudgetLineId: string;
  amount: number;
  notes?: string | undefined;
}

export interface CreateBudgetTransferRequest {
  description: string;
  reason: string;
  items: CreateBudgetTransferItemRequest[];
}
