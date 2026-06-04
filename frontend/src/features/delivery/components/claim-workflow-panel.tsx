import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Card, CardContent, CardHeader, CardTitle, Badge } from '@/components/ui';
import { formatLocaleDateTime } from '@/lib/utils';
import { useQSVerifyProgressClaim, usePMApproveProgressClaim } from '../hooks/use-delivery';
import { qsVerifySchema, pmApproveSchema, type QSVerifyFormValues, type PMApproveFormValues } from '../schemas/delivery-schema';
import { PROGRESS_CLAIM_STATUS_LABELS, PROGRESS_CLAIM_STATUS_VARIANTS } from '../types';
import type { ProgressClaim } from '../types';
import { Input } from '@/components/ui';

interface ClaimWorkflowPanelProps {
  claim: ProgressClaim;
  userRole: 'qs' | 'pm' | 'viewer';
  onActionComplete?: () => void;
}

export function ClaimWorkflowPanel({ claim, userRole, onActionComplete }: ClaimWorkflowPanelProps) {
  const qsVerify = useQSVerifyProgressClaim(claim.id);
  const pmApprove = usePMApproveProgressClaim(claim.id);

  const showQSForm = userRole === 'qs' && claim.status === 'submitted';
  const showPMForm = userRole === 'pm' && claim.status === 'qs_verified';

  return (
    <Card>
      <CardHeader>
        <div className="flex items-center justify-between">
          <CardTitle>Approval Workflow</CardTitle>
          <Badge variant={PROGRESS_CLAIM_STATUS_VARIANTS[claim.status]}>
            {PROGRESS_CLAIM_STATUS_LABELS[claim.status]}
          </Badge>
        </div>
      </CardHeader>
      <CardContent className="space-y-4">
        {/* Workflow Steps */}
        <div className="space-y-3">
          <WorkflowStep
            step={1}
            title="Submission"
            status={claim.status === 'draft' ? 'pending' : 'completed'}
            completedAt={claim.createdAt}
          />
          <WorkflowStep
            step={2}
            title="QS Verification"
            status={
              claim.status === 'submitted'
                ? 'active'
                : claim.qsVerifiedAt
                  ? 'completed'
                  : 'pending'
            }
            completedAt={claim.qsVerifiedAt}
            completedBy={claim.qsVerifiedBy}
            notes={claim.qsNotes}
          />
          <WorkflowStep
            step={3}
            title="PM Approval"
            status={
              claim.status === 'qs_verified'
                ? 'active'
                : claim.pmApprovedAt
                  ? 'completed'
                  : 'pending'
            }
            completedAt={claim.pmApprovedAt}
            completedBy={claim.pmApprovedBy}
            notes={claim.pmNotes}
          />
        </div>

        {/* QS Verification Form */}
        {showQSForm && (
          <QSVerificationForm
            onSubmit={(data) => {
              qsVerify.mutate(data, { onSuccess: () => onActionComplete?.() });
            }}
            isPending={qsVerify.isPending}
            isError={qsVerify.isError}
          />
        )}

        {/* PM Approval Form */}
        {showPMForm && (
          <PMApprovalForm
            onSubmit={(data) => {
              pmApprove.mutate(data, { onSuccess: () => onActionComplete?.() });
            }}
            isPending={pmApprove.isPending}
            isError={pmApprove.isError}
          />
        )}
      </CardContent>
    </Card>
  );
}

// ─── Sub-components ──────────────────────────────────────────────────────────

interface WorkflowStepProps {
  step: number;
  title: string;
  status: 'pending' | 'active' | 'completed';
  completedAt?: string | undefined;
  completedBy?: string | undefined;
  notes?: string | undefined;
}

