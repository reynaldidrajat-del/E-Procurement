import type { BaseEntity } from '@/types';

export type KnownAuditAction =
  | 'create'
  | 'update'
  | 'delete'
  | 'approve'
  | 'reject'
  | 'submit'
  | 'login'
  | 'login_failed'
  | 'logout'
  | 'upload'
  | 'download'
  | 'export'
  | 'status_change'
  | 'bid_submit'
  | 'bid_open'
  | 'escalate';

export type AuditAction = KnownAuditAction | (string & {});

export type KnownAuditObjectType =
  | 'user'
  | 'role'
  | 'project'
  | 'vendor'
  | 'purchase_request'
  | 'rfq'
  | 'bid'
  | 'evaluation'
  | 'approval'
  | 'purchase_order'
  | 'contract'
  | 'variation_order'
  | 'invoice'
  | 'grn'
  | 'document'
  | 'notification'
  | 'budget';

export type AuditObjectType = KnownAuditObjectType | (string & {});

export interface AuditLog extends BaseEntity {
  actorId: string;
  actorName: string;
  actorType: 'internal' | 'vendor' | 'system';
  action: AuditAction;
  objectType: AuditObjectType;
  objectId: string;
  objectLabel: string | undefined;
  beforeState: Record<string, unknown> | undefined;
  afterState: Record<string, unknown> | undefined;
  ipAddress: string;
  userAgent: string;
  timestamp: string;
}

export interface AuditLogFilter {
  actor?: string | undefined;
  action?: AuditAction | undefined;
  objectType?: AuditObjectType | undefined;
  objectId?: string | undefined;
  dateFrom?: string | undefined;
  dateTo?: string | undefined;
  page?: number | undefined;
  pageSize?: number | undefined;
}

export type AuditExportFormat = 'excel' | 'pdf';

export interface AuditExportRequest {
  format: AuditExportFormat;
  filter: AuditLogFilter;
}

export interface AuditExportResponse {
  downloadUrl: string;
  fileName: string;
  recordCount?: number | undefined;
}

// --- Constants ---

export const AUDIT_ACTION_OPTIONS: Array<{ value: KnownAuditAction; label: string }> = [
  { value: 'create', label: 'Create' },
  { value: 'update', label: 'Update' },
  { value: 'delete', label: 'Delete' },
  { value: 'approve', label: 'Approve' },
  { value: 'reject', label: 'Reject' },
  { value: 'submit', label: 'Submit' },
  { value: 'login', label: 'Login' },
  { value: 'login_failed', label: 'Login Failed' },
  { value: 'logout', label: 'Logout' },
  { value: 'upload', label: 'Upload' },
  { value: 'download', label: 'Download' },
  { value: 'export', label: 'Export' },
  { value: 'status_change', label: 'Status Change' },
  { value: 'bid_submit', label: 'Bid Submit' },
  { value: 'bid_open', label: 'Bid Open' },
  { value: 'escalate', label: 'Escalate' },
];

export const AUDIT_OBJECT_TYPE_OPTIONS: Array<{ value: KnownAuditObjectType; label: string }> = [
  { value: 'user', label: 'User' },
  { value: 'role', label: 'Role' },
  { value: 'project', label: 'Project' },
  { value: 'vendor', label: 'Vendor' },
  { value: 'purchase_request', label: 'Purchase Request' },
  { value: 'rfq', label: 'RFQ' },
  { value: 'bid', label: 'Bid' },
  { value: 'evaluation', label: 'Evaluation' },
  { value: 'approval', label: 'Approval' },
  { value: 'purchase_order', label: 'Purchase Order' },
  { value: 'contract', label: 'Contract' },
  { value: 'variation_order', label: 'Variation Order' },
  { value: 'invoice', label: 'Invoice' },
  { value: 'grn', label: 'GRN' },
  { value: 'document', label: 'Document' },
  { value: 'notification', label: 'Notification' },
  { value: 'budget', label: 'Budget' },
];

export const AUDIT_PAGE_SIZE = 100;
export const AUDIT_MAX_EXPORT_RECORDS = 50_000;
