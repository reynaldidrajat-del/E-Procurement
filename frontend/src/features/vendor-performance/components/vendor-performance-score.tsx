import { useVendorPerformance } from '../hooks/use-performance';

interface VendorPerformanceScoreProps {
  vendorId: string;
  compact?: boolean;
}

/**
 * Displays vendor performance score inline for RFQ vendor selection (Req 16.7).
 * Shows cumulative score, total engagements, and most recent score.
 */
export function VendorPerformanceScore({
  vendorId,
  compact,
}: VendorPerformanceScoreProps) {
  const { data: summary, isLoading } = useVendorPerformance(vendorId);

  if (isLoading) {
    return (
      <div className="inline-flex animate-pulse items-center gap-1">
        <div className="h-4 w-12 rounded bg-secondary-200" />
      </div>
    );
  }

  if (!summary || summary.cumulativeScore === null) {
    return (
      <span className="text-xs text-secondary-400 italic">No score</span>
    );
  }

  const score = summary.cumulativeScore;
  const scoreColor = getScoreColorClass(score);

  if (compact) {
    return (
      <span className={`inline-flex items-center gap-1 text-xs font-medium ${scoreColor}`}>
        <ScoreIcon score={score} />
        {score.toFixed(1)}
      </span>
    );
  }

  return (
    <div className="inline-flex items-center gap-3 rounded-md border border-secondary-200 bg-secondary-50 px-3 py-1.5">
      {/* Cumulative Score */}
      <div className="flex items-center gap-1">
        <ScoreIcon score={score} />
        <span className={`text-sm font-semibold ${scoreColor}`}>
          {score.toFixed(2)}
        </span>
        <span className="text-xs text-secondary-400">/5</span>
      </div>

      {/* Separator */}
      <div className="h-4 w-px bg-secondary-300" />

      {/* Engagements */}
      <div className="text-xs text-secondary-600">
        <span className="font-medium">{summary.totalEngagements}</span>{' '}
        {summary.totalEngagements === 1 ? 'engagement' : 'engagements'}
      </div>

      {/* Most Recent */}
      {summary.mostRecentScore !== undefined && (
        <>
          <div className="h-4 w-px bg-secondary-300" />
          <div className="text-xs text-secondary-600">
            Latest:{' '}
            <span className={`font-medium ${getScoreColorClass(summary.mostRecentScore)}`}>
              {summary.mostRecentScore.toFixed(1)}
            </span>
          </div>
        </>
      )}
    </div>
  );
}

// --- Helpers ---

function getScoreColorClass(score: number): string {
  if (score >= 4) return 'text-green-600';
  if (score >= 3) return 'text-yellow-600';
  if (score >= 2) return 'text-orange-600';
  return 'text-red-600';
}

function ScoreIcon({ score }: { score: number }) {
  const fillColor = score >= 4
    ? 'text-green-500'
    : score >= 3
      ? 'text-yellow-500'
      : score >= 2
        ? 'text-orange-500'
        : 'text-red-500';

  return (
    <svg
      className={`h-4 w-4 ${fillColor}`}
      fill="currentColor"
      viewBox="0 0 20 20"
      aria-hidden="true"
    >
      <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z" />
    </svg>
  );
}
