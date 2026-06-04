import type { ProjectBudgetOverview, ProjectBudgetPortfolioOverview } from '../types';

interface ProjectBudgetOverviewPanelProps {
  overview: ProjectBudgetPortfolioOverview | undefined;
  isLoading: boolean;
  isError?: boolean;
  projectCount?: number;
}

interface MetricCardProps {
  label: string;
  value: string;
  detail: string;
  tone?: 'neutral' | 'success' | 'warning' | 'danger';
}

const metricToneClass: Record<NonNullable<MetricCardProps['tone']>, string> = {
  neutral: 'border-secondary-200 bg-white',
  success: 'border-green-200 bg-green-50',
  warning: 'border-yellow-200 bg-yellow-50',
  danger: 'border-red-200 bg-red-50',
};

const attentionRank: Record<ProjectBudgetOverview['attentionLevel'], number> = {
  critical: 0,
  watch: 1,
  normal: 2,
};

function formatCurrency(value: number, currency = 'IDR'): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency,
    maximumFractionDigits: 0,
  }).format(value);
}

function formatPercent(value: number): string {
  return `${Math.round(value)}%`;
}

function getPortfolioCurrency(overview: ProjectBudgetPortfolioOverview | undefined): string {
  return overview?.projects.find((project) => project.currency)?.currency ?? 'IDR';
}

function getAttentionProjects(overview: ProjectBudgetPortfolioOverview | undefined): ProjectBudgetOverview[] {
  return [...(overview?.projects ?? [])]
    .filter((project) => project.attentionLevel !== 'normal')
    .sort((first, second) => {
      const rankDelta = attentionRank[first.attentionLevel] - attentionRank[second.attentionLevel];
      if (rankDelta !== 0) return rankDelta;
      return Math.abs(second.totalForecastVariance) - Math.abs(first.totalForecastVariance);
    })
    .slice(0, 4);
}

function getProgressWidth(value: number): string {
  return `${Math.min(Math.max(value, 0), 100)}%`;
}

function MetricCard({ label, value, detail, tone = 'neutral' }: MetricCardProps) {
  return (
    <div className={`rounded-lg border p-4 ${metricToneClass[tone]}`}>
      <p className="text-xs font-semibold uppercase tracking-wider text-secondary-500">{label}</p>
      <p className="mt-2 text-xl font-semibold text-secondary-950">{value}</p>
      <p className="mt-1 text-xs text-secondary-600">{detail}</p>
    </div>
  );
}

function MetricSkeleton() {
  return (
    <div className="rounded-lg border border-secondary-200 bg-white p-4">
      <div className="h-3 w-28 animate-pulse rounded bg-secondary-100" />
      <div className="mt-3 h-6 w-36 animate-pulse rounded bg-secondary-100" />
      <div className="mt-3 h-3 w-44 animate-pulse rounded bg-secondary-100" />
    </div>
  );
}

