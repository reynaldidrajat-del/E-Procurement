import type { BadgeProps } from '@/components/ui';

export type DocumentApprovalStatus =
  | 'draft'
  | 'submitted'
  | 'partially_approved'
  | 'approved'
  | 'rejected';

export interface DocumentStatusRule {
  label: string;
  description: string;
  variant: NonNullable<BadgeProps['variant']>;
  isEditable: boolean;
}

export const DOCUMENT_APPROVAL_STATUS_RULES: Record<DocumentApprovalStatus, DocumentStatusRule> = {
  draft: {
    label: 'Draft',
    description: 'Saved but not submitted for approval.',
    variant: 'default',
    isEditable: true,
  },
  submitted: {
    label: 'Submitted',
    description: 'Submitted and waiting for the first approval decision.',
    variant: 'info',
    isEditable: false,
  },
  partially_approved: {
    label: 'Partially Approved',
    description: 'Approved by at least one approver, with remaining approvals still pending.',
    variant: 'warning',
    isEditable: false,
  },
  approved: {
    label: 'Approved',
    description: 'Approved by every required approver.',
    variant: 'success',
    isEditable: false,
  },
  rejected: {
    label: 'Rejected',
    description: 'Rejected by at least one approver.',
    variant: 'danger',
    isEditable: false,
  },
};

const DOCUMENT_STATUS_ALIASES: Record<string, DocumentStatusRule> = {
  in_review: DOCUMENT_APPROVAL_STATUS_RULES.partially_approved,
  budget_checked: {
    label: 'Budget Checked',
    description: 'Budget check completed and still pending approval completion.',
    variant: 'info',
    isEditable: false,
  },
};

function formatUnknownStatus(status: string): string {
  return status
    .replace(/_/g, ' ')
    .replace(/\b\w/g, (character) => character.toUpperCase());
}

export function getDocumentStatusRule(status: string): DocumentStatusRule {
  const approvalStatus = status as DocumentApprovalStatus;

  return (
    DOCUMENT_APPROVAL_STATUS_RULES[approvalStatus] ??
    DOCUMENT_STATUS_ALIASES[status] ?? {
      label: formatUnknownStatus(status),
      description: 'Document is not editable after it leaves draft.',
      variant: 'default',
      isEditable: false,
    }
  );
}

export function canEditDocument(status: string | undefined): boolean {
  if (!status) return false;
  return getDocumentStatusRule(status).isEditable;
}

export function getDocumentStatusLabel(status: string): string {
  return getDocumentStatusRule(status).label;
}

export function getDocumentStatusVariant(status: string): NonNullable<BadgeProps['variant']> {
  return getDocumentStatusRule(status).variant;
}

export function getDocumentActionLabel(status: string | undefined): 'Edit' | 'Open' {
  return canEditDocument(status) ? 'Edit' : 'Open';
}
