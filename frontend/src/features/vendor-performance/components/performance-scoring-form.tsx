import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Badge } from '@/components/ui';
import {
  performanceReviewSchema,
  type PerformanceReviewFormValues,
} from '../schemas/performance-schema';
import { useSubmitPerformanceReview } from '../hooks/use-performance';
import {
  PERFORMANCE_DIMENSIONS,
  PERFORMANCE_DIMENSION_LABELS,
  PERFORMANCE_DIMENSION_DESCRIPTIONS,
  SCORE_LABELS,
} from '../types';

interface PerformanceScoringFormProps {
  vendorId: string;
  vendorName: string;
  poId?: string;
  contractId?: string;
  onSuccess: () => void;
  onCancel: () => void;
}

export function PerformanceScoringForm({
  vendorId,
  vendorName,
  poId,
  contractId,
  onSuccess,
  onCancel,
}: PerformanceScoringFormProps) {
  const submitReview = useSubmitPerformanceReview();

  const {
    register,
    handleSubmit,
    watch,
    setValue,
    formState: { errors },
  } = useForm<PerformanceReviewFormValues>({
    resolver: zodResolver(performanceReviewSchema),
    defaultValues: {
      vendorId,
      poId: poId ?? undefined,
      contractId: contractId ?? undefined,
      deliveryTimeliness: 3,
      qualityCompliance: 3,
      documentCompleteness: 3,
      communication: 3,
      hseCompliance: 3,
      claimDisputeHistory: 3,
      remarks: undefined,
    },
  });

  const scores = {
    deliveryTimeliness: watch('deliveryTimeliness'),
    qualityCompliance: watch('qualityCompliance'),
    documentCompleteness: watch('documentCompleteness'),
    communication: watch('communication'),
    hseCompliance: watch('hseCompliance'),
    claimDisputeHistory: watch('claimDisputeHistory'),
  };

  const scoreValues = Object.values(scores).map(Number);
  const overallScore = scoreValues.reduce((sum, s) => sum + s, 0) / scoreValues.length;
  const allScored = scoreValues.every((s) => s >= 1 && s <= 5);

  const dimensionFieldMap: Record<string, keyof PerformanceReviewFormValues> = {
    delivery_timeliness: 'deliveryTimeliness',
    quality_compliance: 'qualityCompliance',
    document_completeness: 'documentCompleteness',
    communication: 'communication',
    hse_compliance: 'hseCompliance',
    claim_dispute_history: 'claimDisputeHistory',
  };

  const onSubmit = (data: PerformanceReviewFormValues) => {
    submitReview.mutate(
      {
        vendorId: data.vendorId,
        poId: data.poId,
        contractId: data.contractId,
        deliveryTimeliness: data.deliveryTimeliness,
        qualityCompliance: data.qualityCompliance,
        documentCompleteness: data.documentCompleteness,
        communication: data.communication,
        hseCompliance: data.hseCompliance,
        claimDisputeHistory: data.claimDisputeHistory,
        remarks: data.remarks,
      },
      { onSuccess },
    );
  };

  function getScoreColor(score: number): string {
    if (score >= 4) return 'text-green-600';
    if (score >= 3) return 'text-yellow-600';
    if (score >= 2) return 'text-orange-600';
    return 'text-red-600';
  }

  function getScoreBgColor(score: number): string {
    if (score >= 4) return 'bg-green-100 border-green-300';
    if (score >= 3) return 'bg-yellow-100 border-yellow-300';
    if (score >= 2) return 'bg-orange-100 border-orange-300';
    return 'bg-red-100 border-red-300';
  }

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-6" noValidate>
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-lg font-semibold text-secondary-900">
            Performance Review
          </h2>
          <p className="text-sm text-secondary-600">
            Vendor: <span className="font-medium">{vendorName}</span>
          </p>
          {poId && (
            <p className="text-xs text-secondary-500">PO Reference: {poId}</p>
          )}
          {contractId && (
            <p className="text-xs text-secondary-500">Contract Reference: {contractId}</p>
          )}
        </div>
        <div className="text-right">
          <p className="text-sm text-secondary-600">Overall Score</p>
          <p className={`text-2xl font-bold ${getScoreColor(overallScore)}`}>
            {overallScore.toFixed(2)}/5.00
          </p>
        </div>
      </div>

      {submitReview.error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          Failed to submit performance review. Please try again.
        </div>
      )}

      <input type="hidden" {...register('vendorId')} />
      {poId && <input type="hidden" {...register('poId')} />}
      {contractId && <input type="hidden" {...register('contractId')} />}

      {/* Dimension Scoring */}
      <div className="space-y-4">
        <p className="text-sm text-secondary-600">
          Rate each dimension from 1 (Unacceptable) to 5 (Excellent)
        </p>

        {PERFORMANCE_DIMENSIONS.map((dimension) => {
          const fieldName = dimensionFieldMap[dimension];
          if (!fieldName) return null;
          const label = PERFORMANCE_DIMENSION_LABELS[dimension];
          const description = PERFORMANCE_DIMENSION_DESCRIPTIONS[dimension];
          const currentScore = Number(scores[fieldName as keyof typeof scores]) || 3;
          const scoreLabel = SCORE_LABELS[currentScore] ?? '';

          return (
            <div
              key={dimension}
              className="rounded-lg border border-secondary-200 p-4"
            >
              <div className="flex items-start justify-between mb-2">
                <div>
                  <label className="text-sm font-medium text-secondary-800">
                    {label}
                  </label>
                  <p className="text-xs text-secondary-500 mt-0.5">{description}</p>
                </div>
                <Badge
                  variant={currentScore >= 4 ? 'success' : currentScore >= 3 ? 'warning' : 'danger'}
                >
                  {currentScore} - {scoreLabel}
                </Badge>
              </div>

              {/* Star-style rating buttons */}
              <div className="flex items-center gap-2 mt-3">
                {[1, 2, 3, 4, 5].map((value) => (
                  <button
                    key={value}
                    type="button"
                    onClick={() => setValue(fieldName as keyof PerformanceReviewFormValues, value)}
                    className={`flex h-10 w-10 items-center justify-center rounded-lg border-2 text-sm font-bold transition-all ${
                      value <= currentScore
                        ? getScoreBgColor(currentScore)
                        : 'border-secondary-200 bg-white text-secondary-400 hover:border-secondary-300'
                    } ${value <= currentScore ? getScoreColor(currentScore) : ''}`}
                    aria-label={`Rate ${label} ${value} out of 5`}
                  >
                    {value}
                  </button>
                ))}
                <span className="ml-2 text-xs text-secondary-500">
                  {SCORE_LABELS[1]} → {SCORE_LABELS[5]}
                </span>
              </div>

              {errors[fieldName as keyof PerformanceReviewFormValues] && (
                <p className="mt-1 text-xs text-red-600">
                  {errors[fieldName as keyof PerformanceReviewFormValues]?.message}
                </p>
              )}
            </div>
          );
        })}
      </div>

      {/* Remarks */}
      <div>
        <label className="block text-sm font-medium text-secondary-700 mb-1">
          Remarks (optional)
        </label>
        <textarea
          className="w-full rounded-md border border-secondary-200 px-3 py-2 text-sm text-secondary-700 placeholder:text-secondary-400 focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
          rows={3}
          maxLength={2000}
          placeholder="Additional comments about vendor performance..."
          {...register('remarks')}
        />
        {errors.remarks && (
          <p className="mt-1 text-xs text-red-600">{errors.remarks.message}</p>
        )}
      </div>

      {/* Summary */}
      <div className="rounded-lg bg-secondary-50 p-4">
        <div className="grid grid-cols-3 gap-4 text-center">
          <div>
            <p className="text-xs text-secondary-500">Dimensions Scored</p>
            <p className="text-lg font-semibold text-secondary-900">
              {scoreValues.filter((s) => s >= 1 && s <= 5).length}/{PERFORMANCE_DIMENSIONS.length}
            </p>
          </div>
          <div>
            <p className="text-xs text-secondary-500">Overall Score</p>
            <p className={`text-lg font-semibold ${getScoreColor(overallScore)}`}>
              {overallScore.toFixed(2)}
            </p>
          </div>
          <div>
            <p className="text-xs text-secondary-500">Rating</p>
            <p className={`text-lg font-semibold ${getScoreColor(overallScore)}`}>
              {SCORE_LABELS[Math.round(overallScore)] ?? 'N/A'}
            </p>
          </div>
        </div>
      </div>

      {/* Actions */}
      <div className="flex justify-end gap-3 pt-4 border-t border-secondary-200">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button
          type="submit"
          isLoading={submitReview.isPending}
          disabled={!allScored}
        >
          Submit Performance Review
        </Button>
      </div>
    </form>
  );
}