export function ProjectBudgetOverviewPanel({
  overview,
  isLoading,
  isError = false,
  projectCount = 0,
}: ProjectBudgetOverviewPanelProps) {
  const currency = getPortfolioCurrency(overview);
  const attentionProjects = getAttentionProjects(overview);
  const utilizedCost = (overview?.totalCommittedCost ?? 0) + (overview?.totalActualCost ?? 0);
  const hasNegativeVariance = (overview?.totalForecastVariance ?? 0) < 0;

  if (isLoading) {
    return (
      <section className="space-y-4" aria-label="Project budget overview loading">
        <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
          {Array.from({ length: 6 }).map((_, index) => (
            <MetricSkeleton key={index} />
          ))}
        </div>
      </section>
    );
  }

  if (isError) {
    return (
      <section className="rounded-lg border border-yellow-200 bg-yellow-50 p-5" aria-label="Project budget overview unavailable">
        <p className="text-xs font-semibold uppercase tracking-wider text-yellow-700">
          Budget Overview Unavailable
        </p>
        <h2 className="mt-2 text-lg font-semibold text-secondary-950">
          Portfolio budget values could not be loaded.
        </h2>
        <p className="mt-1 max-w-3xl text-sm text-yellow-800">
          {projectCount > 0
            ? `${projectCount} projects are loaded, but the budget overview API did not return portfolio values.`
            : 'The project register is available, but the budget overview API did not return portfolio values.'}
        </p>
      </section>
    );
  }

  return (
    <section className="space-y-4" aria-label="Project budget overview">
      <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
        <MetricCard
          label="Approved Budget"
          value={formatCurrency(overview?.totalApprovedBudget ?? 0, currency)}
          detail={`${overview?.activeProjects ?? 0} active projects under control`}
          tone="neutral"
        />
        <MetricCard
          label="Available Budget"
          value={formatCurrency(overview?.totalAvailableBudget ?? 0, currency)}
          detail={`${formatPercent(overview?.budgetUtilization ?? 0)} portfolio utilization`}
          tone={(overview?.budgetUtilization ?? 0) >= 90 ? 'warning' : 'success'}
        />
        <MetricCard
          label="Committed + Actual"
          value={formatCurrency(utilizedCost, currency)}
          detail={`${formatCurrency(overview?.totalCommittedCost ?? 0, currency)} committed before actual posting`}
          tone="neutral"
        />
        <MetricCard
          label="Forecast Variance"
          value={formatCurrency(overview?.totalForecastVariance ?? 0, currency)}
          detail={hasNegativeVariance ? 'Forecast is above approved budget' : 'Forecast remains within approved budget'}
          tone={hasNegativeVariance ? 'danger' : 'success'}
        />
        <MetricCard
          label="Unbudgeted Exposure"
          value={formatCurrency(overview?.totalUnbudgetedExposure ?? 0, currency)}
          detail={`${overview?.projectsWithoutBudget ?? 0} projects still need baseline budget`}
          tone={(overview?.totalUnbudgetedExposure ?? 0) > 0 ? 'warning' : 'success'}
        />
        <MetricCard
          label="Director Watchlist"
          value={`${(overview?.criticalProjects ?? 0) + (overview?.watchProjects ?? 0)} projects`}
          detail={`${overview?.criticalProjects ?? 0} critical, ${overview?.watchProjects ?? 0} need attention`}
          tone={(overview?.criticalProjects ?? 0) > 0 ? 'danger' : (overview?.watchProjects ?? 0) > 0 ? 'warning' : 'success'}
        />
      </div>

      <div className="grid gap-4 xl:grid-cols-[minmax(0,1.35fr)_minmax(320px,0.65fr)]">
        <div className="rounded-lg border border-secondary-200 bg-white p-5">
          <div className="flex flex-wrap items-start justify-between gap-3">
            <div>
              <h2 className="text-base font-semibold text-secondary-950">Budget Control Mix</h2>
              <p className="mt-1 text-sm text-secondary-500">
                Portfolio view for baseline, commitment, contingency, and forecast pressure.
              </p>
            </div>
            <div className="rounded-md bg-secondary-50 px-3 py-2 text-right">
              <p className="text-xs font-medium uppercase tracking-wider text-secondary-500">Total Projects</p>
              <p className="text-lg font-semibold text-secondary-950">{overview?.totalProjects ?? 0}</p>
            </div>
          </div>

          <div className="mt-5 space-y-4">
            <div>
              <div className="flex items-center justify-between gap-3 text-sm">
                <span className="font-medium text-secondary-700">Budget utilization</span>
                <span className="font-semibold text-secondary-950">{formatPercent(overview?.budgetUtilization ?? 0)}</span>
              </div>
              <div className="mt-2 h-2 rounded-full bg-secondary-100">
                <div
                  className="h-2 rounded-full bg-primary-600"
                  style={{ width: getProgressWidth(overview?.budgetUtilization ?? 0) }}
                />
              </div>
            </div>

            <div className="grid gap-3 md:grid-cols-3">
              <div>
                <p className="text-xs font-semibold uppercase tracking-wider text-secondary-500">Contingency Reserve</p>
                <p className="mt-1 text-sm font-semibold text-secondary-950">
                  {formatCurrency(overview?.totalContingencyBudget ?? 0, currency)}
                </p>
                <p className="text-xs text-secondary-500">{formatPercent(overview?.contingencyReserveRatio ?? 0)} of approved</p>
              </div>
              <div>
                <p className="text-xs font-semibold uppercase tracking-wider text-secondary-500">Ending Soon</p>
                <p className="mt-1 text-sm font-semibold text-secondary-950">{overview?.projectsEndingSoon ?? 0} projects</p>
                <p className="text-xs text-secondary-500">Active projects inside 45 days</p>
              </div>
              <div>
                <p className="text-xs font-semibold uppercase tracking-wider text-secondary-500">Status Mix</p>
                <p className="mt-1 text-sm font-semibold text-secondary-950">
                  {overview?.activeProjects ?? 0} active / {overview?.draftProjects ?? 0} draft
                </p>
                <p className="text-xs text-secondary-500">{overview?.onHoldProjects ?? 0} on hold, {overview?.completedProjects ?? 0} completed</p>
              </div>
            </div>
          </div>
        </div>

        <div className="rounded-lg border border-secondary-200 bg-white p-5">
          <div className="flex items-start justify-between gap-3">
            <div>
              <h2 className="text-base font-semibold text-secondary-950">Director Attention</h2>
              <p className="mt-1 text-sm text-secondary-500">Highest priority budget signals.</p>
            </div>
          </div>

          <div className="mt-4 space-y-3">
            {attentionProjects.length > 0 ? (
              attentionProjects.map((project) => (
                <div key={project.projectId} className="border-b border-secondary-100 pb-3 last:border-0 last:pb-0">
                  <div className="flex items-start justify-between gap-3">
                    <div className="min-w-0">
                      <p className="truncate text-sm font-semibold text-secondary-950">{project.name}</p>
                      <p className="mt-0.5 font-mono text-xs text-secondary-500">{project.projectCode}</p>
                    </div>
                    <span
                      className={
                        project.attentionLevel === 'critical'
                          ? 'rounded-full bg-red-100 px-2 py-0.5 text-xs font-medium text-red-700'
                          : 'rounded-full bg-yellow-100 px-2 py-0.5 text-xs font-medium text-yellow-700'
                      }
                    >
                      {project.attentionLevel === 'critical' ? 'Critical' : 'Watch'}
                    </span>
                  </div>
                  <p className="mt-2 text-xs text-secondary-600">{project.attentionReason}</p>
                </div>
              ))
            ) : (
              <p className="rounded-lg bg-secondary-50 px-3 py-4 text-sm text-secondary-600">
                No director watchlist items for the current portfolio.
              </p>
            )}
          </div>
        </div>
      </div>
    </section>
  );
}
