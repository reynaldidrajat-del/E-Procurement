export type ProjectBudgetStatus = 'draft' | 'active' | 'revised';

export interface ProjectBudget {
  id: string;
  projectId: string;
  totalAmount: number;
  currency: string;
  version: number;
  status: ProjectBudgetStatus;
  remainingBudget: number;
  totalWbsAllocated: number;
  committedAmount: number;
  spentAmount: number;
  pendingPrAmount: number;
  isOverbudget: boolean;
  overbudgetAmount: number;
  createdBy: string;
  createdAt: string;
  updatedAt: string;
}

export interface WBSAllocation {
  id: string;
  projectId: string;
  wbsId: string;
  wbsCode: string;
  wbsName: string;
  allocatedBudget: number;
  committedAmount: number;
  spentAmount: number;
  remainingBudget: number;
  boqTotal?: number | undefined;
  createdAt?: string | undefined;
  updatedAt?: string | undefined;
}
