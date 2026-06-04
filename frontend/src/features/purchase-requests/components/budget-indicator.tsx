import { Card, CardContent } from '@/components/ui';

interface BudgetIndicatorProps {
  approvedBudget: number;
  committedCost: number;
  availableBudget: number;
  estimatedValue: number;
}

export function BudgetIndicator({
  approvedBudget,
  committedCost,
  availableBudget,
  estimatedValue,
}: BudgetIndicatorProps) {
  const shortfall = estimatedValue - availableBudget;
  const isSufficient = availableBudget >= estimatedValue;
  const utilizationPercent = approvedBudget > 0
    ? Math.min(((committedCost + estimatedValue) / approvedBudget) * 100, 100)
    : 0;

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0,
    }).format(value);
  };

  return (
    <Card>
      <CardContent className="p-4">
        <h3 className="mb-3 text-base font-semibold text-secondary-900">Budget Availability</h3>

        <div className="space-y-2">
          <div className="flex justify-between text-sm">
            <span className="text-secondary-600">Approved Budget</span>
            <span className="font-medium text-secondary-900">
              {formatCurrency(approvedBudget)}
            </span>
          </div>

          <div className="flex justify-between text-sm">
            <span className="text-secondary-600">Committed Cost</span>
            <span className="font-medium text-secondary-900">
              {formatCurrency(committedCost)}
            </span>
          </div>

          <div className="flex justify-between text-sm">
            <span className="text-secondary-600">Available Budget</span>
            <span className={`font-medium ${isSufficient ? 'text-green-700' : 'text-red-700'}`}>
              {formatCurrency(availableBudget)}
            </span>
          </div>

          <hr className="my-2 border-secondary-200" />

          <div className="flex justify-between text-sm">
            <span className="text-secondary-600">PR Estimated Value</span>
            <span className="font-medium text-secondary-900">
              {formatCurrency(estimatedValue)}
            </span>
          </div>

          {/* Budget bar */}
          <div className="mt-3">
            <div className="h-2 w-full overflow-hidden rounded-full bg-secondary-200">
              <div
                className={`h-full rounded-full transition-all ${
                  isSufficient ? 'bg-green-500' : 'bg-red-500'
                }`}
                style={{ width: `${Math.min(utilizationPercent, 100)}%` }}
              />
            </div>
            <p className="mt-1 text-xs text-secondary-500">
              {utilizationPercent.toFixed(1)}% utilization after this PR
            </p>
          </div>

          {/* Shortfall warning */}
          {!isSufficient && (
            <div className="mt-3 rounded-md bg-red-50 p-3">
              <p className="text-sm font-medium text-red-800">⚠️ Budget Insufficient</p>
              <p className="mt-1 text-sm text-red-700">
                Shortfall: <span className="font-semibold">{formatCurrency(shortfall)}</span>
              </p>
              <p className="mt-1 text-xs text-red-600">
                This PR cannot be submitted until the budget shortfall is resolved.
                Please revise line items or request a budget revision.
              </p>
            </div>
          )}

          {isSufficient && estimatedValue > 0 && (
            <div className="mt-3 rounded-md bg-green-50 p-3">
              <p className="text-sm font-medium text-green-800">✓ Budget Available</p>
              <p className="mt-1 text-xs text-green-600">
                Sufficient budget is available for this purchase request.
              </p>
            </div>
          )}
        </div>
      </CardContent>
    </Card>
  );
}
