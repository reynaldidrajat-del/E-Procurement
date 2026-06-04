import { useContractAuditTrail } from '../hooks/use-contracts';
import { formatLocaleDateTime } from '@/lib/utils';
import type { ContractAuditEntry } from '../types';

interface ContractAuditTrailProps {
  contractId: string;
}

const ACTION_LABELS: Record<string, string> = {
  contract_created: 'Contract Created',
  contract_issued: 'Contract Issued',
  contract_activated: 'Contract Activated',
  contract_completed: 'Contract Completed',
  contract_terminated: 'Contract Terminated',
  contract_suspended: 'Contract Suspended',
  vo_created: 'Variation Order Created',
  vo_approved: 'Variation Order Approved',
  vo_rejected: 'Variation Order Rejected',
  milestone_completed: 'Milestone Completed',
  milestone_updated: 'Milestone Updated',
  legal_review_approved: 'Legal Review Approved',
  legal_review_rejected: 'Legal Review Rejected',
  value_updated: 'Contract Value Updated',
  end_date_updated: 'End Date Updated',
};

const ACTION_COLORS: Record<string, string> = {
  contract_created: 'bg-blue-500',
  contract_issued: 'bg-green-500',
  contract_activated: 'bg-green-600',
  contract_completed: 'bg-green-700',
  contract_terminated: 'bg-red-500',
  contract_suspended: 'bg-orange-500',
  vo_created: 'bg-purple-500',
  vo_approved: 'bg-green-500',
  vo_rejected: 'bg-red-500',
  milestone_completed: 'bg-teal-500',
  milestone_updated: 'bg-teal-400',
  legal_review_approved: 'bg-green-500',
  legal_review_rejected: 'bg-red-500',
  value_updated: 'bg-yellow-500',
  end_date_updated: 'bg-yellow-500',
};

export function ContractAuditTrail({ contractId }: ContractAuditTrailProps) {
  const { data, isLoading } = useContractAuditTrail(contractId);

  if (isLoading) {
    return (
      <div className="flex justify-center py-6">
        <div className="h-5 w-5 animate-spin rounded-full border-2 border-primary-600 border-t-transparent" />
      </div>
    );
  }

  const entries = data?.entries ?? [];

  if (entries.length === 0) {
    return (
      <div className="py-4 text-center text-sm text-secondary-500">
        No audit trail entries found.
      </div>
    );
  }

  return (
    <div className="space-y-4">
      <h4 className="text-sm font-medium text-secondary-700">Audit Trail</h4>

      <div className="space-y-0">
        {entries.map((entry, index) => (
          <AuditEntryItem
            key={entry.id}
            entry={entry}
            isLast={index === entries.length - 1}
          />
        ))}
      </div>
    </div>
  );
}

interface AuditEntryItemProps {
  entry: ContractAuditEntry;
  isLast: boolean;
}

function AuditEntryItem({ entry, isLast }: AuditEntryItemProps) {
  const actionLabel = ACTION_LABELS[entry.action] ?? entry.action;
  const dotColor = ACTION_COLORS[entry.action] ?? 'bg-secondary-400';

  return (
    <div className="flex gap-3">
      {/* Timeline connector */}
      <div className="flex flex-col items-center">
        <div className={`mt-1 h-2.5 w-2.5 shrink-0 rounded-full ${dotColor}`} />
        {!isLast && <div className="mt-1 w-0.5 flex-1 bg-secondary-200" />}
      </div>

      {/* Content */}
      <div className="flex-1 pb-4">
        <div className="flex items-start justify-between">
          <p className="text-sm font-medium text-secondary-900">{actionLabel}</p>
          <time className="shrink-0 text-xs text-secondary-500">
            {formatLocaleDateTime(entry.createdAt, 'id-ID', {
              dateStyle: 'short',
              timeStyle: 'short',
            })}
          </time>
        </div>

        {/* Value changes */}
        {(entry.previousValue || entry.newValue) && (
          <div className="mt-1 flex items-center gap-2 text-xs">
            {entry.previousValue && (
              <span className="rounded bg-red-50 px-1.5 py-0.5 text-red-700">
                {entry.previousValue}
              </span>
            )}
            {entry.previousValue && entry.newValue && (
              <span className="text-secondary-400">→</span>
            )}
            {entry.newValue && (
              <span className="rounded bg-green-50 px-1.5 py-0.5 text-green-700">
                {entry.newValue}
              </span>
            )}
          </div>
        )}

        {/* Details */}
        {entry.details && (
          <p className="mt-1 text-xs text-secondary-500">{entry.details}</p>
        )}

        {/* Actor */}
        <p className="mt-0.5 text-xs text-secondary-400">
          by {entry.actor}
        </p>
      </div>
    </div>
  );
}
