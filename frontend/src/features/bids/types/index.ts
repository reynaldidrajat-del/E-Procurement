import type { BaseEntity } from '@/types';

export type BidStatus = 'draft' | 'submitted' | 'withdrawn' | 'locked';

export interface BidItem {
  id: string;
  bidId: string;
  rfqItemId: string;
  unitPrice: number;
  quantity: number;
  totalPrice: number;
  createdAt: string;
}

export interface Bid extends BaseEntity {
  rfqId: string;
  vendorId: string;
  referenceNumber: string;
  status: BidStatus;
  technicalResponse: string | undefined;
  totalPrice: number;
  discountPercentage: number | undefined;
  taxAmount: number | undefined;
  deliveryDays: number;
  paymentTerms: string | undefined;
  warrantyMonths: number | undefined;
  validityDays: number;
  deviationStatement: string | undefined;
  revisionNumber: number;
  submittedBy: string | undefined;
  submittedAt: string | undefined;
  items: BidItem[];
}

export interface BidSubmitRequest {
  technical_response: string;
  items: BidItemInput[];
  total_price: number;
  discount_percentage?: number | undefined;
  tax_amount?: number | undefined;
  delivery_days: number;
  payment_terms?: string | undefined;
  warranty_months?: number | undefined;
  validity_days: number;
  deviation_statement?: string | undefined;
}

export interface BidItemInput {
  rfq_item_id: string;
  unit_price: number;
  quantity: number;
}

export interface BidUpdateRequest extends BidSubmitRequest {
  status: 'draft' | 'submitted';
}

export interface BidSubmitResponse {
  bid: Bid;
  reference_number: string;
  submitted_at: string;
}

export interface BidWithdrawResponse {
  bid: Bid;
  withdrawn_at: string;
}

export interface RfqItem {
  id: string;
  rfqId: string;
  itemCode: string;
  description: string;
  category: string | undefined;
  specification: string | undefined;
  quantity: number;
  unit: string;
}

export interface RfqDetail {
  id: string;
  rfqNumber: string;
  title: string;
  submissionDeadline: string;
  bidValidityPeriod: number;
  paymentTerms: string | undefined;
  status: string;
  items: RfqItem[];
}
