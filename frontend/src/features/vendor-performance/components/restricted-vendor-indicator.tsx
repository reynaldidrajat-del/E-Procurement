import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Badge, Modal } from '@/components/ui';
import {
  restrictedVendorOverrideSchema,
  type RestrictedVendorOverrideFormValues,
} from '../schemas/performance-schema';
import { useRequestRestrictedVendorOverride, useVendorPerformance } from '../hooks/use-performance';

interface RestrictedVendorIndicatorProps {
  vendorId: string;
  vendorName: string;
  rfqId: string;
  onOverrideApproved?: () => void;
}

/**
 * Displays a restricted vendor indicator and provides override approval flow (Req 16.8).
 * When a vendor is restricted due to low performance, this component shows a visual
 * warning and allows Procurement Manager to request override approval.
 */
export function RestrictedVendorIndicator({
  vendorId,
  vendorName,
  rfqId,
  onOverrideApproved,
}: RestrictedVendorIndicatorProps) {
  const [showOverrideModal, setShowOverrideModal] = useState(false);
  const { data: summary } = useVendorPerformance(vendorId);

  if (!summary?.isRestricted) {
    return null;
  }

  return (
    <>
      {/* Restricted Badge Indicator */}
      <div className="inline-flex items-center gap-2">
        <Badge variant="danger">
          <span className="flex items-center gap-1">
            <svg className="h-3 w-3" fill="none" viewBox="0 0 24 24" strokeWidth={2} stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" d="M18.364 18.364A9 9 0 0 0 5.636 5.636m12.728 12.728A9 9 0 0 1 5.636 5.636m12.728 12.728L5.636 5.636" />
            </svg>
            Restricted
          </span>
        </Badge>
        <button
          type="button"
          onClick={() => setShowOverrideModal(true)}
          className="text-xs text-primary-600 underline hover:text-primary-800"
        >
          Request Override
        </button>
      </div>

      {/* Restriction Details Tooltip */}
      <div className="mt-1 rounded border border-red-200 bg-red-50 px-2 py-1">
        <p className="text-xs text-red-700">
          Performance score ({summary.cumulativeScore?.toFixed(2) ?? 'N/A'}) is below threshold ({summary.restrictionThreshold.toFixed(2)}).
          Procurement Manager override required.
        </p>
      </div>

      {/* Override Approval Modal */}
      <Modal
        isOpen={showOverrideModal}
        onClose={() => setShowOverrideModal(false)}
        title="Override Restricted Vendor"
      >
        <OverrideApprovalForm
          vendorId={vendorId}
          vendorName={vendorName}
          rfqId={rfqId}
          cumulativeScore={summary.cumulativeScore}
          threshold={summary.restrictionThreshold}
          onSuccess={() => {
            setShowOverrideModal(false);
            onOverrideApproved?.();
          }}
          onCancel={() => setShowOverrideModal(false)}
        />
      </Modal>
    </>
  );
}

// --- Override Approval Form ---

interface OverrideApprovalFormProps {
  vendorId: string;
  vendorName: string;
  rfqId: string;
  cumulativeScore: number | null;
  threshold: number;
  onSuccess: () => void;
  onCancel: () => void;
}

function OverrideApprovalForm({
  vendorId,
  vendorName,
  rfqId,
  cumulativeScore,
  threshold,
  onSuccess,
  onCancel,
}: OverrideApprovalFormProps) {
  const requestOverride = useRequestRestrictedVendorOverride();

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<RestrictedVendorOverrideFormValues>({
    resolver: zodResolver(restrictedVendorOverrideSchema),
    defaultValues: {
      vendorId,
      justification: '',
    },
  });

  const onSubmit = (data: RestrictedVendorOverrideFormValues) => {
    requestOverride.mutate(
      {
        vendorId: data.vendorId,
        rfqId,
        justification: data.justification,
      },
      { onSuccess },
    );
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
      {/* Warning */}
      <div className="rounded-lg border border-amber-200 bg-amber-50 p-3">
        <div className="flex items-start gap-2">
          <svg className="mt-0.5 h-5 w-5 flex-shrink-0 text-amber-600" fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="currentColor">
            <path strokeLinecap="round" strokeLinejoin="round" d="M12 9v3.75m-9.303 3.376c-.866 1.5.217 3.374 1.948 3.374h14.71c1.73 0 2.813-1.874 1.948-3.374L13.949 3.378c-.866-1.5-3.032-1.5-3.898 0L2.697 16.126ZM12 15.75h.007v.008H12v-.008Z" />
          </svg>
          <div>
            <p className="text-sm font-medium text-amber-800">
              Vendor &ldquo;{vendorName}&rdquo; is restricted
            </p>
            <p className="text-xs text-amber-700 mt-1">
              Cumulative performance score: <strong>{cumulativeScore?.toFixed(2) ?? 'N/A'}</strong> (threshold: {threshold.toFixed(2)})
            </p>
            <p className="text-xs text-amber-700 mt-1">
              Including this vendor in the RFQ requires Procurement Manager approval.
            </p>
          </div>
        </div>
      </div>

      {requestOverride.error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          Failed to submit override request. Please try again.
        </div>
      )}

      <input type="hidden" {...register('vendorId')} />

      {/* Justification */}
      <div>
        <label className="block text-sm font-medium text-secondary-700 mb-1">
          Justification for Override <span className="text-red-500">*</span>
        </label>
        <textarea
          className="w-full rounded-md border border-secondary-200 px-3 py-2 text-sm text-secondary-700 placeholder:text-secondary-400 focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
          rows={4}
          maxLength={1000}
          placeholder="Explain why this restricted vendor should be included in the RFQ (minimum 10 characters)..."
          {...register('justification')}
        />
        {errors.justification && (
          <p className="mt-1 text-xs text-red-600">{errors.justification.message}</p>
        )}
      </div>

      {/* Actions */}
      <div className="flex justify-end gap-3 pt-2 border-t border-secondary-200">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button
          type="submit"
          isLoading={requestOverride.isPending}
        >
          Submit Override Request
        </Button>
      </div>
    </form>
  );
}
