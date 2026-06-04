export interface AnalyticsDashboard {
  classifiedSpendPercent: number;
  spendUnderContract: number;
  savingsRealized: number;
  dataCompletenessScore: number;
  openRedFlags: number;
  topSupplierShare: number;
}

export interface SpendCubeRow {
  sourceId: string;
  sourceType: string;
  projectId: string;
  category: string;
  vendorId: string;
  procurementRoute: string;
  spendMonth: string;
  status: string;
  amount: number;
}

export interface Classification {
  id: string;
  sourceCategory: string;
  internalCategory: string;
  unspscCode?: string;
  confidenceScore: number;
  status: string;
}

export interface SavingsPipelineItem {
  id: string;
  category: string;
  stage: string;
  baselineAmount: number;
  currentAmount: number;
  savingsAmount: number;
}

export interface FraudBoardItem {
  id: string;
  flagType: string;
  severity: string;
  objectType: string;
  objectId: string;
  vendorId?: string;
  description: string;
  status: string;
  detectedAt: string;
}

export interface ExportJob {
  id: string;
  exportType: string;
  status: string;
  rowCount: number;
  createdAt: string;
}
