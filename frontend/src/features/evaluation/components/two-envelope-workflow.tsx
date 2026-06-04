import { useState } from 'react';
import { Button } from '@/components/ui';
import { useRfqBids } from '@/features/rfq/hooks/use-rfq';
import { useEvaluationRanking } from '../hooks/use-evaluation';
import { TechnicalEvaluationForm } from './technical-evaluation-form';
import { CommercialEvaluationForm } from './commercial-evaluation-form';
import type { TwoEnvelopePhase } from '../types';

interface TwoEnvelopeWorkflowProps {
  rfqId: string;
  technicalWeight: number;
  commercialWeight: number;
}

export function TwoEnvelopeWorkflow({
  rfqId,
  technicalWeight,
  commercialWeight,
}: TwoEnvelopeWorkflowProps) {
  const [phase, setPhase] = useState<TwoEnvelopePhase>('technical');
  const [selectedBidId, setSelectedBidId] = useState<string | undefined>(undefined);
  const [completedTechnical, setCompletedTechnical] = useState<Set<string>>(new Set());
  const [completedCommercial, setCompletedCommercial] = useState<Set<string>>(new Set());

  const { data: bids } = useRfqBids(rfqId);
  const { data: ranking } = useEvaluationRanking(rfqId);

  const submittedBids = (bids ?? []).filter((b) => b.status === 'submitted' || b.status === 'locked');
  const allTechnicalComplete = submittedBids.length > 0 && submittedBids.every((b) => completedTechnical.has(b.id));
  const allCommercialComplete = submittedBids.length > 0 && submittedBids.every((b) => completedCommercial.has(b.id));

  const handleTechnicalSuccess = (bidId: string) => {
    setCompletedTechnical((prev) => new Set([...prev, bidId]));
    setSelectedBidId(undefined);
  };

  const handleCommercialSuccess = (bidId: string) => {
    setCompletedCommercial((prev) => new Set([...prev, bidId]));
    setSelectedBidId(undefined);
  };

  const handleRevealCommercial = () => {
    setPhase('commercial_reveal');
    setSelectedBidId(undefined);
  };

  return (
    <div className="space-y-6">
      {/* Phase Indicator */}
      <div className="flex items-center gap-2">
        <PhaseStep
          step={1}
          label="Technical Evaluation"
          active={phase === 'technical'}
          completed={allTechnicalComplete}
        />
        <div className="h-px flex-1 bg-secondary-300" />
        <PhaseStep
          step={2}
          label="Commercial Reveal"
          active={phase === 'commercial_reveal'}
          completed={allCommercialComplete}
        />
        <div className="h-px flex-1 bg-secondary-300" />
        <PhaseStep
          step={3}
          label="Completed"
          active={phase === 'completed'}
          completed={phase === 'completed'}
        />
      </div>

      {/* Weight Info */}
      <div className="rounded-lg bg-blue-50 p-3 text-sm text-blue-800">
        <span className="font-medium">Evaluation Weights:</span>{' '}
        Technical {technicalWeight}% / Commercial {commercialWeight}%
      </div>

      {/* Phase: Technical */}
      {phase === 'technical' && (
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <h3 className="text-md font-semibold text-secondary-900">
              Phase 1: Technical Evaluation
            </h3>
            {allTechnicalComplete && (
              <Button onClick={handleRevealCommercial}>
                Reveal Commercial Envelopes →
              </Button>
            )}
          </div>

          <p className="text-sm text-secondary-600">
            Complete technical evaluation for all vendors before commercial envelopes are revealed.
            Commercial bid data is sealed and hidden during this phase.
          </p>

          {/* Bid List for Technical Scoring */}
          {selectedBidId ? (
            <TechnicalEvaluationForm
              rfqId={rfqId}
              bidId={selectedBidId}
              vendorName={
                submittedBids.find((b) => b.id === selectedBidId)?.vendorName ?? 'Unknown'
              }
              onSuccess={() => handleTechnicalSuccess(selectedBidId)}
              onCancel={() => setSelectedBidId(undefined)}
            />
          ) : (
            <div className="space-y-2">
              {submittedBids.map((bid) => (
                <div
                  key={bid.id}
                  className="flex items-center justify-between rounded-lg border border-secondary-200 p-4"
                >
                  <div>
                    <p className="font-medium text-secondary-900">{bid.vendorName}</p>
                    <p className="text-sm text-secondary-500">
                      Ref: {bid.submissionReference}
                    </p>
                  </div>
                  <div className="flex items-center gap-3">
                    {completedTechnical.has(bid.id) ? (
                      <span className="inline-flex items-center rounded-full bg-green-100 px-3 py-1 text-xs font-medium text-green-700">
                        ✓ Evaluated
                      </span>
                    ) : (
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => setSelectedBidId(bid.id)}
                      >
                        Evaluate
                      </Button>
                    )}
                  </div>
                </div>
              ))}
            </div>
          )}

          {submittedBids.length === 0 && (
            <div className="rounded-lg border border-dashed border-secondary-300 p-8 text-center">
              <p className="text-sm text-secondary-500">No submitted bids to evaluate.</p>
            </div>
          )}
        </div>
      )}

      {/* Phase: Commercial Reveal */}
      {phase === 'commercial_reveal' && (
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <h3 className="text-md font-semibold text-secondary-900">
              Phase 2: Commercial Evaluation
            </h3>
            {allCommercialComplete && (
              <Button onClick={() => setPhase('completed')}>
                Complete Evaluation →
              </Button>
            )}
          </div>

          <div className="rounded-lg bg-amber-50 border border-amber-200 p-3 text-sm text-amber-800">
            <span className="font-medium">Commercial envelopes revealed.</span>{' '}
            Technical evaluation is complete. You may now score commercial parameters.
          </div>

          {/* Bid List for Commercial Scoring */}
          {selectedBidId ? (
            <CommercialEvaluationForm
              rfqId={rfqId}
              bidId={selectedBidId}
              vendorName={
                submittedBids.find((b) => b.id === selectedBidId)?.vendorName ?? 'Unknown'
              }
              onSuccess={() => handleCommercialSuccess(selectedBidId)}
              onCancel={() => setSelectedBidId(undefined)}
            />
          ) : (
            <div className="space-y-2">
              {submittedBids.map((bid) => (
                <div
                  key={bid.id}
                  className="flex items-center justify-between rounded-lg border border-secondary-200 p-4"
                >
                  <div>
                    <p className="font-medium text-secondary-900">{bid.vendorName}</p>
                    <p className="text-sm text-secondary-500">
                      Ref: {bid.submissionReference}
                      {bid.totalPrice !== undefined && (
                        <> · Price: {bid.totalPrice.toLocaleString()}</>
                      )}
                    </p>
                  </div>
                  <div className="flex items-center gap-3">
                    {completedCommercial.has(bid.id) ? (
                      <span className="inline-flex items-center rounded-full bg-green-100 px-3 py-1 text-xs font-medium text-green-700">
                        ✓ Evaluated
                      </span>
                    ) : (
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => setSelectedBidId(bid.id)}
                      >
                        Evaluate
                      </Button>
                    )}
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      {/* Phase: Completed */}
      {phase === 'completed' && (
        <div className="space-y-4">
          <div className="rounded-lg bg-green-50 border border-green-200 p-4">
            <h3 className="text-md font-semibold text-green-800 mb-2">
              ✓ Evaluation Complete
            </h3>
            <p className="text-sm text-green-700">
              Both technical and commercial evaluations have been submitted for all vendors.
              View the ranking and comparative statement below.
            </p>
          </div>

          {/* Quick Ranking Preview */}
          {ranking && ranking.length > 0 && (
            <div className="rounded-lg border border-secondary-200 p-4">
              <h4 className="text-sm font-medium text-secondary-700 mb-3">Vendor Ranking</h4>
              <div className="space-y-2">
                {ranking.map((entry) => (
                  <div
                    key={entry.vendorId}
                    className="flex items-center justify-between text-sm"
                  >
                    <div className="flex items-center gap-2">
                      <span
                        className={`inline-flex h-6 w-6 items-center justify-center rounded-full text-xs font-bold ${
                          entry.rank === 1
                            ? 'bg-yellow-100 text-yellow-800'
                            : entry.rank === 2
                              ? 'bg-secondary-100 text-secondary-700'
                              : 'bg-secondary-50 text-secondary-600'
                        }`}
                      >
                        {entry.rank}
                      </span>
                      <span className="text-secondary-900">{entry.vendorName}</span>
                    </div>
                    <span className="font-semibold text-secondary-900">
                      {entry.totalWeightedScore.toFixed(2)}
                    </span>
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  );
}

// --- Phase Step Indicator ---

interface PhaseStepProps {
  step: number;
  label: string;
  active: boolean;
  completed: boolean;
}

function PhaseStep({ step, label, active, completed }: PhaseStepProps) {
  return (
    <div className="flex items-center gap-2">
      <div
        className={`flex h-8 w-8 items-center justify-center rounded-full text-sm font-semibold ${
          completed
            ? 'bg-green-600 text-white'
            : active
              ? 'bg-primary-600 text-white'
              : 'bg-secondary-200 text-secondary-600'
        }`}
      >
        {completed ? '✓' : step}
      </div>
      <span
        className={`text-sm ${
          active ? 'font-medium text-secondary-900' : 'text-secondary-500'
        }`}
      >
        {label}
      </span>
    </div>
  );
}
