import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Badge, Modal } from '@/components/ui';
import {
  DocumentSection,
  PageHeader,
  WorkflowStageBar,
} from '@/components/shared/operational-layout';
import {
  canEditDocument,
  formatLocaleDate,
  getDocumentStatusLabel,
  getDocumentStatusVariant,
} from '@/lib/utils';
import {
  usePurchaseRequest,
  usePRLineItems,
  useSubmitPR,
  useApprovePR,
  useRejectPR,
} from '../hooks/use-purchase-requests';
import { useBudgetSummary } from '@/features/projects/hooks/use-budgets';
import { LineItemForm } from '../components/line-item-form';
import { FileAttachments } from '../components/file-attachments';
import { BudgetIndicator } from '../components/budget-indicator';
import { PlanLinkageWarning } from '../components/plan-linkage-warning';
import { rejectPRSchema, type RejectPRFormValues } from '../schemas/purchase-request-schema';
import type { SubmitResult } from '../types';

interface PRDetailPageProps {
  prId: string;
  onBack: () => void;
}

const prWorkflowStages = [
  { label: 'Draft', value: 'draft' },
  { label: 'Submitted', value: 'submitted' },
  { label: 'Partially Approved', value: 'partially_approved' },
  { label: 'Budget Check', value: 'budget_checked' },
  { label: 'Approved', value: 'approved' },
  { label: 'RFQ', value: 'rfq' },
  { label: 'PO', value: 'po' },
];

