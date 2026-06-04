export type SourcingStage =
  | 'opportunity'
  | 'planning'
  | 'published'
  | 'bidding'
  | 'opening'
  | 'evaluation'
  | 'negotiation'
  | 'award'
  | 'approval'
  | 'completed'
  | 'cancelled';

export type AwardScenario =
  | 'lowest_evaluated_price'
  | 'split_award'
  | 'technical_pass_fail'
  | 'weighted_score'
  | 'preferred_vendor'
  | 'budget_constrained';

export interface SourcingTemplate {
  id: string;
  code: string;
  name: string;
  procurementRoute: string;
  description?: string | undefined;
  defaultTechnicalWeight: number;
  defaultCommercialWeight: number;
  sealedBiddingDefault: boolean;
  createdAt: string;
}

export interface SourcingEvent {
  id: string;
  rfqId: string;
  templateId?: string | undefined;
  title: string;
  stage: SourcingStage;
  opportunitySummary?: string | undefined;
  eventType: 'rfq' | 'tender' | 'auction';
  sealedBidding: boolean;
  lateBidPolicy: 'reject' | 'allow_with_approval';
  status: string;
  createdBy?: string | undefined;
  createdAt: string;
  updatedAt: string;
}

export interface CreateSourcingEventRequest {
  rfqId: string;
  templateId?: string | undefined;
  title: string;
  opportunitySummary?: string | undefined;
  eventType: 'rfq' | 'tender' | 'auction';
  sealedBidding: boolean;
  lateBidPolicy: 'reject' | 'allow_with_approval';
}

export interface SourcingDashboard {
  eventsByStage: Record<string, number>;
  openNegotiationRounds: number;
  pendingAwards: number;
}

export interface SourcingCriteria {
  id: string;
  sourcingEventId: string;
  criteriaType: 'technical' | 'commercial';
  name: string;
  weight: number;
  passFail: boolean;
  minimumScore?: number | undefined;
  sortOrder: number;
  createdAt: string;
}

export interface CreateSourcingCriteriaRequest {
  criteriaType: 'technical' | 'commercial';
  name: string;
  weight: number;
  passFail: boolean;
  minimumScore?: number | undefined;
  sortOrder: number;
}

export interface AwardRecommendation {
  id: string;
  sourcingEventId: string;
  scenario: AwardScenario;
  recommendedVendorId?: string | undefined;
  recommendation: Record<string, unknown>;
  status: string;
  createdBy?: string | undefined;
  createdAt: string;
}
