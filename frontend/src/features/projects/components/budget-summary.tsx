import { useMemo, useState } from 'react';
import { Card, CardHeader, CardTitle, CardContent, Badge, Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui';
import { cn } from '@/lib/utils';
import { useBudgetSummary } from '../hooks/use-budgets';
import type { BudgetLine } from '../types';

interface BudgetSummaryProps {
  projectId: string;
}

type DetailFilter = 'all' | 'watchlist' | 'unbudgeted' | 'contingency';

const currencyFormatter = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
});

function formatCurrency(value: number): string {
  return currencyFormatter.format(value);
}

function formatPercent(value: number): string {
  return `${Math.max(0, Math.min(999, value)).toFixed(1)}%`;
}

function lineType(line: BudgetLine): { label: string; variant: 'default' | 'success' | 'warning' | 'danger' | 'info' } {
  if (line.isUnbudgeted) return { label: 'Unbudgeted', variant: 'danger' };
  if (line.isContingency) return { label: 'Contingency', variant: 'warning' };
  return { label: 'Budgeted', variant: 'info' };
}

function riskLabel(line: BudgetLine): { label: string; variant: 'default' | 'success' | 'warning' | 'danger' | 'info' } {
  if (line.isUnbudgeted) return { label: 'Outside budget', variant: 'danger' };
  if (line.availableBudget < 0) return { label: 'Overdrawn', variant: 'danger' };
  if (line.forecastVariance < 0) return { label: 'Forecast overrun', variant: 'warning' };
  return { label: 'Healthy', variant: 'success' };
}

interface MetricCardProps {
  label: string;
  value: string;
  helper: string;
  tone?: 'neutral' | 'success' | 'warning' | 'danger' | 'info';
}

function MetricCard({ label, value, helper, tone = 'neutral' }: MetricCardProps) {
  const toneClass = {
    neutral: 'border-secondary-200 bg-white text-secondary-900',
    success: 'border-green-200 bg-green-50 text-green-800',
    warning: 'border-yellow-200 bg-yellow-50 text-yellow-800',
    danger: 'border-red-200 bg-red-50 text-red-800',
    info: 'border-blue-200 bg-blue-50 text-blue-800',
  };

  return (
    <div className={cn('rounded-lg border p-4', toneClass[tone])}>
      <p className="text-xs font-medium uppercase tracking-wide text-secondary-500">{label}</p>
      <p className="mt-2 text-xl font-semibold">{value}</p>
      <p className="mt-1 text-xs text-secondary-500">{helper}</p>
    </div>
  );
}

function BudgetHealthBar({ utilization }: { utilization: number }) {
  const bounded = Math.max(0, Math.min(100, utilization));
  const barColor = utilization > 100 ? 'bg-red-600' : utilization > 85 ? 'bg-yellow-500' : 'bg-green-600';

  return (
    <div>
      <div className="mb-2 flex items-center justify-between text-sm">
        <span className="font-medium text-secondary-700">Budget utilization</span>
        <span className="font-semibold text-secondary-900">{formatPercent(utilization)}</span>
      </div>
      <div className="h-3 overflow-hidden rounded-full bg-secondary-100">
        <div className={cn('h-full rounded-full transition-all', barColor)} style={{ width: `${bounded}%` }} />
      </div>
    </div>
  );
}

