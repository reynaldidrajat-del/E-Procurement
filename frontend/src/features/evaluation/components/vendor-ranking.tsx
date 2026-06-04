import { useEvaluationRanking } from '../hooks/use-evaluation';

interface VendorRankingProps {
  rfqId: string;
  technicalWeight: number | undefined;
  commercialWeight: number | undefined;
}

export function VendorRanking({
  rfqId,
  technicalWeight,
  commercialWeight,
}: VendorRankingProps) {
  const { data: ranking, isLoading, error } = useEvaluationRanking(rfqId);

  if (isLoading) {
    return (
      <div className="animate-pulse space-y-3">
        {[1, 2, 3].map((i) => (
          <div key={i} className="h-20 rounded-lg bg-secondary-100" />
        ))}
      </div>
    );
  }

  if (error) {
    return (
      <div className="rounded-md bg-red-50 p-4 text-sm text-red-700" role="alert">
        Failed to load vendor ranking. Please try again.
      </div>
    );
  }

  if (!ranking || ranking.length === 0) {
    return (
      <div className="rounded-lg border border-dashed border-secondary-300 p-8 text-center">
        <p className="text-sm text-secondary-500">
          No ranking data available. Complete all evaluations first.
        </p>
      </div>
    );
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h2 className="text-lg font-semibold text-secondary-900">Vendor Ranking</h2>
        {technicalWeight !== undefined && commercialWeight !== undefined && (
          <div className="flex gap-2 text-xs">
            <span className="rounded bg-blue-100 px-2 py-1 text-blue-700">
              Tech: {technicalWeight}%
            </span>
            <span className="rounded bg-green-100 px-2 py-1 text-green-700">
              Comm: {commercialWeight}%
            </span>
          </div>
        )}
      </div>

      <div className="space-y-3">
        {ranking.map((entry) => (
          <div
            key={entry.vendorId}
            className={`rounded-lg border p-4 transition-colors ${
              entry.rank === 1
                ? 'border-yellow-300 bg-yellow-50'
                : entry.rank === 2
                  ? 'border-secondary-300 bg-secondary-50'
                  : 'border-secondary-200 bg-white'
            }`}
          >
            <div className="flex items-center gap-4">
              {/* Rank Badge */}
              <div
                className={`flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full text-lg font-bold ${
                  entry.rank === 1
                    ? 'bg-yellow-200 text-yellow-900'
                    : entry.rank === 2
                      ? 'bg-secondary-200 text-secondary-800'
                      : entry.rank === 3
                        ? 'bg-amber-100 text-amber-800'
                        : 'bg-secondary-100 text-secondary-600'
                }`}
              >
                #{entry.rank}
              </div>

              {/* Vendor Info */}
              <div className="flex-1 min-w-0">
                <h3 className="font-semibold text-secondary-900 truncate">
                  {entry.vendorName}
                </h3>
                <div className="mt-1 flex items-center gap-4 text-sm text-secondary-600">
                  <span>
                    Technical:{' '}
                    <span className="font-medium text-blue-700">
                      {entry.technicalWeighted.toFixed(2)}
                    </span>
                  </span>
                  <span>
                    Commercial:{' '}
                    <span className="font-medium text-green-700">
                      {entry.commercialWeighted.toFixed(2)}
                    </span>
                  </span>
                </div>
              </div>

              {/* Total Score */}
              <div className="text-right flex-shrink-0">
                <p className="text-xs text-secondary-500">Total Score</p>
                <p className="text-2xl font-bold text-primary-700">
                  {entry.totalWeightedScore.toFixed(2)}
                </p>
              </div>
            </div>

            {/* Score Bar */}
            <div className="mt-3">
              <div className="flex h-2 overflow-hidden rounded-full bg-secondary-200">
                <div
                  className="bg-blue-500 transition-all"
                  style={{ width: `${entry.technicalWeighted}%` }}
                  title={`Technical: ${entry.technicalWeighted.toFixed(2)}`}
                />
                <div
                  className="bg-green-500 transition-all"
                  style={{ width: `${entry.commercialWeighted}%` }}
                  title={`Commercial: ${entry.commercialWeighted.toFixed(2)}`}
                />
              </div>
              <div className="mt-1 flex justify-between text-xs text-secondary-500">
                <span>0</span>
                <span>100</span>
              </div>
            </div>

            {/* Detailed Scores */}
            <div className="mt-3 grid grid-cols-4 gap-3 text-xs">
              <div className="rounded bg-blue-50 p-2 text-center">
                <p className="text-blue-600">Tech Raw</p>
                <p className="font-semibold text-blue-800">
                  {entry.technicalScore.toFixed(1)}
                </p>
              </div>
              <div className="rounded bg-blue-50 p-2 text-center">
                <p className="text-blue-600">Tech Weighted</p>
                <p className="font-semibold text-blue-800">
                  {entry.technicalWeighted.toFixed(2)}
                </p>
              </div>
              <div className="rounded bg-green-50 p-2 text-center">
                <p className="text-green-600">Comm Raw</p>
                <p className="font-semibold text-green-800">
                  {entry.commercialScore.toFixed(1)}
                </p>
              </div>
              <div className="rounded bg-green-50 p-2 text-center">
                <p className="text-green-600">Comm Weighted</p>
                <p className="font-semibold text-green-800">
                  {entry.commercialWeighted.toFixed(2)}
                </p>
              </div>
            </div>
          </div>
        ))}
      </div>

      {/* Legend */}
      <div className="rounded-lg bg-secondary-50 p-3 text-xs text-secondary-600">
        <p className="font-medium text-secondary-700 mb-1">Scoring Formula:</p>
        <p>
          Total Weighted Score = (Technical Average × Technical Weight%) + (Commercial Average × Commercial Weight%)
        </p>
        <p className="mt-1">
          Vendors are ranked from highest to lowest total weighted score.
        </p>
      </div>
    </div>
  );
}
