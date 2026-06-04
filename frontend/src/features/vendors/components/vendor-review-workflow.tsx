import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Badge, Input, Select, Modal } from '@/components/ui';
import { useReviewDocument, useReviewBankAccount } from '../hooks/use-vendors';
import {
  reviewDocumentSchema,
  reviewBankAccountSchema,
  type ReviewDocumentFormValues,
  type ReviewBankAccountFormValues,
} from '../schemas/vendor-schema';
import type { VendorDocument, VendorBankAccount, DocumentVerificationStatus, BankVerificationStatus } from '../types';

interface VendorReviewWorkflowProps {
  vendorId: string;
  documents: VendorDocument[];
  bankAccounts: VendorBankAccount[];
}

const docStatusVariant: Record<DocumentVerificationStatus, 'default' | 'success' | 'danger'> = {
  pending: 'default',
  verified: 'success',
  rejected: 'danger',
};

const bankStatusVariant: Record<BankVerificationStatus, 'default' | 'success' | 'danger'> = {
  pending: 'default',
  verified: 'success',
  rejected: 'danger',
};

export function VendorReviewWorkflow({ vendorId, documents, bankAccounts }: VendorReviewWorkflowProps) {
  const [reviewingDocument, setReviewingDocument] = useState<VendorDocument | undefined>(undefined);
  const [reviewingBankAccount, setReviewingBankAccount] = useState<VendorBankAccount | undefined>(undefined);

  return (
    <div className="space-y-6">
      {/* Documents Section */}
      <div>
        <h3 className="mb-3 text-lg font-medium text-secondary-900">Documents</h3>
        {documents.length === 0 ? (
          <p className="text-sm text-secondary-500">No documents uploaded.</p>
        ) : (
          <div className="space-y-2">
            {documents.map((doc) => (
              <div
                key={doc.id}
                className="flex items-center justify-between rounded-md border border-secondary-200 px-4 py-3"
              >
                <div className="flex-1">
                  <p className="text-sm font-medium text-secondary-900">{doc.documentType}</p>
                  <p className="text-xs text-secondary-500">
                    {doc.issueDate && `Issued: ${doc.issueDate}`}
                    {doc.expiryDate && ` · Expires: ${doc.expiryDate}`}
                  </p>
                  {doc.rejectionReason && (
                    <p className="mt-1 text-xs text-red-600">Reason: {doc.rejectionReason}</p>
                  )}
                </div>
                <div className="flex items-center gap-2">
                  <Badge variant={docStatusVariant[doc.verificationStatus]}>
                    {doc.verificationStatus}
                  </Badge>
                  {doc.verificationStatus === 'pending' && (
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => setReviewingDocument(doc)}
                    >
                      Review
                    </Button>
                  )}
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Bank Accounts Section */}
      <div>
        <h3 className="mb-3 text-lg font-medium text-secondary-900">Bank Accounts</h3>
        {bankAccounts.length === 0 ? (
          <p className="text-sm text-secondary-500">No bank accounts added.</p>
        ) : (
          <div className="space-y-2">
            {bankAccounts.map((account) => (
              <div
                key={account.id}
                className="flex items-center justify-between rounded-md border border-secondary-200 px-4 py-3"
              >
                <div className="flex-1">
                  <p className="text-sm font-medium text-secondary-900">
                    {account.bankName} — {account.holderName}
                  </p>
                  <p className="text-xs text-secondary-500">
                    Account: {account.accountNumber} · {account.currency}
                    {account.branch && ` · ${account.branch}`}
                  </p>
                  {account.rejectionReason && (
                    <p className="mt-1 text-xs text-red-600">Reason: {account.rejectionReason}</p>
                  )}
                </div>
                <div className="flex items-center gap-2">
                  <Badge variant={bankStatusVariant[account.verificationStatus]}>
                    {account.verificationStatus}
                  </Badge>
                  {account.verificationStatus === 'pending' && (
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => setReviewingBankAccount(account)}
                    >
                      Review
                    </Button>
                  )}
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Document Review Modal */}
      {reviewingDocument && (
        <DocumentReviewModal
          vendorId={vendorId}
          document={reviewingDocument}
          onClose={() => setReviewingDocument(undefined)}
        />
      )}

      {/* Bank Account Review Modal */}
      {reviewingBankAccount && (
        <BankAccountReviewModal
          vendorId={vendorId}
          bankAccount={reviewingBankAccount}
          onClose={() => setReviewingBankAccount(undefined)}
        />
      )}
    </div>
  );
}

interface DocumentReviewModalProps {
  vendorId: string;
  document: VendorDocument;
  onClose: () => void;
}

function DocumentReviewModal({ vendorId, document, onClose }: DocumentReviewModalProps) {
  const reviewMutation = useReviewDocument(vendorId, document.id);

  const {
    register,
    handleSubmit,
    watch,
    formState: { errors },
  } = useForm<ReviewDocumentFormValues>({
    resolver: zodResolver(reviewDocumentSchema),
    defaultValues: {
      rejectionReason: '',
    },
  });

  const selectedStatus = watch('verificationStatus');

  const onSubmit = (data: ReviewDocumentFormValues) => {
    reviewMutation.mutate(
      {
        verificationStatus: data.verificationStatus,
        rejectionReason: data.rejectionReason ?? undefined,
      },
      { onSuccess: () => onClose() },
    );
  };

  return (
    <Modal isOpen onClose={onClose} title={`Review Document: ${document.documentType}`} size="md">
      <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
        <div>
          <p className="text-sm text-secondary-600">
            {document.issueDate && <span>Issue Date: {document.issueDate}</span>}
            {document.expiryDate && <span> · Expiry Date: {document.expiryDate}</span>}
          </p>
        </div>

        <Select
          label="Decision"
          options={[
            { value: 'verified', label: 'Approve (Verified)' },
            { value: 'rejected', label: 'Reject' },
          ]}
          error={errors.verificationStatus?.message}
          {...register('verificationStatus')}
        />

        {selectedStatus === 'rejected' && (
          <Input
            label="Rejection Reason"
            placeholder="Provide reason for rejection (min 10 characters)"
            error={errors.rejectionReason?.message}
            {...register('rejectionReason')}
          />
        )}

        <div className="flex justify-end gap-2 pt-2">
          <Button type="button" variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" disabled={reviewMutation.isPending}>
            {reviewMutation.isPending ? 'Submitting...' : 'Submit Review'}
          </Button>
        </div>
      </form>
    </Modal>
  );
}

interface BankAccountReviewModalProps {
  vendorId: string;
  bankAccount: VendorBankAccount;
  onClose: () => void;
}

function BankAccountReviewModal({ vendorId, bankAccount, onClose }: BankAccountReviewModalProps) {
  const reviewMutation = useReviewBankAccount(vendorId, bankAccount.id);

  const {
    register,
    handleSubmit,
    watch,
    formState: { errors },
  } = useForm<ReviewBankAccountFormValues>({
    resolver: zodResolver(reviewBankAccountSchema),
    defaultValues: {
      rejectionReason: '',
    },
  });

  const selectedStatus = watch('verificationStatus');

  const onSubmit = (data: ReviewBankAccountFormValues) => {
    reviewMutation.mutate(
      {
        verificationStatus: data.verificationStatus,
        rejectionReason: data.rejectionReason ?? undefined,
      },
      { onSuccess: () => onClose() },
    );
  };

  return (
    <Modal isOpen onClose={onClose} title={`Review Bank Account: ${bankAccount.bankName}`} size="md">
      <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
        <div className="rounded-md bg-secondary-50 p-3">
          <p className="text-sm text-secondary-700">
            <strong>Bank:</strong> {bankAccount.bankName}
          </p>
          <p className="text-sm text-secondary-700">
            <strong>Holder:</strong> {bankAccount.holderName}
          </p>
          <p className="text-sm text-secondary-700">
            <strong>Account:</strong> {bankAccount.accountNumber}
          </p>
          <p className="text-sm text-secondary-700">
            <strong>Currency:</strong> {bankAccount.currency}
            {bankAccount.branch && <span> · <strong>Branch:</strong> {bankAccount.branch}</span>}
          </p>
        </div>

        <Select
          label="Decision"
          options={[
            { value: 'verified', label: 'Approve (Verified)' },
            { value: 'rejected', label: 'Reject' },
          ]}
          error={errors.verificationStatus?.message}
          {...register('verificationStatus')}
        />

        {selectedStatus === 'rejected' && (
          <Input
            label="Rejection Reason"
            placeholder="Provide reason for rejection (min 10 characters)"
            error={errors.rejectionReason?.message}
            {...register('rejectionReason')}
          />
        )}

        <div className="flex justify-end gap-2 pt-2">
          <Button type="button" variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" disabled={reviewMutation.isPending}>
            {reviewMutation.isPending ? 'Submitting...' : 'Submit Review'}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
