export interface BudgetVersion {
  id: string;
  projectId: string;
  versionNumber: number;
  previousTotal: number;
  newTotal: number;
  increaseAmount: number;
  committedAtChange: number;
  spentAtChange: number;
  remainingAtChange: number;
  changeReason: string;
  approvedBy: string | null;
  effectiveDate: string;
}

export type BudgetIncreaseRequestStatus = 'pending' | 'approved' | 'rejected';

export interface BudgetIncreaseRequest {
  id: string;
  projectId: string;
  requestedAmount: number;
  justification: string;
  supportingDocuments: string[];
  status: BudgetIncreaseRequestStatus;
  requestedBy: string;
  approvedBy: string | null;
  createdAt: string;
}
