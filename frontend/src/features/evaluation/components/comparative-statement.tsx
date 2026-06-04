import { useComparativeStatement } from '../hooks/use-evaluation';
import {
  TECHNICAL_PARAMETERS,
  TECHNICAL_PARAMETER_LABELS,
  COMMERCIAL_PARAMETERS,
  COMMERCIAL_PARAMETER_LABELS,
} from '../types';

interface ComparativeStatementProps {
  rfqId: string;
}

export function ComparativeStatement({ rfqId }: ComparativeStatementProps) {
  const { data: statement, isLoading, error } = useComparativeStatement(rfqId);

  if (isLoading) {
    return (
      <div className="animate-pulse space-y-4">
        <div className="h-8 w-48 rounded bg-secondary-100" />
        <div className="h-64 rounded bg-secondary-100" />
      </div>
    );
  }

  if (error) {
    return (
      <div className="rounded-md bg-red-50 p-4 text-sm text-red-700" role="alert">
        Failed to load comparative statement. Please try again.
      </div>
    );
  }

  if (!statement || statement.vendors.length === 0) {
    return (
      <div className="rounded-lg border border-dashed border-secondary-300 p-8 text-center">
        <p className="text-sm text-secondary-500">
          No comparative data available. Complete evaluations for all vendors first.
        </p>
      </div>
    );
  }

  const { vendors, technicalWeight, commercialWeight } = statement;

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-lg font-semibold text-secondary-900">Comparative Statement</h2>
          <p className="text-sm text-secondary-600">
            Side-by-side comparison of all vendor scores
          </p>
        </div>
        <div className="flex gap-4 text-sm">
          <span className="rounded bg-blue-100 px-2 py-1 text-blue-800">
            Technical: {technicalWeight}%
          </span>
          <span className="rounded bg-green-100 px-2 py-1 text-green-800">
            Commercial: {commercialWeight}%
          </span>
        </div>
      </div>

      <div className="overflow-x-auto rounded-lg border border-secondary-200">
        <table className="w-full text-sm">
          <thead>
            <tr className="bg-secondary-50 border-b border-secondary-200">
              <th className="sticky left-0 bg-secondary-50 px-4 py-3 text-left font-medium text-secondary-700 min-w-[200px]">
                Parameter
              </th>
              {vendors.map((vendor) => (
                <th
                  key={vendor.vendorId}
                  className="px-4 py-3 text-center font-medium text-secondary-700 min-w-[120px]"
                >
                  <div>{vendor.vendorName}</div>
                  <div
                    className={`mt-1 inline-block rounded-full px-2 py-0.5 text-xs font-bold ${
                      vendor.rank === 1
                        ? 'bg-yellow-100 text-yellow-800'
                        : vendor.rank === 2
                          ? 'bg-secondary-200 text-secondary-700'
                          : 'bg-secondary-100 text-secondary-600'
                    }`}
                  >
                    Rank #{vendor.rank}
                  </div>
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {/* Technical Parameters Section */}
            <tr className="bg-blue-50">
              <td
                colSpan={vendors.length + 1}
                className="px-4 py-2 text-xs font-semibold uppercase tracking-wide text-blue-700"
              >
                Technical Parameters (Weight: {technicalWeight}%)
              </td>
            </tr>
            {TECHNICAL_PARAMETERS.map((param) => (
              <tr key={param} className="border-b border-secondary-100 hover:bg-secondary-50">
                <td className="sticky left-0 bg-white px-4 py-2 text-secondary-700">
                  {TECHNICAL_PARAMETER_LABELS[param]}
                </td>
                {vendors.map((vendor) => {
                  const score = vendor.technicalScores[param] ?? 0;
                  return (
                    <td key={vendor.vendorId} className="px-4 py-2 text-center">
                      <ScoreBadge score={score} />
                    </td>
                  );
                })}
              </tr>
            ))}
            <tr className="border-b border-secondary-200 bg-blue-50 font-medium">
              <td className="sticky left-0 bg-blue-50 px-4 py-2 text-blue-800">
                Technical Subtotal
              </td>
              {vendors.map((vendor) => (
                <td key={vendor.vendorId} className="px-4 py-2 text-center text-blue-800">
                  {vendor.technicalSubtotal.toFixed(1)}
                </td>
              ))}
            </tr>
            <tr className="border-b border-secondary-200 bg-blue-100 font-semibold">
              <td className="sticky left-0 bg-blue-100 px-4 py-2 text-blue-900">
                Technical Weighted ({technicalWeight}%)
              </td>
              {vendors.map((vendor) => (
                <td key={vendor.vendorId} className="px-4 py-2 text-center text-blue-900">
                  {vendor.technicalWeighted.toFixed(2)}
                </td>
              ))}
            </tr>

            {/* Commercial Parameters Section */}
            <tr className="bg-green-50">
              <td
                colSpan={vendors.length + 1}
                className="px-4 py-2 text-xs font-semibold uppercase tracking-wide text-green-700"
              >
                Commercial Parameters (Weight: {commercialWeight}%)
              </td>
            </tr>
            {COMMERCIAL_PARAMETERS.map((param) => (
              <tr key={param} className="border-b border-secondary-100 hover:bg-secondary-50">
                <td className="sticky left-0 bg-white px-4 py-2 text-secondary-700">
                  {COMMERCIAL_PARAMETER_LABELS[param]}
                </td>
                {vendors.map((vendor) => {
                  const score = vendor.commercialScores[param] ?? 0;
                  return (
                    <td key={vendor.vendorId} className="px-4 py-2 text-center">
                      <ScoreBadge score={score} />
                    </td>
                  );
                })}
              </tr>
            ))}
            <tr className="border-b border-secondary-200 bg-green-50 font-medium">
              <td className="sticky left-0 bg-green-50 px-4 py-2 text-green-800">
                Commercial Subtotal
              </td>
              {vendors.map((vendor) => (
                <td key={vendor.vendorId} className="px-4 py-2 text-center text-green-800">
                  {vendor.commercialSubtotal.toFixed(1)}
                </td>
              ))}
            </tr>
            <tr className="border-b border-secondary-200 bg-green-100 font-semibold">
              <td className="sticky left-0 bg-green-100 px-4 py-2 text-green-900">
                Commercial Weighted ({commercialWeight}%)
              </td>
              {vendors.map((vendor) => (
                <td key={vendor.vendorId} className="px-4 py-2 text-center text-green-900">
                  {vendor.commercialWeighted.toFixed(2)}
                </td>
              ))}
            </tr>

            {/* Price Section */}
            <tr className="bg-amber-50">
              <td
                colSpan={vendors.length + 1}
                className="px-4 py-2 text-xs font-semibold uppercase tracking-wide text-amber-700"
              >
                Price Comparison
              </td>
            </tr>
            <tr className="border-b border-secondary-100">
              <td className="sticky left-0 bg-white px-4 py-2 text-secondary-700">
                Original Submitted Price
              </td>
              {vendors.map((vendor) => (
                <td key={vendor.vendorId} className="px-4 py-2 text-center font-medium">
                  {vendor.originalPrice.toLocaleString(undefined, {
                    minimumFractionDigits: 2,
                    maximumFractionDigits: 2,
                  })}
                </td>
              ))}
            </tr>
            <tr className="border-b border-secondary-100">
              <td className="sticky left-0 bg-white px-4 py-2 text-secondary-700">
                Normalized Price
              </td>
              {vendors.map((vendor) => (
                <td key={vendor.vendorId} className="px-4 py-2 text-center font-medium text-primary-700">
                  {vendor.normalizedPrice.toLocaleString(undefined, {
                    minimumFractionDigits: 2,
                    maximumFractionDigits: 2,
                  })}
                </td>
              ))}
            </tr>
            <tr className="border-b border-secondary-100">
              <td className="sticky left-0 bg-white px-4 py-2 text-secondary-700">
                Adjustment Count
              </td>
              {vendors.map((vendor) => (
                <td key={vendor.vendorId} className="px-4 py-2 text-center text-secondary-600">
                  {vendor.adjustmentCount} item(s)
                </td>
              ))}
            </tr>

            {/* Final Score */}
            <tr className="bg-primary-50 border-t-2 border-primary-200">
              <td className="sticky left-0 bg-primary-50 px-4 py-3 font-bold text-primary-900">
                Total Weighted Score
              </td>
              {vendors.map((vendor) => (
                <td
                  key={vendor.vendorId}
                  className="px-4 py-3 text-center font-bold text-primary-900 text-lg"
                >
                  {vendor.totalWeightedScore.toFixed(2)}
                </td>
              ))}
            </tr>
            <tr className="bg-primary-100">
              <td className="sticky left-0 bg-primary-100 px-4 py-2 font-semibold text-primary-800">
                Final Rank
              </td>
              {vendors.map((vendor) => (
                <td key={vendor.vendorId} className="px-4 py-2 text-center">
                  <span
                    className={`inline-flex h-8 w-8 items-center justify-center rounded-full text-sm font-bold ${
                      vendor.rank === 1
                        ? 'bg-yellow-200 text-yellow-900'
                        : vendor.rank === 2
                          ? 'bg-secondary-200 text-secondary-800'
                          : 'bg-secondary-100 text-secondary-700'
                    }`}
                  >
                    #{vendor.rank}
                  </span>
                </td>
              ))}
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  );
}

// --- Score Badge Helper ---

function ScoreBadge({ score }: { score: number }) {
  const colorClass =
    score >= 70
      ? 'text-green-700 bg-green-50'
      : score >= 40
        ? 'text-yellow-700 bg-yellow-50'
        : 'text-red-700 bg-red-50';

  return (
    <span className={`inline-block rounded px-2 py-0.5 text-xs font-medium ${colorClass}`}>
      {score}
    </span>
  );
}
