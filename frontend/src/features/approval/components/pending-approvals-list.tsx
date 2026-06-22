import { useState } from 'react';
import {
  Badge,
  Button,
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
  Card,
  CardHeader,
  CardTitle,
  CardContent,
} from '@/components/ui';
import { formatLocaleDateTime } from '@/lib/utils';
import { usePendingApprovals } from '../hooks/use-approval';
import type { ApprovalRequest, ApprovalStatus, ApprovalObjectType } from '../types';
import { SlaCountdown } from './sla-countdown';

interface PendingApprovalsListProps {
  onSelectApproval: (approval: ApprovalRequest) => void;
}

const statusVariant: Record<ApprovalStatus, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
  submitted: 'info',
  in_review: 'warning',
  approved: 'success',
  rejected: 'danger',
  need_revision: 'warning',
  escalated: 'danger',
};

const statusLabel: Record<ApprovalStatus, string> = {
  submitted: 'Submitted',
  in_review: 'Partially Approved',
  approved: 'Approved',
  rejected: 'Rejected',
  need_revision: 'Need Revision',
  escalated: 'Escalated',
};

const objectTypeLabel: Record<ApprovalObjectType, string> = {
  project: 'Project',
  purchase_request: 'Purchase Request',
  rfq: 'RFQ',
  award: 'Award',
  purchase_order: 'Purchase Order',
  contract: 'Contract',
  variation_order: 'Variation Order',
  invoice: 'Invoice',
  budget_revision: 'Budget Revision',
};

export function PendingApprovalsList({ onSelectApproval }: PendingApprovalsListProps) {
  const { data: approvals, isLoading } = usePendingApprovals();
  const [filter, setFilter] = useState<ApprovalObjectType | 'all'>('all');

  const filteredApprovals = (approvals ?? []).filter(
    (a) => filter === 'all' || a.objectType === filter,
  );

  const getCurrentStep = (approval: ApprovalRequest) => {
    const pendingStep = approval.steps.find((s) => !s.decision);
    return pendingStep ?? approval.steps[approval.steps.length - 1];
  };

  return (
    <Card>
      <CardHeader>
        <CardTitle>Pending Approvals</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="mb-4 flex flex-wrap gap-2">
          <Button
            variant={filter === 'all' ? 'primary' : 'ghost'}
            size="sm"
            onClick={() => setFilter('all')}
          >
            All
          </Button>
          {Object.entries(objectTypeLabel).map(([value, label]) => (
            <Button
              key={value}
              variant={filter === value ? 'primary' : 'ghost'}
              size="sm"
              onClick={() => setFilter(value as ApprovalObjectType)}
            >
              {label}
            </Button>
          ))}
        </div>

        {isLoading ? (
          <div className="flex justify-center py-8">
            <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
          </div>
        ) : (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Type</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Step</TableHead>
                <TableHead>SLA Remaining</TableHead>
                <TableHead>Submitted</TableHead>
                <TableHead>Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {filteredApprovals.map((approval) => {
                const currentStep = getCurrentStep(approval);
                return (
                  <TableRow key={approval.id}>
                    <TableCell>
                      <span className="text-sm font-medium">
                        {objectTypeLabel[approval.objectType]}
                      </span>
                    </TableCell>
                    <TableCell>
                      <Badge variant={statusVariant[approval.status]}>
                        {statusLabel[approval.status]}
                      </Badge>
                    </TableCell>
                    <TableCell>
                      <span className="text-sm text-secondary-600">
                        Step {currentStep?.stepOrder ?? '-'}
                      </span>
                    </TableCell>
                    <TableCell>
                      {currentStep && (
                        <SlaCountdown deadline={currentStep.slaDeadline} />
                      )}
                    </TableCell>
                    <TableCell className="text-sm text-secondary-600">
                      {formatLocaleDateTime(approval.submittedAt, 'id-ID', {
                        day: '2-digit',
                        month: 'short',
                        year: 'numeric',
                        hour: '2-digit',
                        minute: '2-digit',
                      })}
                    </TableCell>
                    <TableCell>
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => onSelectApproval(approval)}
                      >
                        Review
                      </Button>
                    </TableCell>
                  </TableRow>
                );
              })}
              {filteredApprovals.length === 0 && (
                <TableRow>
                  <TableCell colSpan={6} className="text-center text-secondary-500">
                    No pending approvals.
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        )}
      </CardContent>
    </Card>
  );
}
