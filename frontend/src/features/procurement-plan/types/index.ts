import type { BaseEntity } from '@/types';

export type ProcurementRoute =
  | 'simple_rfq'
  | 'competitive_rfq'
  | 'technical_commercial_rfq'
  | 'formal_tender'
  | 'two_envelope_tender'
  | 'direct_appointment'
  | 'emergency_purchase';

export type RiskLevel = 'low' | 'medium' | 'high' | 'restricted';

export type PlanStatus = 'draft' | 'submitted' | 'approved' | 'locked' | 'revised' | 'rejected';

export interface ProcurementPlan extends BaseEntity {
  projectId: string;
  projectCode: string | undefined;
  projectName: string | undefined;
  planName: string;
  fiscalYear: number;
  wbsId: string | undefined;
  wbsCode: string | undefined;
  costCodeId: string | undefined;
  costCodeCode: string | undefined;
  status: PlanStatus;
  totalEstimatedBudget: number;
  availableBudget: number | undefined;
  packageCount: number;
  createdBy: string;
}

export interface ProcurementPackage {
  id: string;
  planId: string;
  packageCode: string;
  packageName: string;
  description: string;
  wbsId: string | undefined;
  costCodeId: string | undefined;
  estimatedBudget: number;
  estimatedValue: number;
  procurementRoute: ProcurementRoute;
  rfqLevel: number | undefined;
  riskLevel: RiskLevel;
  plannedRfqDate: string;
  plannedPoDate: string;
  plannedDeliveryDate: string;
  isBaseLocked: boolean;
  isLongLead: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface RoadmapItem {
  packageId: string;
  packageCode: string;
  packageName: string;
  procurementRoute: ProcurementRoute;
  riskLevel: RiskLevel;
  estimatedBudget: number;
  plannedRfqDate: string;
  plannedPoDate: string;
  plannedDeliveryDate: string;
  isLongLead: boolean;
  deliveryLeadDays: number;
}

export interface BudgetCheckResult {
  totalEstimatedBudget: number;
  availableBudget: number;
  overrunAmount: number;
  isOverrun: boolean;
}

export interface CreatePlanRequest {
  projectId: string;
  planName: string;
  fiscalYear: number;
}

export interface CreatePackageRequest {
  packageCode: string;
  packageName: string;
  wbsId: string;
  costCodeId: string;
  estimatedBudget: number;
  procurementRoute: ProcurementRoute;
  rfqLevel: number;
  riskLevel: RiskLevel;
  plannedRfqDate: string;
  plannedPoDate: string;
  plannedDeliveryDate: string;
}

export interface UpdatePackageRequest {
  packageCode: string;
  packageName: string;
  wbsId?: string | undefined;
  costCodeId?: string | undefined;
  estimatedBudget: number;
  procurementRoute: ProcurementRoute;
  rfqLevel: number;
  riskLevel: RiskLevel;
  plannedRfqDate: string;
  plannedPoDate: string;
  plannedDeliveryDate: string;
}
