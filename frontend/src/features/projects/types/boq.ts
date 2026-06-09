export type BOQCategory = 'labor' | 'material' | 'equipment' | 'subcontract' | 'other';

export type BOQLineStatus = 'active' | 'consumed' | 'cancelled';

export interface BOQLine {
  id: string;
  projectId: string;
  wbsId: string;
  masterMaterialId?: string | null;
  itemDescription: string;
  category: BOQCategory;
  quantity: number;
  unit: string;
  unitPrice: number;
  totalPrice: number;
  procuredQuantity: number;
  remainingQuantity: number;
  status: BOQLineStatus;
}

export interface BOQSummary {
  wbsId: string;
  totalBOQValue: number;
  allocatedBudget: number;
  budgetUtilizationPercent: number;
  isOverBudget: boolean;
  overBudgetAmount: number;
  lines: BOQLine[];
}
