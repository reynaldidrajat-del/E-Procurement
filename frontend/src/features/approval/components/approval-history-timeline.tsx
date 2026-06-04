import { Badge, Card, CardHeader, CardTitle, CardContent } from '@/components/ui';
import { formatLocaleDateTime } from '@/lib/utils';
import type { ApprovalRequest, ApprovalStep, StepDecision } from '../types';

interface ApprovalHistoryTimelineProps {
  approval: ApprovalRequest;
}

const decisionVariant: Record<StepDecision, 'success' | 'danger' | 'warning'> = {
  approved: 'success',
  rejected: 'danger',
  revision_requested: 'warning',
};

const decisionLabel: Record<StepDecision, string> = {
  approved: 'Approved',
  rejected: 'Rejected',
  revision_requested: 'Revision Requested',
};

function StepIcon({ step }: { step: ApprovalStep }) {
  if (!step.decision) {
    return (
      <div className="flex h-8 w-8 items-center justify-center rounded-full border-2 border-primary-500 bg-white">
        <div className="h-3 w-3 animate-pulse rounded-full bg-primary-500" />
      </div>
    );
  }

  if (step.decision === 'approved') {
    return (
      <div className="flex h-8 w-8 items-center justify-center rounded-full bg-green-500 text-white">
        <svg className="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
        </svg>
      </div>
    );
  }

  if (step.decision === 'rejected') {
    return (
      <div className="flex h-8 w-8 items-center justify-center rounded-full bg-red-500 text-white">
        <svg className="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
        </svg>
      </div>
    );
  }

  return (
    <div className="flex h-8 w-8 items-center justify-center rounded-full bg-yellow-500 text-white">
      <svg className="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
      </svg>
    </div>
  );
}

export function ApprovalHistoryTimeline({ approval }: ApprovalHistoryTimelineProps) {
  const sortedSteps = [...approval.steps].sort((a, b) => a.stepOrder - b.stepOrder);

  return (
    <Card>
      <CardHeader>
        <CardTitle>Approval Timeline</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="space-y-0">
          {/* Submission event */}
          <div className="flex gap-4 pb-6">
            <div className="flex flex-col items-center">
              <div className="flex h-8 w-8 items-center justify-center rounded-full bg-blue-500 text-white">
                <svg className="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 19l9 2-9-18-9 18 9-2zm0 0v-8" />
                </svg>
              </div>
              {sortedSteps.length > 0 && (
                <div className="mt-2 w-px flex-1 bg-secondary-200" />
              )}
            </div>
            <div className="flex-1 pb-2">
              <p className="text-sm font-medium text-secondary-900">Submitted for Approval</p>
              <p className="text-xs text-secondary-500">
                {formatLocaleDateTime(approval.submittedAt, 'id-ID', {
                  day: '2-digit',
                  month: 'short',
                  year: 'numeric',
                  hour: '2-digit',
                  minute: '2-digit',
                })}
              </p>
            </div>
          </div>

          {/* Steps */}
          {sortedSteps.map((step, index) => (
            <div key={step.id} className="flex gap-4 pb-6">
              <div className="flex flex-col items-center">
                <StepIcon step={step} />
                {index < sortedSteps.length - 1 && (
                  <div className="mt-2 w-px flex-1 bg-secondary-200" />
                )}
              </div>
              <div className="flex-1 pb-2">
                <div className="flex items-center gap-2">
                  <p className="text-sm font-medium text-secondary-900">
                    Step {step.stepOrder}
                  </p>
                  {step.decision && (
                    <Badge variant={decisionVariant[step.decision]}>
                      {decisionLabel[step.decision]}
                    </Badge>
                  )}
                  {!step.decision && (
                    <Badge variant="info">Pending</Badge>
                  )}
                </div>
                {step.decidedAt && (
                  <p className="text-xs text-secondary-500">
                    {formatLocaleDateTime(step.decidedAt, 'id-ID', {
                      day: '2-digit',
                      month: 'short',
                      year: 'numeric',
                      hour: '2-digit',
                      minute: '2-digit',
                    })}
                  </p>
                )}
                {!step.decidedAt && (
                  <p className="text-xs text-secondary-500">
                    SLA Deadline:{' '}
                    {formatLocaleDateTime(step.slaDeadline, 'id-ID', {
                      day: '2-digit',
                      month: 'short',
                      year: 'numeric',
                      hour: '2-digit',
                      minute: '2-digit',
                    })}
                  </p>
                )}
                {step.remarks && (
                  <p className="mt-1 text-sm text-secondary-600 italic">
                    &ldquo;{step.remarks}&rdquo;
                  </p>
                )}
                {step.delegateId && (
                  <p className="mt-1 text-xs text-secondary-400">
                    Acted by delegate
                  </p>
                )}
              </div>
            </div>
          ))}

          {/* Completion event */}
          {approval.completedAt && (
            <div className="flex gap-4">
              <div className="flex flex-col items-center">
                <div className={`flex h-8 w-8 items-center justify-center rounded-full text-white ${
                  approval.status === 'approved' ? 'bg-green-600' : 'bg-red-600'
                }`}>
                  <svg className="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                </div>
              </div>
              <div className="flex-1">
                <p className="text-sm font-medium text-secondary-900">
                  {approval.status === 'approved' ? 'Approved' : 'Rejected'}
                </p>
                <p className="text-xs text-secondary-500">
                  {formatLocaleDateTime(approval.completedAt, 'id-ID', {
                    day: '2-digit',
                    month: 'short',
                    year: 'numeric',
                    hour: '2-digit',
                    minute: '2-digit',
                  })}
                </p>
              </div>
            </div>
          )}
        </div>
      </CardContent>
    </Card>
  );
}