function WorkflowStep({ step, title, status, completedAt, completedBy, notes }: WorkflowStepProps) {
  return (
    <div className="flex items-start gap-3">
      <div
        className={`flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-xs font-medium ${
          status === 'completed'
            ? 'bg-green-100 text-green-700'
            : status === 'active'
              ? 'bg-blue-100 text-blue-700'
              : 'bg-secondary-100 text-secondary-500'
        }`}
      >
        {status === 'completed' ? '✓' : step}
      </div>
      <div className="flex-1">
        <p
          className={`text-sm font-medium ${
            status === 'completed'
              ? 'text-green-700'
              : status === 'active'
                ? 'text-blue-700'
                : 'text-secondary-500'
          }`}
        >
          {title}
        </p>
        {completedAt && (
          <p className="text-xs text-secondary-500">
            {completedBy ? `By: ${completedBy} | ` : ''}
            {formatLocaleDateTime(completedAt)}
          </p>
        )}
        {notes && (
          <p className="mt-1 text-xs text-secondary-600 italic">{notes}</p>
        )}
      </div>
    </div>
  );
}

interface QSVerificationFormProps {
  onSubmit: (data: QSVerifyFormValues) => void;
  isPending: boolean;
  isError: boolean;
}

function QSVerificationForm({ onSubmit, isPending, isError }: QSVerificationFormProps) {
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<QSVerifyFormValues>({
    resolver: zodResolver(qsVerifySchema),
    defaultValues: {
      measuredVolume: 0,
      calculatedValue: 0,
      notes: '',
    },
  });

  return (
    <div className="rounded-md border border-blue-200 bg-blue-50 p-4 space-y-3">
      <h5 className="text-sm font-medium text-blue-800">QS Verification</h5>
      <form onSubmit={handleSubmit(onSubmit)} className="space-y-3" noValidate>
        <div className="grid grid-cols-2 gap-3">
          <div>
            <label className="mb-1 block text-xs font-medium text-secondary-700">
              Measured Volume *
            </label>
            <Input
              type="number"
              step="0.01"
              {...register('measuredVolume', { valueAsNumber: true })}
              placeholder="0.00"
            />
            {errors.measuredVolume && (
              <p className="mt-1 text-xs text-red-600">{errors.measuredVolume.message}</p>
            )}
          </div>
          <div>
            <label className="mb-1 block text-xs font-medium text-secondary-700">
              Calculated Value *
            </label>
            <Input
              type="number"
              step="0.01"
              {...register('calculatedValue', { valueAsNumber: true })}
              placeholder="0.00"
            />
            {errors.calculatedValue && (
              <p className="mt-1 text-xs text-red-600">{errors.calculatedValue.message}</p>
            )}
          </div>
        </div>
        <div>
          <label className="mb-1 block text-xs font-medium text-secondary-700">
            Notes
          </label>
          <textarea
            {...register('notes')}
            placeholder="Verification notes (optional)"
            className="block w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500"
            rows={2}
          />
          {errors.notes && (
            <p className="mt-1 text-xs text-red-600">{errors.notes.message}</p>
          )}
        </div>
        <div className="flex justify-end">
          <Button type="submit" size="sm" isLoading={isPending}>
            Verify Claim
          </Button>
        </div>
        {isError && (
          <p className="text-xs text-red-600">Verification failed. Please try again.</p>
        )}
      </form>
    </div>
  );
}

interface PMApprovalFormProps {
  onSubmit: (data: PMApproveFormValues) => void;
  isPending: boolean;
  isError: boolean;
}

function PMApprovalForm({ onSubmit, isPending, isError }: PMApprovalFormProps) {
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<PMApproveFormValues>({
    resolver: zodResolver(pmApproveSchema),
    defaultValues: {
      notes: '',
    },
  });

  return (
    <div className="rounded-md border border-green-200 bg-green-50 p-4 space-y-3">
      <h5 className="text-sm font-medium text-green-800">PM Approval</h5>
      <form onSubmit={handleSubmit(onSubmit)} className="space-y-3" noValidate>
        <div>
          <label className="mb-1 block text-xs font-medium text-secondary-700">
            Approval Notes
          </label>
          <textarea
            {...register('notes')}
            placeholder="Approval notes (optional)"
            className="block w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500"
            rows={2}
          />
          {errors.notes && (
            <p className="mt-1 text-xs text-red-600">{errors.notes.message}</p>
          )}
        </div>
        <div className="flex justify-end">
          <Button type="submit" size="sm" isLoading={isPending}>
            Approve Claim
          </Button>
        </div>
        {isError && (
          <p className="text-xs text-red-600">Approval failed. Please try again.</p>
        )}
      </form>
    </div>
  );
}
