import type { BaseEntity } from '@/types';

export type POStatus =
  | 'draft'
  | 'issued'
  | 'acknowledged'
  | 'partially_delivered'
  | 'fully_delivered'
  | 'closed'
  | 'cancelled';

export const PO_STATUS_SEQUENCE: POStatus[] = [
  'draft',
  'issued',
  'acknowledged',
  'partially_delivered',
  'fully_delivered',
  'closed',
];

export interface PurchaseOrder extends BaseEntity {
  poNumber: string;
  projectId: string;
  projectCode: string | undefined;
  vendorId: string;
  vendorName: string | undefined;
  rfqId: string | undefined;
  rfqNumber: string | undefined;
  awardReference: string | undefined;
  budgetLineId: string | undefined;
  totalValue: number;
  taxAmount: number;
  grandTotal: number;
  currency: string;
  paymentTerms: string | undefined;
  warrantyMonths: number | undefined;
  retentionPercentage: number | undefined;
  deliverySchedule: string | undefined;
  status: POStatus;
  issuedAt: string | undefined;
  issuedBy: string | undefined;
  acknowledgedAt: string | undefined;
  acknowledgedBy: string | undefined;
  cancelledAt: string | undefined;
  cancelledBy: string | undefined;
  cancellationReason: string | undefined;
  createdBy: string;
}

export interface POLineItem {
  id: string;
  poId: string;
  itemCode: string | undefined;
  description: string;
  specification: string | undefined;
  quantity: number;
  unit: string;
  unitPrice: number;
  taxRate: number | undefined;
  taxAmount: number;
  totalPrice: number | undefined;
  totalAmount: number;
  deliveryDate: string | undefined;
  deliveryLocation: string | undefined;
  sortOrder: number;
  createdAt: string;
}

export interface CreatePORequest {
  awardReference?: string | undefined;
  rfqId?: string | undefined;
  vendorId: string;
  projectId: string;
  budgetLineId: string;
  paymentTerms?: string | undefined;
  warrantyMonths?: number | undefined;
  retentionPercentage?: number | undefined;
  deliverySchedule?: string | undefined;
  lineItems: CreatePOLineItemInput[];
}

export interface CreatePOLineItemInput {
  itemCode?: string | undefined;
  description: string;
  specification?: string | undefined;
  quantity: number;
  unit: string;
  unitPrice: number;
  taxRate?: number | undefined;
  deliveryDate?: string | undefined;
  deliveryLocation?: string | undefined;
}

export interface IssuePORequest {
  notes?: string | undefined;
}

export interface AcknowledgePORequest {
  notes?: string | undefined;
}

export interface CancelPORequest {
  reason: string;
}

export interface POListFilters {
  status?: POStatus | undefined;
  projectId?: string | undefined;
  vendorId?: string | undefined;
}

export const PO_STATUS_LABELS: Record<POStatus, string> = {
  draft: 'Draft',
  issued: 'Issued',
  acknowledged: 'Acknowledged',
  partially_delivered: 'Partially Delivered',
  fully_delivered: 'Fully Delivered',
  closed: 'Closed',
  cancelled: 'Cancelled',
};

export const PO_STATUS_VARIANTS: Record<POStatus, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
  draft: 'default',
  issued: 'info',
  acknowledged: 'success',
  partially_delivered: 'warning',
  fully_delivered: 'success',
  closed: 'default',
  cancelled: 'danger',
};
