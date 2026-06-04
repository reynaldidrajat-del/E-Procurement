import { useForm, useFieldArray } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input } from '@/components/ui';
import {
  commercialEvaluationSchema,
  type CommercialEvaluationFormValues,
} from '../schemas/evaluation-schema';
import { useSubmitCommercialEvaluation } from '../hooks/use-evaluation';
import {
  COMMERCIAL_PARAMETERS,
  COMMERCIAL_PARAMETER_LABELS,
} from '../types';

interface CommercialEvaluationFormProps {
  rfqId: string;
  bidId: string;
  vendorName: string;
  onSuccess: () => void;
  onCancel: () => void;
}

export function CommercialEvaluationForm({
  rfqId,
  bidId,
  vendorName,
  onSuccess,
  onCancel,
}: CommercialEvaluationFormProps) {
  const submitEvaluation = useSubmitCommercialEvaluation(rfqId);

  const {
    register,
    handleSubmit,
    control,
    watch,
    formState: { errors },
  } = useForm<CommercialEvaluationFormValues>({
    resolver: zodResolver(commercialEvaluationSchema),
    defaultValues: {
      bidId,
      scores: COMMERCIAL_PARAMETERS.map((param) => ({
        parameter: param,
        score: 0,
        remarks: '',
      })),
    },
  });

  const { fields } = useFieldArray({
    control,
    name: 'scores',
  });

  const scores = watch('scores');
  const totalScore = scores.reduce((sum, s) => sum + (Number(s.score) || 0), 0);
  const averageScore = Math.round(totalScore / COMMERCIAL_PARAMETERS.length);
  const allScored = scores.every((s) => s.score !== undefined && s.score !== null);

  const onSubmit = (data: CommercialEvaluationFormValues) => {
    submitEvaluation.mutate(
      {
        bidId: data.bidId,
        scores: data.scores.map((s) => ({
          parameter: s.parameter as (typeof COMMERCIAL_PARAMETERS)[number],
          score: s.score,
          remarks: s.remarks || undefined,
        })),
      },
      { onSuccess },
    );
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-6" noValidate>
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-lg font-semibold text-secondary-900">
            Commercial Evaluation
          </h2>
          <p className="text-sm text-secondary-600">
            Vendor: <span className="font-medium">{vendorName}</span>
          </p>
        </div>
        <div className="text-right">
          <p className="text-sm text-secondary-600">Average Score</p>
          <p className="text-2xl font-bold text-primary-600">{averageScore}/100</p>
        </div>
      </div>

      {submitEvaluation.error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          Failed to submit evaluation. Please ensure all parameters are scored.
        </div>
      )}

      {errors.scores?.message && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          {errors.scores.message}
        </div>
      )}

      <input type="hidden" {...register('bidId')} />

      <div className="space-y-4">
        {fields.map((field, index) => {
          const paramKey = COMMERCIAL_PARAMETERS[index] as (typeof COMMERCIAL_PARAMETERS)[number] | undefined;
          if (!paramKey) return null;
          const label = COMMERCIAL_PARAMETER_LABELS[paramKey];
          const currentScore = scores[index];
          const scoreValue = currentScore ? Number(currentScore.score) || 0 : 0;

          return (
            <div
              key={field.id}
              className="rounded-lg border border-secondary-200 p-4"
            >
              <div className="flex items-center justify-between mb-2">
                <label className="text-sm font-medium text-secondary-800">
                  {index + 1}. {label}
                </label>
                <span
                  className={`text-sm font-semibold ${
                    scoreValue >= 70
                      ? 'text-green-600'
                      : scoreValue >= 40
                        ? 'text-yellow-600'
                        : 'text-red-600'
                  }`}
                >
                  {scoreValue}/100
                </span>
              </div>

              <input type="hidden" {...register(`scores.${index}.parameter`)} />

              <div className="flex items-center gap-4">
                <input
                  type="range"
                  min={0}
                  max={100}
                  step={1}
                  className="flex-1 h-2 bg-secondary-200 rounded-lg appearance-none cursor-pointer accent-primary-600"
                  {...register(`scores.${index}.score`, { valueAsNumber: true })}
                />
                <Input
                  type="number"
                  min={0}
                  max={100}
                  className="w-20"
                  error={errors.scores?.[index]?.score?.message}
                  {...register(`scores.${index}.score`)}
                />
              </div>

              <div className="mt-2">
                <input
                  type="text"
                  placeholder="Remarks (optional)"
                  className="w-full rounded-md border border-secondary-200 px-3 py-1.5 text-sm text-secondary-700 placeholder:text-secondary-400 focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                  {...register(`scores.${index}.remarks`)}
                />
              </div>
            </div>
          );
        })}
      </div>

      {/* Summary */}
      <div className="rounded-lg bg-secondary-50 p-4">
        <div className="grid grid-cols-3 gap-4 text-center">
          <div>
            <p className="text-xs text-secondary-500">Parameters Scored</p>
            <p className="text-lg font-semibold text-secondary-900">
              {scores.filter((s) => Number(s.score) > 0).length}/{COMMERCIAL_PARAMETERS.length}
            </p>
          </div>
          <div>
            <p className="text-xs text-secondary-500">Total Score</p>
            <p className="text-lg font-semibold text-secondary-900">{totalScore}</p>
          </div>
          <div>
            <p className="text-xs text-secondary-500">Average</p>
            <p className="text-lg font-semibold text-primary-600">{averageScore}/100</p>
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
          isLoading={submitEvaluation.isPending}
          disabled={!allScored}
        >
          Submit Commercial Evaluation
        </Button>
      </div>
    </form>
  );
}
