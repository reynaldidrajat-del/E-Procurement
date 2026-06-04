import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Modal, Card, CardContent, CardHeader, CardTitle } from '@/components/ui';
import { useApprove, useReject, useRevise } from '../hooks/use-approval';
import { rejectSchema, reviseSchema, approveSchema } from '../schemas/approval-schema';
import type { RejectFormValues, ReviseFormValues, ApproveFormValues } from '../schemas/approval-schema';
import type { ApprovalRequest } from '../types';

interface ApprovalActionsProps {
  approval: ApprovalRequest;
  onActionComplete: () => void;
}

type ActionModal = 'approve' | 'reject' | 'revise' | null;

export function ApprovalActions({ approval, onActionComplete }: ApprovalActionsProps) {
  const [activeModal, setActiveModal] = useState<ActionModal>(null);

  const approveMutation = useApprove(approval.id);
  const rejectMutation = useReject(approval.id);
  const reviseMutation = useRevise(approval.id);

  const approveForm = useForm<ApproveFormValues>({
    resolver: zodResolver(approveSchema),
    defaultValues: { remarks: '' },
  });

  const rejectForm = useForm<RejectFormValues>({
    resolver: zodResolver(rejectSchema),
    defaultValues: { reason: '' },
  });

  const reviseForm = useForm<ReviseFormValues>({
    resolver: zodResolver(reviseSchema),
    defaultValues: { comments: '' },
  });

  const handleApprove = async (data: ApproveFormValues) => {
    await approveMutation.mutateAsync({
      remarks: data.remarks,
      delegateOf: data.delegateOf,
    });
    setActiveModal(null);
    approveForm.reset();
    onActionComplete();
  };

  const handleReject = async (data: RejectFormValues) => {
    await rejectMutation.mutateAsync({ reason: data.reason });
    setActiveModal(null);
    rejectForm.reset();
    onActionComplete();
  };

  const handleRevise = async (data: ReviseFormValues) => {
    await reviseMutation.mutateAsync({ comments: data.comments });
    setActiveModal(null);
    reviseForm.reset();
    onActionComplete();
  };

  const isPending = approval.status === 'submitted' || approval.status === 'in_review';

  if (!isPending) {
    return null;
  }

  return (
    <>
      <Card>
        <CardHeader>
          <CardTitle>Actions</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="flex gap-3">
            <Button
              variant="primary"
              onClick={() => setActiveModal('approve')}
              disabled={approveMutation.isPending}
            >
              Approve
            </Button>
            <Button
              variant="danger"
              onClick={() => setActiveModal('reject')}
              disabled={rejectMutation.isPending}
            >
              Reject
            </Button>
            <Button
              variant="ghost"
              onClick={() => setActiveModal('revise')}
              disabled={reviseMutation.isPending}
            >
              Request Revision
            </Button>
          </div>
        </CardContent>
      </Card>

      {/* Approve Modal */}
      <Modal
        isOpen={activeModal === 'approve'}
        onClose={() => setActiveModal(null)}
        title="Approve Request"
      >
        <form onSubmit={approveForm.handleSubmit(handleApprove)} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-secondary-700 mb-1">
              Remarks (optional)
            </label>
            <Input
              placeholder="Add optional remarks..."
              {...approveForm.register('remarks')}
            />
            {approveForm.formState.errors.remarks && (
              <p className="mt-1 text-sm text-red-600">
                {approveForm.formState.errors.remarks.message}
              </p>
            )}
          </div>
          <div className="flex justify-end gap-3">
            <Button variant="ghost" type="button" onClick={() => setActiveModal(null)}>
              Cancel
            </Button>
            <Button type="submit" disabled={approveMutation.isPending}>
              {approveMutation.isPending ? 'Approving...' : 'Confirm Approve'}
            </Button>
          </div>
        </form>
      </Modal>

      {/* Reject Modal */}
      <Modal
        isOpen={activeModal === 'reject'}
        onClose={() => setActiveModal(null)}
        title="Reject Request"
      >
        <form onSubmit={rejectForm.handleSubmit(handleReject)} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-secondary-700 mb-1">
              Reason <span className="text-red-500">*</span>
            </label>
            <textarea
              className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
              rows={4}
              placeholder="Provide reason for rejection (minimum 10 characters)..."
              {...rejectForm.register('reason')}
            />
            {rejectForm.formState.errors.reason && (
              <p className="mt-1 text-sm text-red-600">
                {rejectForm.formState.errors.reason.message}
              </p>
            )}
          </div>
          <div className="flex justify-end gap-3">
            <Button variant="ghost" type="button" onClick={() => setActiveModal(null)}>
              Cancel
            </Button>
            <Button variant="danger" type="submit" disabled={rejectMutation.isPending}>
              {rejectMutation.isPending ? 'Rejecting...' : 'Confirm Reject'}
            </Button>
          </div>
        </form>
      </Modal>

      {/* Revise Modal */}
      <Modal
        isOpen={activeModal === 'revise'}
        onClose={() => setActiveModal(null)}
        title="Request Revision"
      >
        <form onSubmit={reviseForm.handleSubmit(handleRevise)} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-secondary-700 mb-1">
              Comments (optional)
            </label>
            <textarea
              className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
              rows={4}
              placeholder="Add comments for the submitter..."
              {...reviseForm.register('comments')}
            />
            {reviseForm.formState.errors.comments && (
              <p className="mt-1 text-sm text-red-600">
                {reviseForm.formState.errors.comments.message}
              </p>
            )}
          </div>
          <div className="flex justify-end gap-3">
            <Button variant="ghost" type="button" onClick={() => setActiveModal(null)}>
              Cancel
            </Button>
            <Button type="submit" disabled={reviseMutation.isPending}>
              {reviseMutation.isPending ? 'Submitting...' : 'Request Revision'}
            </Button>
          </div>
        </form>
      </Modal>
    </>
  );
}
