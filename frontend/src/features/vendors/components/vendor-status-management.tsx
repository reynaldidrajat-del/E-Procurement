import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Badge, Input, Select, Modal } from '@/components/ui';
import { getApiErrorMessage } from '@/lib/api';
import { useUpdateVendorStatus } from '../hooks/use-vendors';
import {
  updateVendorStatusSchema,
  vendorStatusOptions,
  type UpdateVendorStatusFormValues,
} from '../schemas/vendor-schema';
import type { VendorStatus } from '../types';

interface VendorStatusManagementProps {
  vendorId: string;
  currentStatus: VendorStatus;
}

const statusVariant: Record<VendorStatus, 'default' | 'success' | 'warning' | 'danger' | 'info'> = {
  draft: 'default',
  submitted: 'info',
  under_review: 'warning',
  registered: 'success',
  qualified: 'success',
  preferred: 'success',
  restricted: 'warning',
  suspended: 'danger',
  blacklisted: 'danger',
};

const statusLabel: Record<VendorStatus, string> = {
  draft: 'Draft',
  submitted: 'Submitted',
  under_review: 'Under Review',
  registered: 'Registered',
  qualified: 'Qualified',
  preferred: 'Preferred',
  restricted: 'Restricted',
  suspended: 'Suspended',
  blacklisted: 'Blacklisted',
};

const statusActionLabel: Record<VendorStatus, string> = {
  draft: 'Move to Draft',
  submitted: 'Submit for Review',
  under_review: 'Start Review',
  registered: 'Approve Vendor',
  qualified: 'Mark Qualified',
  preferred: 'Mark Preferred',
  restricted: 'Restrict Vendor',
  suspended: 'Suspend Vendor',
  blacklisted: 'Blacklist Vendor',
};

const statusGuidance: Record<VendorStatus, string> = {
  draft: 'Vendor has not submitted registration yet.',
  submitted: 'Start review first, then verify documents and bank accounts before approving the vendor.',
  under_review: 'Approve Vendor moves this supplier to Registered and makes the approval outcome clear.',
  registered: 'Registered vendors can be qualified, restricted, or suspended based on procurement review.',
  qualified: 'Qualified vendors can be promoted to Preferred or moved into a risk status.',
  preferred: 'Preferred vendors can be restricted or suspended if risk conditions change.',
  restricted: 'Restricted vendors can be restored or escalated based on the review result.',
  suspended: 'Suspended vendors can be restored or blacklisted.',
  blacklisted: 'No further status transitions are available.',
};

/** Allowed transitions from each status */
const allowedTransitions: Record<VendorStatus, VendorStatus[]> = {
  draft: ['submitted'],
  submitted: ['under_review'],
  under_review: ['registered', 'restricted'],
  registered: ['qualified', 'restricted', 'suspended'],
  qualified: ['preferred', 'restricted', 'suspended'],
  preferred: ['restricted', 'suspended'],
  restricted: ['registered', 'qualified', 'suspended', 'blacklisted'],
  suspended: ['registered', 'blacklisted'],
  blacklisted: [],
};

/** Statuses that require a reason */
const requiresReason: VendorStatus[] = ['restricted', 'suspended', 'blacklisted'];

export function VendorStatusManagement({ vendorId, currentStatus }: VendorStatusManagementProps) {
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [pendingStatus, setPendingStatus] = useState<VendorStatus | undefined>(undefined);
  const [errorMessage, setErrorMessage] = useState<string | undefined>(undefined);
  const updateStatusMutation = useUpdateVendorStatus(vendorId);

  const availableTransitions = allowedTransitions[currentStatus];

  const {
    register,
    handleSubmit,
    watch,
    reset,
    setValue,
    formState: { errors },
  } = useForm<UpdateVendorStatusFormValues>({
    resolver: zodResolver(updateVendorStatusSchema),
    defaultValues: {
      reason: '',
    },
  });

  const selectedStatus = watch('status') as VendorStatus | undefined;
  const showReason = selectedStatus && requiresReason.includes(selectedStatus);

  const onSubmit = (data: UpdateVendorStatusFormValues) => {
    setErrorMessage(undefined);
    updateStatusMutation.mutate(
      {
        status: data.status,
        reason: data.reason ?? undefined,
      },
      {
        onError: (error) => {
          setErrorMessage(getApiErrorMessage(error, 'Failed to update vendor status.'));
        },
        onSuccess: () => {
          setIsModalOpen(false);
          reset();
        },
      },
    );
  };

  const handleClose = () => {
    setIsModalOpen(false);
    reset();
  };

  const handleStatusAction = (status: VendorStatus) => {
    setErrorMessage(undefined);

    if (requiresReason.includes(status)) {
      setValue('status', status);
      setIsModalOpen(true);
      return;
    }

    setPendingStatus(status);
    updateStatusMutation.mutate(
      { status },
      {
        onError: (error) => {
          setErrorMessage(getApiErrorMessage(error, 'Failed to update vendor status.'));
        },
        onSettled: () => setPendingStatus(undefined),
      },
    );
  };

  const transitionOptions = availableTransitions.map((status) => {
    const option = vendorStatusOptions.find((opt) => opt.value === status);
    return { value: status, label: option?.label ?? status };
  });

  return (
    <div className="space-y-3">
      <div className="flex items-center gap-3">
        <span className="text-sm font-medium text-secondary-700">Current Status:</span>
        <Badge variant={statusVariant[currentStatus]} size="md">
          {statusLabel[currentStatus]}
        </Badge>
      </div>

      <p className="text-sm text-secondary-600">{statusGuidance[currentStatus]}</p>

      {availableTransitions.length > 0 ? (
        <div className="flex flex-wrap gap-2">
          {availableTransitions.map((status) => (
            <Button
              key={status}
              type="button"
              variant={status === 'registered' ? 'primary' : requiresReason.includes(status) ? 'danger' : 'outline'}
              size="sm"
              isLoading={pendingStatus === status}
              disabled={updateStatusMutation.isPending && pendingStatus !== status}
              onClick={() => handleStatusAction(status)}
            >
              {statusActionLabel[status]}
            </Button>
          ))}
          <Button type="button" variant="ghost" size="sm" onClick={() => setIsModalOpen(true)}>
            More Status Options
          </Button>
        </div>
      ) : (
        <p className="text-xs text-secondary-500">
          No further status transitions available.
        </p>
      )}

      {errorMessage && <p className="text-sm text-red-600">{errorMessage}</p>}

      <Modal isOpen={isModalOpen} onClose={handleClose} title="Change Vendor Status" size="md">
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
          <div className="rounded-md bg-secondary-50 p-3">
            <p className="text-sm text-secondary-700">
              Current status: <strong>{statusLabel[currentStatus]}</strong>
            </p>
          </div>

          <Select
            label="New Status"
            options={transitionOptions}
            placeholder="Select new status"
            error={errors.status?.message}
            {...register('status')}
          />

          {showReason && (
            <Input
              label="Reason"
              placeholder="Provide reason for status change"
              error={errors.reason?.message}
              {...register('reason')}
            />
          )}

          <div className="flex justify-end gap-2 pt-2">
            <Button type="button" variant="outline" onClick={handleClose}>
              Cancel
            </Button>
            <Button type="submit" disabled={updateStatusMutation.isPending}>
              {updateStatusMutation.isPending ? 'Updating...' : 'Update Status'}
            </Button>
          </div>
        </form>
      </Modal>
    </div>
  );
}
