import { useEffect, useMemo, useState } from 'react';
import { Badge, Button, Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui';
import {
  DocumentSection,
  EmptyState,
  KpiCard,
  KpiGrid,
  PageHeader,
  WorkflowStageBar,
} from '@/components/shared/operational-layout';
import { useRfqs, useRfqBids } from '@/features/rfq/hooks/use-rfq';
import type { Rfq } from '@/features/rfq/types';
import { useEvaluationRanking, useNormalizationSummary } from '../hooks/use-evaluation';

const evaluationStatuses = new Set(['evaluation', 'awarded', 'closed']);

const comparisonStages = [
  { label: 'RFQ', value: 'rfq' },
  { label: 'Vendor Offers', value: 'offers' },
  { label: 'Comparison', value: 'comparison' },
  { label: 'Winner', value: 'winner' },
  { label: 'Approval', value: 'approval' },
  { label: 'PO', value: 'po' },
];

export function EvaluationPage() {
  const { data: rfqResponse, isLoading } = useRfqs({ pageSize: 100 });
  const [selectedRfqId, setSelectedRfqId] = useState<string | undefined>(undefined);

  const rfqs = useMemo(() => {
    return (rfqResponse?.data ?? []).filter((rfq) => evaluationStatuses.has(rfq.status));
  }, [rfqResponse?.data]);

  useEffect(() => {
    if (!selectedRfqId && rfqs.length > 0) {
      setSelectedRfqId(rfqs[0]?.id);
    }
  }, [rfqs, selectedRfqId]);

  const selectedRfq = rfqs.find((rfq) => rfq.id === selectedRfqId);
  const statusCounts = rfqs.reduce<Record<string, number>>((counts, rfq) => {
    counts[rfq.status] = (counts[rfq.status] ?? 0) + 1;
    return counts;
  }, {});

  return (
    <div className="w-full space-y-6">
      <PageHeader
        eyebrow="Purchase / Goods Order"
        title="Evaluation"
        description="Compare vendor quotations, normalize prices, review weighted scores, and prepare award decisions."
        actions={
          <>
            <Button variant="outline">Export Comparison</Button>
            <Button className="bg-amber-500 text-slate-950 hover:bg-amber-400 focus:ring-amber-500">
              Request Award Approval
            </Button>
          </>
        }
      />

      <KpiGrid columns="four">
        <KpiCard label="Ready for Evaluation" value={statusCounts.evaluation ?? 0} tone="warning" />
        <KpiCard label="Awarded" value={statusCounts.awarded ?? 0} tone="success" />
        <KpiCard label="Closed" value={statusCounts.closed ?? 0} />
        <KpiCard label="RFQ Queue" value={rfqs.length} tone="info" />
      </KpiGrid>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
        <DocumentSection title="RFQ Queue" description="Select an RFQ to open comparison.">
          {isLoading ? (
            <div className="flex justify-center py-6">
              <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
            </div>
          ) : rfqs.length === 0 ? (
            <EmptyState
              title="No RFQs are ready for evaluation"
              description="Published RFQs appear here after vendor offers are ready for comparison."
            />
          ) : (
            <div className="space-y-2">
              {rfqs.map((rfq) => (
                <button
                  key={rfq.id}
                  type="button"
                  onClick={() => setSelectedRfqId(rfq.id)}
                  className={`w-full rounded-md border px-3 py-2 text-left text-sm transition-colors ${
                    selectedRfqId === rfq.id
                      ? 'border-primary-400 bg-primary-50'
                      : 'border-secondary-200 bg-white hover:border-secondary-300 hover:bg-secondary-50'
                  }`}
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-mono font-medium text-secondary-900">{rfq.rfqNumber}</span>
                    <Badge variant={rfq.status === 'awarded' ? 'success' : 'info'} size="sm">
                      {rfq.status}
                    </Badge>
                  </div>
                  <p className="mt-1 line-clamp-2 text-xs text-secondary-500">{rfq.title}</p>
                </button>
              ))}
            </div>
          )}
        </DocumentSection>

        <div className="space-y-6 lg:col-span-2">
          {selectedRfq ? (
            <EvaluationDetail rfq={selectedRfq} />
          ) : (
            <EmptyState
              title="Select an RFQ"
              description="The comparison matrix, ranking, and normalized price view will appear here."
            />
          )}
        </div>
      </div>
    </div>
  );
}

function EvaluationDetail({ rfq }: { rfq: Rfq }) {
  const { data: bids, isLoading: bidsLoading } = useRfqBids(rfq.id);
  const { data: rankings, isLoading: rankingLoading, isError: rankingError } = useEvaluationRanking(rfq.id);
  const { data: normalization } = useNormalizationSummary(rfq.id);

  const submittedBids = (bids ?? []).filter((bid) => bid.status === 'submitted' || bid.status === 'locked');
  const topRank = rankings?.[0];
  const maxScore = Math.max(...(rankings ?? []).map((entry) => entry.totalWeightedScore), 1);
  const normalizedRows = normalization?.vendors ?? [];
  const lowestNormalized = normalizedRows.length > 0
    ? Math.min(...normalizedRows.map((vendor) => vendor.normalizedPrice))
    : 0;

  return (
    <>
      <WorkflowStageBar current="comparison" stages={comparisonStages} />

      <KpiGrid columns="four">
        <KpiCard label="Submitted Offers" value={submittedBids.length} tone="info" />
        <KpiCard label="Technical Weight" value={`${rfq.technicalWeight}%`} />
        <KpiCard label="Commercial Weight" value={`${rfq.commercialWeight}%`} />
        <KpiCard
          label="Recommended Vendor"
          value={topRank?.vendorName ?? '-'}
          tone={topRank ? 'success' : 'default'}
        />
      </KpiGrid>

      <DocumentSection
        title={`${rfq.rfqNumber} Comparison`}
        description="Weighted technical/commercial ranking for award recommendation."
        actions={<Button variant="outline">Print Comparison</Button>}
      >
        {rankingLoading ? (
          <div className="flex justify-center py-6">
            <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
          </div>
        ) : rankingError ? (
          <EmptyState
            title="Ranking is not available yet"
            description="Submit technical and commercial scores for RFQ bids before comparison."
          />
        ) : (rankings ?? []).length === 0 ? (
          <EmptyState title="No ranking data available" />
        ) : (
          <div className="space-y-5">
            <div className="space-y-3">
              {(rankings ?? []).map((entry) => (
                <div key={entry.bidId}>
                  <div className="mb-1 flex items-center justify-between text-sm">
                    <span className="font-medium text-secondary-900">
                      #{entry.rank} {entry.vendorName}
                    </span>
                    <span className="font-semibold text-secondary-950">
                      {entry.totalWeightedScore.toFixed(2)}
                    </span>
                  </div>
                  <div className="h-3 overflow-hidden rounded-full bg-secondary-100">
                    <div
                      className="h-full rounded-full bg-primary-600"
                      style={{ width: `${Math.max(4, (entry.totalWeightedScore / maxScore) * 100)}%` }}
                    />
                  </div>
                </div>
              ))}
            </div>

            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Rank</TableHead>
                  <TableHead>Vendor</TableHead>
                  <TableHead className="text-right">Technical</TableHead>
                  <TableHead className="text-right">Commercial</TableHead>
                  <TableHead className="text-right">Final Score</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {(rankings ?? []).map((entry) => (
                  <TableRow key={entry.bidId}>
                    <TableCell className="font-medium">#{entry.rank}</TableCell>
                    <TableCell>{entry.vendorName}</TableCell>
                    <TableCell className="text-right">{entry.technicalScore.toFixed(2)}</TableCell>
                    <TableCell className="text-right">{entry.commercialScore.toFixed(2)}</TableCell>
                    <TableCell className="text-right font-semibold">{entry.totalWeightedScore.toFixed(2)}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>
        )}
      </DocumentSection>

      <DocumentSection
        title="Normalized Price Comparison"
        description="Commercial price after approved normalization adjustments."
      >
        {bidsLoading ? (
          <div className="flex justify-center py-6">
            <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
          </div>
        ) : (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Vendor</TableHead>
                <TableHead className="text-right">Submitted Price</TableHead>
                <TableHead className="text-right">Adjustments</TableHead>
                <TableHead className="text-right">Normalized Price</TableHead>
                <TableHead>Status</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {(normalization?.vendors ?? submittedBids).map((vendor) => {
                const bid = 'originalPrice' in vendor ? undefined : vendor;
                const vendorName = 'vendorName' in vendor ? vendor.vendorName : bid?.vendorName ?? '-';
                const originalPrice = 'originalPrice' in vendor ? vendor.originalPrice : bid?.totalPrice ?? 0;
                const adjustment = 'totalAdjustment' in vendor ? vendor.totalAdjustment : 0;
                const normalizedPrice = 'normalizedPrice' in vendor ? vendor.normalizedPrice : originalPrice;
                const key = 'bidId' in vendor ? vendor.bidId : vendor.id;
                const isLowest = lowestNormalized > 0 && normalizedPrice === lowestNormalized;

                return (
                  <TableRow key={key}>
                    <TableCell>{vendorName}</TableCell>
                    <TableCell className="text-right">{formatCurrency(originalPrice)}</TableCell>
                    <TableCell className="text-right">{formatCurrency(adjustment)}</TableCell>
                    <TableCell className="text-right font-medium">{formatCurrency(normalizedPrice)}</TableCell>
                    <TableCell>
                      <Badge variant={isLowest ? 'success' : 'default'} size="sm">
                        {isLowest ? 'Lowest' : 'Responsive'}
                      </Badge>
                    </TableCell>
                  </TableRow>
                );
              })}
            </TableBody>
          </Table>
        )}
      </DocumentSection>
    </>
  );
}

function formatCurrency(value: number): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(value);
}
