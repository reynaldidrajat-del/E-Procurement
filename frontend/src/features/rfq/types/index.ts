import type { BaseEntity } from '@/types';

export type ProcurementRoute =
  | 'simple_rfq'
  | 'competitive_rfq'
  | 'technical_commercial_rfq'
  | 'formal_tender'
  | 'two_envelope_tender'
  | 'direct_appointment'
  | 'emergency_purchase';

export type RfqStatus =
  | 'draft'
  | 'published'
  | 'clarification'
  | 'closed'
  | 'evaluation'
  | 'awarded'
  | 'cancelled';

export type RfqLevel = 0 | 1 | 2 | 3 | 4 | 5;

export type ClarificationVisibility = 'private' | 'shared';

export type BidStatus = 'draft' | 'submitted' | 'withdrawn' | 'locked';

export type RfqVendorStatus = 'invited' | 'acknowledged' | 'declined' | 'submitted';

export interface Rfq extends BaseEntity {
  rfqNumber: string;
  projectId: string;
  wbsId: string;
  costCodeId: string;
  packageId: string | undefined;
  prId: string | undefined;
  title: string;
  level: RfqLevel;
  procurementRoute: ProcurementRoute;
  scopeOfWork: string;
  submissionDeadline: string;
  bidValidityDays: number;
  paymentTerms: string | undefined;
  evaluationMethod: string;
  technicalWeight: number;
  commercialWeight: number;
  clarificationDeadline: string | undefined;
  sealedBidding: boolean;
  bidOpeningTime: string | undefined;
  status: RfqStatus;
  directAppointmentJustification: string | undefined;
  minVendorsRequired: number;
  createdBy: string;
}

export interface RfqItem {
  id: string;
  rfqId: string;
  itemCode: string;
  description: string;
  category: string | undefined;
  specification: string | undefined;
  drawingReference: string | undefined;
  quantity: number;
  unit: string;
  requiredDeliveryDate: string | undefined;
  location: string | undefined;
  inclusions: string | undefined;
  exclusions: string | undefined;
  sortOrder: number;
  createdAt: string;
}

export interface RfqVendor {
  id: string;
  rfqId: string;
  vendorId: string;
  vendorName: string;
  vendorStatus: string;
  performanceScore: number | undefined;
  invitedAt: string;
  acknowledgedAt: string | undefined;
  status: RfqVendorStatus;
}

export interface Clarification {
  id: string;
  rfqId: string;
  vendorId: string;
  vendorName: string;
  question: string;
  answer: string | undefined;
  visibility: ClarificationVisibility;
  askedAt: string;
  answeredAt: string | undefined;
  answeredBy: string | undefined;
}

export interface Addendum {
  id: string;
  rfqId: string;
  title: string;
  content: string | undefined;
  description: string;
  extendDeadline: string | undefined;
  deadlineExtension: string | undefined;
  issuedBy: string;
  issuedAt: string;
  distributedAt: string | undefined;
}

export interface Bid {
  id: string;
  rfqId: string;
  vendorId: string;
  vendorName: string;
  submissionReference: string;
  revisionNumber: number;
  technicalResponse: string | undefined;
  commercialResponse: string | undefined;
  totalPrice: number | undefined;
  discountPercentage: number | undefined;
  taxAmount: number | undefined;
  deliveryDays: number | undefined;
  paymentTerms: string | undefined;
  warrantyMonths: number | undefined;
  validityDays: number;
  deviationStatement: string | undefined;
  status: BidStatus;
  submittedBy: string | undefined;
  submittedAt: string | undefined;
  lockedAt: string | undefined;
  createdAt: string;
  updatedAt: string;
}

// Request types

export interface CreateRfqRequest {
  projectId: string;
  wbsId: string;
  costCodeId: string;
  packageId?: string | undefined;
  prId?: string | undefined;
  title: string;
  level: RfqLevel;
  procurementRoute: ProcurementRoute;
  scopeOfWork: string;
  submissionDeadline: string;
  bidValidityDays: number;
  paymentTerms?: string | undefined;
  evaluationMethod: string;
  technicalWeight: number;
  commercialWeight: number;
  clarificationDeadline?: string | undefined;
  sealedBidding: boolean;
  bidOpeningTime?: string | undefined;
  directAppointmentJustification?: string | undefined;
}

export interface InviteVendorsRequest {
  vendorIds: string[];
}

export interface AnswerClarificationRequest {
  clarificationId: string;
  answer: string;
  visibility: ClarificationVisibility;
}

export interface CreateAddendumRequest {
  title: string;
  description: string;
  deadlineExtension?: string | undefined;
}

export interface RouteOverrideRequest {
  justification: string;
}

export interface FewerVendorsOverrideRequest {
  justification: string;
}

// Vendor search for invitation
export interface VendorSearchResult {
  id: string;
  vendorName: string;
  status: string;
  performanceScore: number | undefined;
  catalogCategories: string[];
}

// Constants
export const PROCUREMENT_ROUTE_OPTIONS: Array<{ value: ProcurementRoute; label: string; minVendors: number }> = [
  { value: 'simple_rfq', label: 'Simple RFQ', minVendors: 2 },
  { value: 'competitive_rfq', label: 'Competitive RFQ', minVendors: 3 },
  { value: 'technical_commercial_rfq', label: 'Technical & Commercial RFQ', minVendors: 3 },
  { value: 'formal_tender', label: 'Formal Tender', minVendors: 3 },
  { value: 'two_envelope_tender', label: 'Two-Envelope Tender', minVendors: 3 },
  { value: 'direct_appointment', label: 'Direct Appointment', minVendors: 1 },
  { value: 'emergency_purchase', label: 'Emergency Purchase', minVendors: 1 },
];

export const RFQ_LEVEL_OPTIONS: Array<{ value: RfqLevel; label: string }> = [
  { value: 0, label: 'L0 - Feasibility' },
  { value: 1, label: 'L1 - Concept Design' },
  { value: 2, label: 'L2 - Detailed Design' },
  { value: 3, label: 'L3 - Construction' },
  { value: 4, label: 'L4 - Handover' },
  { value: 5, label: 'L5 - Close-out' },
];
