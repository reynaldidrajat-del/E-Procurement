import type { BaseEntity } from '@/types';

export type InvoiceStatus =
  | 'submitted'
  | 'pending_verification'
  | 'verified'
  | 'approved_for_payment'
  | 'paid'
  | 'rejected'
  | 'on_hold';

export const INVOICE_STATUS_SEQUENCE: InvoiceStatus[] = [
  'submitted',
  'pending_verification',
  'verified',
  'approved_for_payment',
  'paid',
];

export const INVOICE_STATUS_LABELS: Record<InvoiceStatus, string> = {
  submitted: 'Submitted',
  pending_verification: 'Pending Verification',
  verified: 'Verified',
  approved_for_payment: 'Approved for Payment',
  paid: 'Paid',
  rejected: 'Rejected',
  on_hold: 'On Hold',
};

export const INVOICE_STATUS_VARIANTS: Record<InvoiceStatus, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
  submitted: 'info',
  pending_verification: 'warning',
  verified: 'info',
  approved_for_payment: 'success',
  paid: 'success',
  rejected: 'danger',
  on_hold: 'warning',
};

export type InvoiceType = 'material' | 'service';

export interface Invoice extends BaseEntity {
  invoiceNumber: string;
  vendorId: string;
  vendorName: string | undefined;
  poId: string | undefined;
  poNumber: string | undefined;
  contractId: string | undefined;
  contractNumber: string | undefined;
  invoiceType: InvoiceType;
  invoiceDate: string;
  dueDate: string | undefined;
  value: number | undefined;
  subtotal: number;
  taxAmount: number;
  totalValue: number;
  currency: string;
  taxInvoiceNumber: string | undefined;
  status: InvoiceStatus;
  matchResult: MatchResult | undefined;
  verifiedAt: string | undefined;
  verifiedBy: string | undefined;
  paidAt: string | undefined;
  rejectionReason: string | undefined;
  submittedBy: string;
  attachments: InvoiceAttachment[];
}

export interface InvoiceAttachment {
  id: string;
  fileName: string;
  fileSize: number;
  mimeType: string;
  uploadedAt: string;
}

export type MatchStatus = 'passed' | 'failed' | 'pending';

export interface MatchResult {
  status: MatchStatus;
  matchedAt: string | undefined;
  discrepancies: MatchDiscrepancy[];
}

export interface MatchDiscrepancy {
  field: string;
  description: string;
  expectedValue: string;
  invoicedValue: string;
  lineItemId: string | undefined;
}

export interface CreateInvoiceRequest {
  invoiceNumber: string;
  vendorId: string;
  poId?: string | undefined;
  contractId?: string | undefined;
  invoiceType: InvoiceType;
  invoiceDate: string;
  dueDate?: string | undefined;
  subtotal: number;
  taxAmount: number;
  totalValue: number;
  taxInvoiceNumber?: string | undefined;
  attachments?: File[] | undefined;
}

export interface VerifyInvoiceRequest {
  approved: boolean;
  notes?: string | undefined;
  rejectionReason?: string | undefined;
}

export interface UpdatePaymentStatusRequest {
  status: InvoiceStatus;
  notes?: string | undefined;
  paymentReference?: string | undefined;
  paymentDate?: string | undefined;
}

export interface InvoiceListFilters {
  status?: InvoiceStatus | undefined;
  vendorId?: string | undefined;
  poId?: string | undefined;
  invoiceType?: InvoiceType | undefined;
}

export interface InvoiceNotification {
  id: string;
  invoiceId: string;
  invoiceNumber: string;
  message: string;
  previousStatus: InvoiceStatus | undefined;
  newStatus: InvoiceStatus;
  createdAt: string;
  read: boolean;
}
