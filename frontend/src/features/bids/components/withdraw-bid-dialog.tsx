import { Modal, Button } from '@/components/ui';

interface WithdrawBidDialogProps {
  isOpen: boolean;
  onClose: () => void;
  onConfirm: () => void;
  isLoading: boolean;
  rfqTitle: string;
}

export function WithdrawBidDialog({
  isOpen,
  onClose,
  onConfirm,
  isLoading,
  rfqTitle,
}: WithdrawBidDialogProps) {
  return (
    <Modal isOpen={isOpen} onClose={onClose} title="Withdraw Bid" size="sm">
      <div className="space-y-4">
        <div className="flex items-start gap-3">
          <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-amber-100">
            <svg
              className="h-5 w-5 text-amber-600"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              aria-hidden="true"
            >
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth={2}
                d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4c-.77-.833-1.964-.833-2.732 0L4.082 16.5c-.77.833.192 2.5 1.732 2.5z"
              />
            </svg>
          </div>
          <div>
            <p className="text-sm text-secondary-700">
              Are you sure you want to withdraw your bid for{' '}
              <span className="font-medium text-secondary-900">{rfqTitle}</span>?
            </p>
            <p className="mt-2 text-xs text-secondary-500">
              You can resubmit a new bid before the submission deadline.
              The withdrawal will be recorded as a separate revision for audit purposes.
            </p>
          </div>
        </div>

        <div className="flex justify-end gap-3 pt-2">
          <Button type="button" variant="outline" onClick={onClose} disabled={isLoading}>
            Cancel
          </Button>
          <Button type="button" variant="danger" onClick={onConfirm} isLoading={isLoading}>
            Withdraw Bid
          </Button>
        </div>
      </div>
    </Modal>
  );
}
