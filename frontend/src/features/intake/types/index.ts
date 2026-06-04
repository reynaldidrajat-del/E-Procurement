import type { BaseEntity } from '@/types';
import type { LineItemInput, PurchaseRequest } from '@/features/purchase-requests/types';

export type IntakeRequestType =
  | 'material_purchase'
  | 'service_subcontract'
  | 'consultant_professional_service'
  | 'emergency_procurement'
  | 'variation_related_purchase'
  | 'contract_call_off'
  | 'non_catalog_request';

export type IntakeUrgency = 'low' | 'normal' | 'high' | 'urgent';
export type IntakeStatus = 'draft' | 'submitted' | 'needs_revision' | 'converted_to_pr' | 'cancelled';
export type PolicyStatus = 'not_checked' | 'passed' | 'warning' | 'blocked';
export type QuestionType = 'text' | 'textarea' | 'select' | 'number';

export interface QuestionDefinition {
  key: string;
  label: string;
  type: QuestionType;
  required: boolean;
  helpText?: string | undefined;
  options?: string[] | undefined;
  placeholder?: string | undefined;
}

export interface RequestTypeDefinition {
  type: IntakeRequestType;
  label: string;
  description: string;
  routeHint: string;
  questions: QuestionDefinition[];
}

export interface PolicyMessage {
  code: string;
  message: string;
}

export interface BudgetSnapshot {
  budgetLineId?: string | undefined;
  approvedBudget: number;
  committedCost: number;
  actualCost: number;
  availableBudget: number;
  requestedAmount: number;
  shortfall: number;
  isSufficient: boolean;
}

export interface PackageMatch {
  id: string;
  packageCode: string;
  description: string;
  procurementRoute: string;
  estimatedValue: number;
}

export interface DuplicateMatch {
  id: string;
  sourceType: string;
  referenceNumber: string;
  title: string;
  status: string;
  similarityReason: string;
  createdAt: string;
}

export interface PolicyResult {
  status: PolicyStatus;
  warnings: PolicyMessage[];
  blockers: PolicyMessage[];
  budget?: BudgetSnapshot | undefined;
  matchedPackage?: PackageMatch | undefined;
  duplicateMatches: DuplicateMatch[];
  recommendedRoute?: string | undefined;
  requiredApprover?: string | undefined;
  recommendedActions: string[];
}

export interface CatalogRecommendation {
  id: string;
  itemType: string;
  name: string;
  category: string;
  vendorId: string;
  vendorName: string;
  unit?: string | undefined;
  indicativePrice?: number | undefined;
  currency?: string | undefined;
  matchReason: string;
}

export interface SupplierRecommendation {
  id: string;
  vendorName: string;
  status: string;
  riskScore?: number | undefined;
  riskLevel?: string | undefined;
  matchReason: string;
}

export interface RecommendationsResponse {
  catalogItems: CatalogRecommendation[];
  suppliers: SupplierRecommendation[];
}

export interface IntakeRequest extends BaseEntity {
  requestNumber: string;
  requestType: IntakeRequestType;
  projectId?: string | undefined;
  wbsId?: string | undefined;
  costCodeId?: string | undefined;
  budgetLineId?: string | undefined;
  category?: string | undefined;
  title: string;
  description?: string | undefined;
  requiredDate?: string | undefined;
  estimatedAmount: number;
  urgency: IntakeUrgency;
  answers: Record<string, string>;
  status: IntakeStatus;
  policyStatus: PolicyStatus;
  policyResult: PolicyResult;
  matchedPackageId?: string | undefined;
  duplicateOf?: string | undefined;
  createdBy: string;
  submittedAt?: string | undefined;
  convertedPrId?: string | undefined;
}

export interface NextActionItem {
  requestId: string;
  requestNumber: string;
  title: string;
  action: string;
  severity: 'low' | 'medium' | 'high';
}

export interface IntakeDashboard {
  total: number;
  draft: number;
  submitted: number;
  needsRevision: number;
  convertedToPr: number;
  blocked: number;
  warnings: number;
  recentRequests: IntakeRequest[];
  nextActionItems: NextActionItem[];
}

export interface CreateIntakeRequest {
  requestType: IntakeRequestType;
  projectId?: string | undefined;
  wbsId?: string | undefined;
  costCodeId?: string | undefined;
  category?: string | undefined;
  title: string;
  description?: string | undefined;
  requiredDate?: string | undefined;
  estimatedAmount?: number | undefined;
  urgency?: IntakeUrgency | undefined;
  answers?: Record<string, string> | undefined;
}

export type PolicyCheckRequest = CreateIntakeRequest;

export interface ConvertIntakeToPRRequest {
  submit?: boolean | undefined;
  lineItems?: LineItemInput[] | undefined;
}

export interface ConvertIntakeToPRResponse {
  intakeRequest: IntakeRequest;
  purchaseRequest: PurchaseRequest;
  submitted: boolean;
}
