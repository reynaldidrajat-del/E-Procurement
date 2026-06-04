export interface ClmDashboard {
  pendingRequests: number;
  pendingReviews: number;
  overdueObligations: number;
  expiringContracts30: number;
  expiringGuarantees30: number;
  unsignedDocuments: number;
}

export interface ContractTemplate {
  id: string;
  code: string;
  name: string;
  procurementRoute: string;
  category: string;
  contractType: string;
  contentTemplate: string;
  createdAt: string;
}

export interface ContractClause {
  id: string;
  clauseCode: string;
  title: string;
  clauseType: string;
  riskLevel: 'low' | 'medium' | 'high' | 'restricted';
  body: string;
  requiresLegalReview: boolean;
  approvalHistory: Record<string, unknown>[];
  createdAt: string;
}

export interface ContractLifecycleRequest {
  id: string;
  awardReference: string;
  rfqId?: string;
  sourcingEventId?: string;
  vendorId: string;
  projectId: string;
  requestedBy: string;
  status: string;
  scopeSummary: string;
  estimatedValue: number;
  createdAt: string;
  updatedAt: string;
}

export interface ContractDocument {
  id: string;
  contractId?: string;
  contractRequestId?: string;
  title: string;
  documentType: string;
  version: number;
  content: string;
  status: string;
  generatedFromTemplateId: string;
  createdBy: string;
  createdAt: string;
  updatedAt: string;
}

export interface ContractObligation {
  id: string;
  contractId: string;
  obligationType: string;
  title: string;
  ownerUserId?: string;
  dueDate: string;
  status: string;
  createdAt: string;
  updatedAt: string;
}

export interface ContractGuarantee {
  id: string;
  contractId: string;
  guaranteeType: string;
  providerName: string;
  referenceNumber: string;
  amount: number;
  expiryDate: string;
  status: string;
  createdAt: string;
}

export interface CheckResult {
  status: 'passed' | 'warning' | 'failed';
  message: string;
}

export interface ComplianceCheck {
  id: string;
  contractId: string;
  objectType: 'pr' | 'po' | 'invoice';
  objectId: string;
  status: 'passed' | 'warning' | 'failed';
  checks: Record<string, CheckResult>;
  createdAt: string;
}

export interface CreateContractLifecycleRequestInput {
  awardReference: string;
  rfqId?: string;
  sourcingEventId?: string;
  vendorId: string;
  projectId: string;
  scopeSummary: string;
  estimatedValue: number;
}

export interface GenerateContractDocumentInput {
  contractRequestId?: string;
  templateId: string;
  title: string;
  documentType: 'draft_contract' | 'final_contract' | 'amendment' | 'appendix' | 'notice';
}

export interface CreateContractObligationInput {
  obligationType: string;
  title: string;
  ownerUserId?: string;
  dueDate: string;
}

export interface CreateContractGuaranteeInput {
  guaranteeType: 'insurance' | 'performance_bond' | 'advance_payment_bond' | 'retention_bond';
  providerName: string;
  referenceNumber: string;
  amount: number;
  expiryDate: string;
}

export interface ComplianceCheckInput {
  objectType: 'pr' | 'po' | 'invoice';
  objectId: string;
  vendorId?: string;
  amount?: number;
  checkDate?: string;
  milestoneId?: string;
}
