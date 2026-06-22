import { Badge, Card, CardHeader, CardTitle, CardContent } from '@/components/ui';
import { useBudgetCheck, usePlanPackages } from '../hooks/use-procurement-plans';

interface BudgetAllocationProps {
  planId: string;
}

function formatCurrency(value: number): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(value);
}

export function BudgetAllocation({ planId }: BudgetAllocationProps) {
  const { data: budgetCheck, isLoading: budgetLoading } = useBudgetCheck(planId);
  const { data: packages, isLoading: packagesLoading } = usePlanPackages(planId);

  if (budgetLoading || packagesLoading) {
    return (
      <div className="flex justify-center py-8">
        <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
      </div>
    );
  }

  const totalAllocated = budgetCheck?.totalEstimatedBudget ?? 0;
  const available = budgetCheck?.availableBudget ?? 0;
  const isOverrun = budgetCheck?.isOverrun ?? false;
  const overrunAmount = budgetCheck?.overrunAmount ?? 0;

  const utilizationPercent = available > 0
    ? Math.min((totalAllocated / available) * 100, 100)
    : totalAllocated > 0
      ? 100
      : 0;

  return (
    <Card>
      <CardHeader>
        <div className="flex items-center justify-between">
          <CardTitle>Budget Allocation</CardTitle>
          {isOverrun && (
            <Badge variant="danger">Budget Overrun</Badge>
          )}
        </div>
      </CardHeader>
      <CardContent>
        {/* Budget overrun warning */}
        {isOverrun && (
          <div className="mb-4 rounded-md border border-red-200 bg-red-50 p-3" role="alert">
            <div className="flex items-start gap-2">
              <svg
                className="mt-0.5 h-4 w-4 flex-shrink-0 text-red-600"
                fill="currentColor"
                viewBox="0 0 20 20"
                aria-hidden="true"
              >
                <path
                  fillRule="evenodd"
                  d="M8.485 2.495c.673-1.167 2.357-1.167 3.03 0l6.28 10.875c.673 1.167-.17 2.625-1.516 2.625H3.72c-1.347 0-2.189-1.458-1.515-2.625L8.485 2.495zM10 5a.75.75 0 01.75.75v3.5a.75.75 0 01-1.5 0v-3.5A.75.75 0 0110 5zm0 9a1 1 0 100-2 1 1 0 000 2z"
                  clipRule="evenodd"
                />
              </svg>
              <div>
                <p className="text-sm font-medium text-red-800">
                  Total package budget exceeds available budget
                </p>
                <p className="mt-1 text-sm text-red-700">
                  Overrun amount: <strong>{formatCurrency(overrunAmount)}</strong>. 
                  Plan submission is blocked until resolved or override-approved.
                </p>
              </div>
            </div>
          </div>
        )}

        {/* Summary cards */}
        <div className="mb-4 grid grid-cols-3 gap-4">
          <div className="rounded-lg border border-secondary-200 p-3">
            <p className="text-xs text-secondary-500">Available Budget</p>
            <p className="text-lg font-semibold text-secondary-900">
              {formatCurrency(available)}
            </p>
          </div>
          <div className="rounded-lg border border-secondary-200 p-3">
            <p className="text-xs text-secondary-500">Total Allocated</p>
            <p className={`text-lg font-semibold ${isOverrun ? 'text-red-600' : 'text-secondary-900'}`}>
              {formatCurrency(totalAllocated)}
            </p>
          </div>
          <div className="rounded-lg border border-secondary-200 p-3">
            <p className="text-xs text-secondary-500">Remaining</p>
            <p className={`text-lg font-semibold ${isOverrun ? 'text-red-600' : 'text-green-600'}`}>
              {formatCurrency(available - totalAllocated)}
            </p>
          </div>
        </div>

        {/* Utilization bar */}
        <div className="mb-4">
          <div className="mb-1 flex justify-between text-xs text-secondary-500">
            <span>Budget Utilization</span>
            <span>{utilizationPercent.toFixed(1)}%</span>
          </div>
          <div className="h-3 w-full overflow-hidden rounded-full bg-secondary-200">
            <div
              className={`h-full rounded-full transition-all ${
                isOverrun ? 'bg-red-500' : utilizationPercent > 80 ? 'bg-amber-500' : 'bg-green-500'
              }`}
              style={{ width: `${Math.min(utilizationPercent, 100)}%` }}
            />
          </div>
        </div>

        {/* Per-package allocation */}
        {packages && packages.length > 0 && (
          <div className="space-y-2">
            <h3 className="text-sm font-medium text-secondary-700">Per-Package Allocation</h3>
            {packages.map((pkg) => {
              const pkgPercent = available > 0 ? (pkg.estimatedBudget / available) * 100 : 0;
              return (
                <div key={pkg.id} className="flex items-center gap-3">
                  <span className="w-24 truncate font-mono text-xs text-secondary-600">
                    {pkg.packageCode}
                  </span>
                  <div className="flex-1">
                    <div className="h-2 w-full overflow-hidden rounded-full bg-secondary-100">
                      <div
                        className="h-full rounded-full bg-primary-500"
                        style={{ width: `${Math.min(pkgPercent, 100)}%` }}
                      />
                    </div>
                  </div>
                  <span className="w-32 text-right text-xs text-secondary-600">
                    {formatCurrency(pkg.estimatedBudget)}
                  </span>
                  <span className="w-12 text-right text-xs text-secondary-400">
                    {pkgPercent.toFixed(1)}%
                  </span>
                </div>
              );
            })}
          </div>
        )}
      </CardContent>
    </Card>
  );
}
