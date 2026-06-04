import type { BaseEntity } from '@/types';

export type NotificationChannel = 'in_app' | 'email';

export type NotificationEventType =
  | 'approval_pending'
  | 'approval_completed'
  | 'rfq_invitation'
  | 'bid_deadline_reminder'
  | 'document_expiry'
  | 'payment_status_change'
  | 'po_acknowledgment'
  | 'contract_milestone'
  | 'escalation'
  | 'vendor_status_change';

export interface Notification extends BaseEntity {
  userId: string;
  eventType: NotificationEventType;
  title: string;
  message: string;
  objectType: string | undefined;
  objectId: string | undefined;
  isRead: boolean;
  readAt: string | undefined;
}

export interface NotificationPreference {
  eventType: NotificationEventType;
  inApp: boolean;
  email: boolean;
}

export interface NotificationPreferencesResponse {
  preferences: NotificationPreference[];
}

export interface UpdatePreferencesRequest {
  preferences: NotificationPreference[];
}

export interface MarkReadResponse {
  id: string;
  isRead: boolean;
  readAt: string;
}

// --- Constants ---

export const NOTIFICATION_EVENT_TYPE_OPTIONS: Array<{ value: NotificationEventType; label: string }> = [
  { value: 'approval_pending', label: 'Approval Pending' },
  { value: 'approval_completed', label: 'Approval Completed' },
  { value: 'rfq_invitation', label: 'RFQ Invitation' },
  { value: 'bid_deadline_reminder', label: 'Bid Deadline Reminder' },
  { value: 'document_expiry', label: 'Document Expiry' },
  { value: 'payment_status_change', label: 'Payment Status Change' },
  { value: 'po_acknowledgment', label: 'PO Acknowledgment' },
  { value: 'contract_milestone', label: 'Contract Milestone' },
  { value: 'escalation', label: 'Escalation' },
  { value: 'vendor_status_change', label: 'Vendor Status Change' },
];

export const MAX_STORED_NOTIFICATIONS = 500;
