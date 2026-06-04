import { Badge, Card, CardHeader, CardTitle, CardContent } from '@/components/ui';
import { formatDate } from '@/lib/utils';
import { useVendorPerformance, useEngagementHistory } from '../hooks/use-performance';
import {
  PERFORMANCE_DIMENSION_LABELS,
  SCORE_LABELS,
  type EngagementHistoryItem,
} from '../types';

interface VendorPerformanceDashboardProps {
  vendorId: string;
}

export function VendorPerformanceDashboard({ vendorId }: VendorPerformanceDashboardProps) {
  const { data: summary, isLoading: summaryLoading, error: summaryError } = useVendorPerformance(vendorId);
  const { data: history, isLoading: historyLoading, error: historyError } = useEngagementHistory(vendorId);

  if (summaryLoading || historyLoading) {
    return (
      <div className="animate-pulse space-y-4">
        <div className="h-32 rounded-lg bg-secondary-100" />
        <div className="h-64 rounded-lg bg-secondary-100" />
      </div>
    );
  }

  if (summaryError || historyError) {
    return (
      <div className="rounded-md bg-red-50 p-4 text-sm text-red-700" role="alert">
        Failed to load vendor performance data. Please try again.
      </div>
    );
  }

  if (!summary) {
    return (
      <div className="rounded-lg border border-dashed border-secondary-300 p-8 text-center">
        <p className="text-sm text-secondary-500">No performance data available.</p>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Summary Cards */}
      <div className="grid grid-cols-1 gap-4 md:grid-cols-4">
        <ScoreCard
          label="Cumulative Score"
          value={summary.cumulativeScore !== null ? summary.cumulativeScore.toFixed(2) : 'N/A'}
          subtitle={`out of 5.00`}
          score={summary.cumulativeScore}
          threshold={summary.restrictionThreshold}
        />
        <StatCard
          label="Total Engagements"
          value={summary.totalEngagements.toString()}
          subtitle="completed reviews"
        />
        <StatCard
          label="Most Recent Score"
          value={summary.mostRecentScore !== undefined ? summary.mostRecentScore.toFixed(2) : 'N/A'}
          subtitle={summary.mostRecentDate ? formatDate(summary.mostRecentDate) : 'No reviews yet'}
        />
        <StatCard
          label="Pending Reviews"
          value={summary.pendingReviews.toString()}
          subtitle="awaiting submission"
          highlight={summary.pendingReviews > 0}
        />
      </div>

      {/* Restriction Warning */}
      {summary.isRestricted && (
        <div className="rounded-lg border border-red-200 bg-red-50 p-4">
          <div className="flex items-center gap-2">
            <svg className="h-5 w-5 text-red-600" fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" d="M12 9v3.75m-9.303 3.376c-.866 1.5.217 3.374 1.948 3.374h14.71c1.73 0 2.813-1.874 1.948-3.374L13.949 3.378c-.866-1.5-3.032-1.5-3.898 0L2.697 16.126ZM12 15.75h.007v.008H12v-.008Z" />
            </svg>
            <div>
              <p className="text-sm font-medium text-red-800">Vendor Restricted</p>
              <p className="text-xs text-red-600">
                Cumulative score ({summary.cumulativeScore?.toFixed(2) ?? 'N/A'}) is below the restriction threshold ({summary.restrictionThreshold.toFixed(2)}).
                Procurement Manager override is required to include this vendor in new RFQs.
              </p>
            </div>
          </div>
        </div>
      )}

      {/* Engagement History */}
      <Card>
        <CardHeader>
          <CardTitle>Engagement History</CardTitle>
        </CardHeader>
        <CardContent>
          {!history || history.length === 0 ? (
            <p className="text-sm text-secondary-500 text-center py-4">
              No engagement history available.
            </p>
          ) : (
            <div className="space-y-3">
              {history.map((item) => (
                <EngagementHistoryRow key={item.id} item={item} />
              ))}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

// --- Sub-components ---

function ScoreCard({
  label,
  value,
  subtitle,
  score,
  threshold,
}: {
  label: string;
  value: string;
  subtitle: string;
  score: number | null;
  threshold: number;
}) {
  const isBelow = score !== null && score < threshold;

  return (
    <div className={`rounded-lg border p-4 ${isBelow ? 'border-red-200 bg-red-50' : 'border-secondary-200 bg-white'}`}>
      <p className="text-xs text-secondary-500">{label}</p>
      <p className={`text-2xl font-bold ${isBelow ? 'text-red-600' : score !== null && score >= 4 ? 'text-green-600' : score !== null && score >= 3 ? 'text-yellow-600' : 'text-secondary-900'}`}>
        {value}
      </p>
      <p className="text-xs text-secondary-500">{subtitle}</p>
      {isBelow && (
        <p className="text-xs text-red-500 mt-1">Below threshold ({threshold.toFixed(2)})</p>
      )}
    </div>
  );
}

function StatCard({
  label,
  value,
  subtitle,
  highlight,
}: {
  label: string;
  value: string;
  subtitle: string;
  highlight?: boolean;
}) {
  return (
    <div className={`rounded-lg border p-4 ${highlight ? 'border-amber-200 bg-amber-50' : 'border-secondary-200 bg-white'}`}>
      <p className="text-xs text-secondary-500">{label}</p>
      <p className={`text-2xl font-bold ${highlight ? 'text-amber-600' : 'text-secondary-900'}`}>
        {value}
      </p>
      <p className="text-xs text-secondary-500">{subtitle}</p>
    </div>
  );
}

function EngagementHistoryRow({ item }: { item: EngagementHistoryItem }) {
  const scoreColor = item.overallScore >= 4
    ? 'text-green-600'
    : item.overallScore >= 3
      ? 'text-yellow-600'
      : item.overallScore >= 2
        ? 'text-orange-600'
        : 'text-red-600';

  const dimensions = [
    { key: 'delivery_timeliness' as const, value: item.deliveryTimeliness },
    { key: 'quality_compliance' as const, value: item.qualityCompliance },
    { key: 'document_completeness' as const, value: item.documentCompleteness },
    { key: 'communication' as const, value: item.communication },
    { key: 'hse_compliance' as const, value: item.hseCompliance },
    { key: 'claim_dispute_history' as const, value: item.claimDisputeHistory },
  ];

  return (
    <div className="rounded-lg border border-secondary-200 p-4">
      <div className="flex items-center justify-between mb-3">
        <div className="flex items-center gap-2">
          <Badge variant={item.status === 'submitted' ? 'success' : item.status === 'overdue' ? 'danger' : 'warning'}>
            {item.status}
          </Badge>
          {item.submittedAt && (
            <span className="text-xs text-secondary-500">
              {formatDate(item.submittedAt)}
            </span>
          )}
          {item.poId && (
            <span className="text-xs text-secondary-400">PO: {item.poId.slice(0, 8)}...</span>
          )}
          {item.contractId && (
            <span className="text-xs text-secondary-400">Contract: {item.contractId.slice(0, 8)}...</span>
          )}
        </div>
        <div className="text-right">
          <p className={`text-lg font-bold ${scoreColor}`}>
            {item.overallScore.toFixed(2)}
          </p>
          <p className="text-xs text-secondary-500">
            {SCORE_LABELS[Math.round(item.overallScore)] ?? ''}
          </p>
        </div>
      </div>

      {/* Dimension breakdown */}
      <div className="grid grid-cols-2 gap-2 md:grid-cols-3 lg:grid-cols-6">
        {dimensions.map(({ key, value }) => (
          <div key={key} className="rounded bg-secondary-50 p-2 text-center">
            <p className="text-xs text-secondary-500 truncate" title={PERFORMANCE_DIMENSION_LABELS[key]}>
              {PERFORMANCE_DIMENSION_LABELS[key].split(' ')[0]}
            </p>
            <p className={`text-sm font-semibold ${value >= 4 ? 'text-green-600' : value >= 3 ? 'text-yellow-600' : 'text-red-600'}`}>
              {value}/5
            </p>
          </div>
        ))}
      </div>

      {item.remarks && (
        <p className="mt-2 text-xs text-secondary-600 italic">
          &ldquo;{item.remarks}&rdquo;
        </p>
      )}
    </div>
  );
}
