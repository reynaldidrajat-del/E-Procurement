import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Badge } from '@/components/ui';
import { formatLocaleDateTime } from '@/lib/utils';
import { useRfqClarifications, useAnswerClarification } from '../hooks/use-rfq';
import {
  answerClarificationSchema,
  type AnswerClarificationFormValues,
} from '../schemas/rfq-schema';
import type { Clarification, ClarificationVisibility } from '../types';

interface ClarificationManagementProps {
  rfqId: string;
}

export function ClarificationManagement({ rfqId }: ClarificationManagementProps) {
  const { data: clarifications, isLoading } = useRfqClarifications(rfqId);
  const [answeringId, setAnsweringId] = useState<string | null>(null);

  if (isLoading) {
    return (
      <div className="flex justify-center py-8">
        <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
      </div>
    );
  }

  const unanswered = (clarifications ?? []).filter((c) => c.answer === undefined);
  const answered = (clarifications ?? []).filter((c) => c.answer !== undefined);

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h3 className="text-lg font-semibold text-secondary-900">Clarifications</h3>
        <div className="flex items-center gap-2">
          {unanswered.length > 0 && (
            <Badge variant="warning">{unanswered.length} pending</Badge>
          )}
          <Badge variant="default">{(clarifications ?? []).length} total</Badge>
        </div>
      </div>

      {/* Unanswered Questions */}
      {unanswered.length > 0 && (
        <div className="space-y-3">
          <h4 className="text-sm font-medium text-amber-700">Pending Questions</h4>
          {unanswered.map((clarification) => (
            <ClarificationCard
              key={clarification.id}
              rfqId={rfqId}
              clarification={clarification}
              isAnswering={answeringId === clarification.id}
              onStartAnswer={() => setAnsweringId(clarification.id)}
              onCancelAnswer={() => setAnsweringId(null)}
              onAnswered={() => setAnsweringId(null)}
            />
          ))}
        </div>
      )}

      {/* Answered Questions */}
      {answered.length > 0 && (
        <div className="space-y-3">
          <h4 className="text-sm font-medium text-secondary-700">Answered Questions</h4>
          {answered.map((clarification) => (
            <ClarificationCard
              key={clarification.id}
              rfqId={rfqId}
              clarification={clarification}
              isAnswering={false}
            />
          ))}
        </div>
      )}

      {(clarifications ?? []).length === 0 && (
        <p className="text-center text-sm text-secondary-500 py-8">
          No clarification questions submitted yet.
        </p>
      )}
    </div>
  );
}

interface ClarificationCardProps {
  rfqId: string;
  clarification: Clarification;
  isAnswering: boolean;
  onStartAnswer?: (() => void) | undefined;
  onCancelAnswer?: (() => void) | undefined;
  onAnswered?: (() => void) | undefined;
}

function ClarificationCard({
  rfqId,
  clarification,
  isAnswering,
  onStartAnswer,
  onCancelAnswer,
  onAnswered,
}: ClarificationCardProps) {
  const answerMutation = useAnswerClarification(rfqId);

  const {
    register,
    handleSubmit,
    watch,
    setValue,
    formState: { errors },
  } = useForm<AnswerClarificationFormValues>({
    resolver: zodResolver(answerClarificationSchema),
    defaultValues: {
      clarificationId: clarification.id,
      answer: '',
      visibility: 'shared',
    },
  });

  const visibility = watch('visibility');

  const onSubmit = (data: AnswerClarificationFormValues) => {
    answerMutation.mutate(data, {
      onSuccess: () => onAnswered?.(),
    });
  };

  const visibilityBadge = (vis: ClarificationVisibility) => (
    <Badge variant={vis === 'shared' ? 'info' : 'default'}>
      {vis === 'shared' ? 'Shared (All Vendors)' : 'Private (Single Vendor)'}
    </Badge>
  );

  return (
    <div className="rounded-md border border-secondary-200 p-4 space-y-3">
      <div className="flex items-start justify-between">
        <div className="space-y-1">
          <p className="text-xs text-secondary-500">
            From: <span className="font-medium">{clarification.vendorName}</span>
            {' - '}
            {formatLocaleDateTime(clarification.askedAt)}
          </p>
          <p className="text-sm text-secondary-900">{clarification.question}</p>
        </div>
        {clarification.answer !== undefined && visibilityBadge(clarification.visibility)}
      </div>

      {/* Answer display */}
      {clarification.answer !== undefined && (
        <div className="rounded bg-green-50 p-3">
          <p className="text-xs text-green-700 mb-1">
            Answered by {clarification.answeredBy ?? 'Procurement'}
            {clarification.answeredAt && (
              <> - {formatLocaleDateTime(clarification.answeredAt)}</>
            )}
          </p>
          <p className="text-sm text-green-900">{clarification.answer}</p>
        </div>
      )}

      {/* Answer form */}
      {clarification.answer === undefined && !isAnswering && (
        <Button variant="outline" size="sm" onClick={onStartAnswer}>
          Answer
        </Button>
      )}

      {isAnswering && (
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-3">
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Your Answer
            </label>
            <textarea
              className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
              rows={3}
              placeholder="Type your answer..."
              {...register('answer')}
            />
            {errors.answer && (
              <p className="mt-1 text-sm text-red-600">{errors.answer.message}</p>
            )}
          </div>

          <div className="flex items-center gap-4">
            <label className="text-sm font-medium text-secondary-700">Visibility:</label>
            <div className="flex items-center gap-4">
              <label className="flex items-center gap-1.5 cursor-pointer">
                <input
                  type="radio"
                  value="shared"
                  checked={visibility === 'shared'}
                  onChange={() => setValue('visibility', 'shared')}
                  className="h-4 w-4 text-primary-600"
                />
                <span className="text-sm text-secondary-700">Shared (all vendors)</span>
              </label>
              <label className="flex items-center gap-1.5 cursor-pointer">
                <input
                  type="radio"
                  value="private"
                  checked={visibility === 'private'}
                  onChange={() => setValue('visibility', 'private')}
                  className="h-4 w-4 text-primary-600"
                />
                <span className="text-sm text-secondary-700">Private (this vendor only)</span>
              </label>
            </div>
          </div>

          <div className="flex gap-2">
            <Button type="submit" size="sm" isLoading={answerMutation.isPending}>
              Submit Answer
            </Button>
            <Button type="button" variant="outline" size="sm" onClick={onCancelAnswer}>
              Cancel
            </Button>
          </div>
        </form>
      )}
    </div>
  );
}