export function BudgetSummary({ projectId }: BudgetSummaryProps) {
  const { data: summary, isLoading } = useBudgetSummary(projectId);
  const [detailFilter, setDetailFilter] = useState<DetailFilter>('all');

  const filteredLines = useMemo(() => {
    const lines = summary?.lines ?? [];
    if (detailFilter === 'unbudgeted') return lines.filter((line) => line.isUnbudgeted);
    if (detailFilter === 'contingency') return lines.filter((line) => line.isContingency);
    if (detailFilter === 'watchlist') {
      return lines.filter((line) => line.isUnbudgeted || line.availableBudget < 0 || line.forecastVariance < 0);
    }
    return lines;
  }, [detailFilter, summary?.lines]);

  if (isLoading) {
    return (
      <div className="flex justify-center py-8">
        <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
      </div>
    );
  }

  if (!summary) {
    return (
      <div className="rounded-md border border-dashed border-secondary-300 p-8 text-center">
        <p className="text-sm text-secondary-500">
          No budget data available. Upload or add budget lines to see the summary.
        </p>
      </div>
    );
  }

  const forecastTone = summary.totalForecastVariance < 0 ? 'danger' : 'success';
  const availableTone = summary.totalAvailableBudget < 0 ? 'danger' : summary.totalAvailableBudget === 0 ? 'warning' : 'success';

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-3 lg:flex-row lg:items-end lg:justify-between">
        <div>
          <h2 className="text-lg font-semibold text-secondary-900">Budget Control</h2>
          <p className="mt-1 text-sm text-secondary-500">
            Overview, detail drill-down, transfer readiness, and unbudgeted exposure for this project.
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Badge variant="info">{summary.lineCount} lines</Badge>
          <Badge variant={summary.lockedCount > 0 ? 'success' : 'default'}>{summary.lockedCount} locked</Badge>
          <Badge variant={summary.unbudgetedCount > 0 ? 'danger' : 'default'}>{summary.unbudgetedCount} unbudgeted</Badge>
        </div>
      </div>

      <div className="grid gap-4 xl:grid-cols-[minmax(0,1fr)_360px]">
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          <MetricCard label="Approved Budget" value={formatCurrency(summary.totalApprovedBudget)} helper="Current approved allocation" tone="info" />
          <MetricCard label="Available Budget" value={formatCurrency(summary.totalAvailableBudget)} helper="Approved minus committed" tone={availableTone} />
          <MetricCard label="Committed Cost" value={formatCurrency(summary.totalCommittedCost)} helper="Encumbered by PR/PO" tone="warning" />
          <MetricCard label="Actual Cost" value={formatCurrency(summary.totalActualCost)} helper="Recognized cost to date" />
          <MetricCard label="Forecast Variance" value={formatCurrency(summary.totalForecastVariance)} helper="Approved minus forecast final cost" tone={forecastTone} />
          <MetricCard label="Unbudgeted Exposure" value={formatCurrency(summary.totalUnbudgetedExposure)} helper="Forecast value outside approved budget" tone={summary.totalUnbudgetedExposure > 0 ? 'danger' : 'success'} />
        </div>

        <Card>
          <CardHeader>
            <CardTitle>Budget Health</CardTitle>
          </CardHeader>
          <CardContent className="space-y-5">
            <BudgetHealthBar utilization={summary.budgetUtilization} />
            <div className="grid grid-cols-2 gap-3 text-sm">
              <div>
                <div className="text-secondary-500">Original</div>
                <div className="font-semibold text-secondary-900">{formatCurrency(summary.totalOriginalBudget)}</div>
              </div>
              <div>
                <div className="text-secondary-500">Revised</div>
                <div className="font-semibold text-secondary-900">{formatCurrency(summary.totalRevisedBudget)}</div>
              </div>
              <div>
                <div className="text-secondary-500">Forecast</div>
                <div className="font-semibold text-secondary-900">{formatCurrency(summary.totalForecastFinalCost)}</div>
              </div>
              <div>
                <div className="text-secondary-500">Contingency</div>
                <div className="font-semibold text-secondary-900">{formatCurrency(summary.totalContingencyBudget)}</div>
              </div>
            </div>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
          <div>
            <CardTitle>Budget Detail</CardTitle>
            <p className="mt-1 text-sm text-secondary-500">Use filters to isolate risky, contingency, or unbudgeted lines.</p>
          </div>
          <div className="flex flex-wrap gap-2">
            {(['all', 'watchlist', 'unbudgeted', 'contingency'] as const).map((filter) => (
              <button
                key={filter}
                type="button"
                onClick={() => setDetailFilter(filter)}
                className={cn(
                  'rounded-md border px-3 py-1.5 text-sm font-medium transition-colors',
                  detailFilter === filter
                    ? 'border-primary-500 bg-primary-50 text-primary-700'
                    : 'border-secondary-200 bg-white text-secondary-600 hover:border-secondary-300',
                )}
              >
                {filter === 'all' ? 'All' : filter === 'watchlist' ? 'Watchlist' : filter === 'unbudgeted' ? 'Unbudgeted' : 'Contingency'}
              </button>
            ))}
          </div>
        </CardHeader>
        <CardContent>
          {filteredLines.length === 0 ? (
            <p className="text-sm text-secondary-500">No budget lines match this filter.</p>
          ) : (
            <div className="overflow-x-auto">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Type</TableHead>
                    <TableHead>Budget Line</TableHead>
                    <TableHead className="text-right">Approved</TableHead>
                    <TableHead className="text-right">Committed / Actual</TableHead>
                    <TableHead className="text-right">Forecast</TableHead>
                    <TableHead className="text-right">Available</TableHead>
                    <TableHead className="text-right">Variance</TableHead>
                    <TableHead>Status</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {filteredLines.map((line) => {
                    const type = lineType(line);
                    const risk = riskLabel(line);
                    return (
                      <TableRow key={line.id}>
                        <TableCell>
                          <Badge variant={type.variant}>{type.label}</Badge>
                        </TableCell>
                        <TableCell>
                          <div className="font-mono text-xs text-secondary-900">{line.wbsCode ?? '-'}</div>
                          <div className="mt-1 font-mono text-xs text-secondary-500">{line.costCodeCode ?? '-'}</div>
                        </TableCell>
                        <TableCell className="text-right">{formatCurrency(line.approvedBudget)}</TableCell>
                        <TableCell className="text-right">
                          <div>{formatCurrency(line.committedCost)}</div>
                          <div className="mt-1 text-xs text-secondary-500">{formatCurrency(line.actualCost)}</div>
                        </TableCell>
                        <TableCell className="text-right">{formatCurrency(line.forecastFinalCost)}</TableCell>
                        <TableCell className={cn('text-right font-medium', line.availableBudget < 0 ? 'text-red-700' : 'text-green-700')}>
                          {formatCurrency(line.availableBudget)}
                        </TableCell>
                        <TableCell className={cn('text-right font-medium', line.forecastVariance < 0 ? 'text-red-700' : 'text-green-700')}>
                          {formatCurrency(line.forecastVariance)}
                        </TableCell>
                        <TableCell>
                          <div className="flex flex-col gap-1">
                            <Badge variant={risk.variant}>{risk.label}</Badge>
                            <span className="text-xs text-secondary-500">{line.isLocked ? 'Locked' : 'Open'}</span>
                          </div>
                        </TableCell>
                      </TableRow>
                    );
                  })}
                </TableBody>
              </Table>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