export function PRDetailPage({ prId, onBack }: PRDetailPageProps) {
  const [showRejectModal, setShowRejectModal] = useState(false);
  const [submitResult, setSubmitResult] = useState<SubmitResult | undefined>(undefined);

  const { data: pr, isLoading: prLoading } = usePurchaseRequest(prId);
  const { data: lineItems, isLoading: itemsLoading } = usePRLineItems(prId);
  const { data: budgetSummary } = useBudgetSummary(pr?.projectId ?? '');

  const submitPR = useSubmitPR(prId);
  const approvePR = useApprovePR(prId);
  const rejectPR = useRejectPR(prId);

  const {
    register,
    handleSubmit: handleRejectSubmit,
    formState: { errors: rejectErrors },
    reset: resetRejectForm,
  } = useForm<RejectPRFormValues>({
    resolver: zodResolver(rejectPRSchema),
    defaultValues: { remarks: '' },
  });

  const isEditable = canEditDocument(pr?.status);
  const boqLines = pr?.boqLines ?? [];
  const addendumLines = pr?.addendumLines ?? [];
  const canSubmit = isEditable && ((lineItems?.length ?? 0) >= 1 || boqLines.length > 0 || addendumLines.length > 0);
  const canApprove =
    pr?.status === 'submitted' ||
    pr?.status === 'partially_approved' ||
    pr?.status === 'budget_checked';

  const budgetLine = budgetSummary?.lines.find(
    (line) => line.wbsId === pr?.wbsId && line.costCodeId === pr?.costCodeId,
  );

  const handleSubmitPR = () => {
    submitPR.mutate(undefined, {
      onSuccess: (result) => {
        setSubmitResult(result);
      },
      onError: (error) => {
        const axiosError = error as { response?: { data?: { data?: SubmitResult } } };
        if (axiosError.response?.data?.data) {
          setSubmitResult(axiosError.response.data.data);
        }
      },
    });
  };

  const handleApprovePR = () => {
    approvePR.mutate();
  };

  const onRejectSubmit = (data: RejectPRFormValues) => {
    rejectPR.mutate(
      { remarks: data.remarks },
      {
        onSuccess: () => {
          setShowRejectModal(false);
          resetRejectForm();
        },
      },
    );
  };

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0,
    }).format(value);
  };

  if (prLoading) {
    return (
      <div className="flex justify-center py-12">
        <div className="h-8 w-8 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
      </div>
    );
  }

  if (!pr) {
    return (
      <div className="py-12 text-center">
        <p className="text-secondary-600">Purchase request not found.</p>
        <Button variant="outline" className="mt-4" onClick={onBack}>
          Back to List
        </Button>
      </div>
    );
  }

  return (
    <div className="w-full">
      <PageHeader
        eyebrow="Purchase / Goods Order / Purchase Requests"
        title={`${pr.prNumber} - ${pr.title}`}
        description="Review the request header, add product lines, attach evidence, and request approval before sourcing."
        meta={
          <>
            <Badge variant={getDocumentStatusVariant(pr.status)}>
              {getDocumentStatusLabel(pr.status)}
            </Badge>
            <span className="text-sm text-secondary-600">
              Created {formatLocaleDate(pr.createdAt)}
            </span>
            {pr.requiredDate && (
              <span className="text-sm text-secondary-600">
                Required by {formatLocaleDate(pr.requiredDate)}
              </span>
            )}
          </>
        }
        actions={
          <>
            <Button variant="ghost" onClick={onBack}>
              Back to List
            </Button>
            {canSubmit && (
              <Button
                onClick={handleSubmitPR}
                isLoading={submitPR.isPending}
                className="bg-amber-500 text-slate-950 hover:bg-amber-400 focus:ring-amber-500"
              >
                Request for Approval
              </Button>
            )}
            {canApprove && (
              <>
                <Button onClick={handleApprovePR} isLoading={approvePR.isPending}>
                  Approve
                </Button>
                <Button variant="outline" onClick={() => setShowRejectModal(true)}>
                  Reject
                </Button>
              </>
            )}
          </>
        }
      />

      <div className="mb-6">
        <WorkflowStageBar current={pr.status} stages={prWorkflowStages} />
      </div>

      {submitResult && (
        <div className="mb-6 space-y-3">
          {submitResult.budget_check_passed ? (
            <div className="rounded-md border border-green-200 bg-green-50 p-4">
              <p className="text-sm font-medium text-green-800">PR submitted successfully</p>
              {submitResult.approval_routed && (
                <p className="mt-1 text-xs text-green-600">Routed for approval workflow.</p>
              )}
            </div>
          ) : (
            <div className="rounded-md border border-red-200 bg-red-50 p-4">
              <p className="text-sm font-medium text-red-800">
                Submission blocked - insufficient budget
              </p>
              {submitResult.budget_shortfall !== undefined && submitResult.budget_shortfall > 0 && (
                <p className="mt-1 text-sm text-red-700">
                  Shortfall: {formatCurrency(submitResult.budget_shortfall)}
                </p>
              )}
            </div>
          )}

          {submitResult.plan_linkage_warning && (
            <PlanLinkageWarning
              isLinked={submitResult.procurement_plan_linked}
              warningMessage={submitResult.plan_linkage_warning}
            />
          )}
        </div>
      )}

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
        <div className="space-y-6 lg:col-span-2">
          <DocumentSection
            title="Request Header"
            description="Document context used for budget control, approval, RFQ, and PO generation."
          >
            <dl className="grid grid-cols-2 gap-x-4 gap-y-2 text-sm">
              <dt className="text-secondary-600">Priority</dt>
              <dd className="font-medium capitalize">{pr.priority}</dd>
              <dt className="text-secondary-600">Estimated Value</dt>
              <dd className="font-medium">{formatCurrency(pr.estimatedValue)}</dd>
              {pr.description && (
                <>
                  <dt className="text-secondary-600">Description</dt>
                  <dd>{pr.description}</dd>
                </>
              )}
            </dl>
          </DocumentSection>

          {boqLines.length > 0 && (
            <DocumentSection
              title="BOQ Selections"
              description="BOQ quantities linked to this PR and included in budget validation."
            >
              <div className="overflow-x-auto">
                <table className="min-w-full divide-y divide-secondary-200 text-sm">
                  <thead>
                    <tr className="text-left text-xs font-semibold uppercase text-secondary-500">
                      <th className="px-3 py-2">BOQ Line</th>
                      <th className="px-3 py-2 text-right">Qty</th>
                      <th className="px-3 py-2 text-right">Unit Price</th>
                      <th className="px-3 py-2 text-right">Total</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-secondary-100">
                    {boqLines.map((line) => (
                      <tr key={line.id}>
                        <td className="px-3 py-2 font-mono text-xs">{line.boqLineId}</td>
                        <td className="px-3 py-2 text-right">{line.quantity}</td>
                        <td className="px-3 py-2 text-right">{formatCurrency(line.unitPrice)}</td>
                        <td className="px-3 py-2 text-right font-medium">{formatCurrency(line.total)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </DocumentSection>
          )}

          {addendumLines.length > 0 && (
            <DocumentSection
              title="PR Addendum"
              description="Additions and reductions entered during PR creation."
            >
              <div className="space-y-3">
                {addendumLines.map((line) => (
                  <div key={line.id} className="rounded-md border border-secondary-200 p-3 text-sm">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div className="font-medium text-secondary-900">{line.itemDescription}</div>
                      <Badge variant={line.type === 'addition' ? 'success' : 'warning'}>
                        {line.type}
                      </Badge>
                    </div>
                    <div className="mt-2 grid grid-cols-2 gap-2 text-secondary-600 lg:grid-cols-4">
                      <div>Qty: {line.adjustedQuantity}</div>
                      <div>Unit: {formatCurrency(line.adjustedUnitPrice)}</div>
                      <div className="font-medium text-secondary-900">
                        Impact: {formatCurrency(line.adjustedValue)}
                      </div>
                      <div className="truncate">Reason: {line.reason}</div>
                    </div>
                  </div>
                ))}
              </div>
            </DocumentSection>
          )}

          <DocumentSection
            title="Product Lines"
            description="Use Add a Line to enter products or services before requesting approval."
          >
            {itemsLoading ? (
              <div className="flex justify-center py-4">
                <div className="h-5 w-5 animate-spin rounded-full border-2 border-primary-600 border-t-transparent" />
              </div>
            ) : (
              <LineItemForm
                prId={prId}
                existingItems={lineItems ?? []}
                isEditable={isEditable}
              />
            )}
          </DocumentSection>

          <DocumentSection
            title="Attachments"
            description="Attach supporting documents, drawings, quotations, or budget evidence."
          >
            <FileAttachments prId={prId} isEditable={isEditable} />
          </DocumentSection>
        </div>

        <div className="space-y-4">
          {budgetLine && (
            <BudgetIndicator
              approvedBudget={budgetLine.approvedBudget}
              committedCost={budgetLine.committedCost}
              availableBudget={budgetLine.availableBudget}
              estimatedValue={pr.estimatedValue}
            />
          )}

          {submitResult && (
            <PlanLinkageWarning
              isLinked={submitResult.procurement_plan_linked}
              warningMessage={submitResult.plan_linkage_warning}
            />
          )}
        </div>
      </div>

      <Modal
        isOpen={showRejectModal}
        onClose={() => setShowRejectModal(false)}
        title="Reject Purchase Request"
        size="md"
      >
        <form onSubmit={handleRejectSubmit(onRejectSubmit)} className="space-y-4" noValidate>
          <p className="text-sm text-secondary-600">
            Please provide rejection remarks. The PR will be marked as rejected.
          </p>

          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Rejection Remarks
            </label>
            <textarea
              className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
              rows={4}
              placeholder="Enter rejection reason..."
              {...register('remarks')}
            />
            {rejectErrors.remarks && (
              <p className="mt-1 text-sm text-red-600">{rejectErrors.remarks.message}</p>
            )}
          </div>

          <div className="flex justify-end gap-3">
            <Button type="button" variant="outline" onClick={() => setShowRejectModal(false)}>
              Cancel
            </Button>
            <Button type="submit" isLoading={rejectPR.isPending}>
              Reject PR
            </Button>
          </div>
        </form>
      </Modal>
    </div>
  );
}
