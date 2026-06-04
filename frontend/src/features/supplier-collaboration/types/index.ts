export type LineAcknowledgementStatus = 'accepted' | 'rejected' | 'propose_change';
export type SupplierNoticeType = 'delivery_notice' | 'service_entry';
export type SupplierObjectType = 'rfq' | 'po' | 'contract' | 'invoice' | 'vendor';

export interface LineAcknowledgement {
  id: string;
  poId: string;
  poLineItemId: string;
  vendorId: string;
  status: LineAcknowledgementStatus;
  proposedQuantity?: number | undefined;
  proposedUnitPrice?: number | undefined;
  confirmedDeliveryDate?: string | undefined;
  notes?: string | undefined;
  createdBy?: string | undefined;
  createdAt: string;
  updatedAt: string;
}

export interface LineAcknowledgementInput {
  poLineItemId: string;
  status: LineAcknowledgementStatus;
  proposedQuantity?: number | undefined;
  proposedUnitPrice?: number | undefined;
  confirmedDeliveryDate?: string | undefined;
  notes?: string | undefined;
}

export interface SupplierServiceNotice {
  id: string;
  poId: string;
  vendorId: string;
  noticeType: SupplierNoticeType;
  plannedDate: string;
  referenceNumber?: string | undefined;
  notes?: string | undefined;
  payload: Record<string, unknown>;
  createdBy?: string | undefined;
  createdAt: string;
}

export interface SupplierServiceNoticeInput {
  noticeType: SupplierNoticeType;
  plannedDate: string;
  referenceNumber?: string | undefined;
  notes?: string | undefined;
  payload?: Record<string, unknown> | undefined;
}

export interface SupplierMessage {
  id: string;
  vendorId: string;
  objectType: SupplierObjectType;
  objectId: string;
  senderUserId?: string | undefined;
  message: string;
  createdAt: string;
}

export interface SupplierMessageInput {
  vendorId: string;
  objectType: SupplierObjectType;
  objectId: string;
  message: string;
}

export interface SupplierActivityEvent {
  id: string;
  vendorId: string;
  objectType: SupplierObjectType;
  objectId: string;
  eventType: string;
  eventSummary: string;
  payload: Record<string, unknown>;
  createdBy?: string | undefined;
  createdAt: string;
}
