import { Badge, Button, Card, CardContent, CardHeader, CardTitle } from '@/components/ui';
import { useProjectBudget, useActivateProjectBudget } from '../hooks/use-project-budget';
import type { ProjectBudgetStatus } from '../types/project-budget';

interface ProjectBudgetDashboardProps {
  projectId: string;
  onCreateBudget?: () => void;
  onRequestIncrease?: () => void;
}

const STATUS_BADGE_MAP: Record<ProjectBudgetStatus, { label: string; variant: 'default' | 'success' | 'warning' }> = {
  draft: { label: 'Draft', variant: 'default' },
  active: { label: 'Active', variant: 'success' },
  revised: { label: 'Revised', variant: 'warning' },
};

function formatCurrency(value: number): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(value);
}

function getUtilizationPercent(allocated: number, total: number): number {
  if (total <= 0) return 0;
  return Math.min(Math.round((allocated / total) * 100), 100);
}

function getProgressBarColor(percent: number, isOverbudget: boolean): string {
  if (isOverbudget) return 'bg-red-500';
  if (percent >= 90) return 'bg-yellow-500';
  if (percent >= 70) return 'bg-primary-500';
  return 'bg-green-500';
}

function DashboardSkeleton() {
  return (
    <Card aria-label="Loading project budget">
      <CardHeader>
        <div className="h-5 w-48 animate-pulse rounded bg-secondary-100" />
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
          {Array.from({ length: 4 }).map((_, i) => (
            <div key={i} className="space-y-2">
              <div className="h-3 w-24 animate-pulse rounded bg-secondary-100" />
              <div className="h-6 w-32 animate-pulse rounded bg-secondary-100" />
            </div>
          ))}
        </div>
        <div className="h-3 w-full animate-pulse rounded bg-secondary-100" />
      </CardContent>
    </Card>
  );
}

export function ProjectBudgetDashboard({
  projectId,
  onCreateBudget,
  onRequestIncrease,
}: ProjectBudgetDashboardProps) {
  const { data: budget, isLoading, isError } = useProjectBudget(projectId);
  const activateBudget = useActivateProjectBudget(projectId);

  if (isLoading) {
    return <DashboardSkeleton />;
  }

  if (isError || !budget) {
    return (
      <Card>
        <CardContent className="py-8 text-center">
          <p className="text-sm text-secondary-600">
            Project budget has not been created yet.
          </p>
          {onCreateBudget && (
            <Button type="button" size="sm" className="mt-4" onClick={onCreateBudget}>
              Set Project Budget
            </Button>
          )}
        </CardContent>
      </Card>
    );
  }

  const utilizationPercent = getUtilizationPercent(budget.totalWbsAllocated, budget.totalAmount);
  const isOverbudget = budget.totalWbsAllocated > budget.totalAmount;
  const overbudgetAmount = isOverbudget ? budget.totalWbsAllocated - budget.totalAmount : 0;
  const statusConfig = STATUS_BADGE_MAP[budget.status];
  const progressColor = getProgressBarColor(utilizationPercent, isOverbudget);
  const canRequestIncrease = budget.status === 'active' || budget.status === 'revised';

  const handleActivate = () => {
    activateBudget.mutate();
  };

  return (
    <Card aria-label="Project budget dashboard">
      <CardHeader className="flex flex-row items-center justify-between gap-3">
        <div className="flex items-center gap-3">
          <CardTitle>Project Budget</CardTitle>
          <Badge variant={statusConfig.variant} size="sm">
            {statusConfig.label}
          </Badge>
          <span className="text-xs text-secondary-500">v{budget.version}</span>
        </div>

        <div className="flex items-center gap-2">
          {budget.status === 'draft' && (
            <Button
              size="sm"
              variant="primary"
              onClick={handleActivate}
              isLoading={activateBudget.isPending}
            >
              Activate Budget
            </Button>
          )}
          {onRequestIncrease && canRequestIncrease && (
            <Button size="sm" variant="outline" onClick={onRequestIncrease}>
              Request Increase
            </Button>
          )}
        </div>
      </CardHeader>

      <CardContent className="space-y-6">
        {/* Budget metrics grid */}
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
          <div>
            <p className="text-xs font-semibold uppercase tracking-wider text-secondary-500">
              Total Budget
            </p>
            <p className="mt-1 text-lg font-semibold text-secondary-950">
              {formatCurrency(budget.totalAmount)}
            </p>
          </div>

          <div>
            <p className="text-xs font-semibold uppercase tracking-wider text-secondary-500">
              Allocated to WBS
            </p>
            <p className="mt-1 text-lg font-semibold text-secondary-950">
              {formatCurrency(budget.totalWbsAllocated)}
            </p>
          </div>

          <div>
            <p className="text-xs font-semibold uppercase tracking-wider text-secondary-500">
              Remaining Budget
            </p>
            <p className="mt-1 text-lg font-semibold text-secondary-950">
              {formatCurrency(budget.remainingBudget)}
            </p>
          </div>

          <div>
            <p className="text-xs font-semibold uppercase tracking-wider text-secondary-500">
              Status
            </p>
            {isOverbudget ? (
              <div className="mt-1">
                <Badge variant="danger" size="md">
                  Over Budget
                </Badge>
                <p className="mt-1 text-xs text-red-600">
                  {formatCurrency(overbudgetAmount)} over allocated
                </p>
              </div>
            ) : (
              <p className="mt-1 text-lg font-semibold text-green-700">Within Budget</p>
            )}
          </div>
        </div>

        {/* Budget utilization progress bar */}
        <div>
          <div className="flex items-center justify-between gap-3 text-sm">
            <span className="font-medium text-secondary-700">Budget Utilization</span>
            <span className="font-semibold text-secondary-950">{utilizationPercent}%</span>
          </div>
          <div className="mt-2 h-3 rounded-full bg-secondary-100" role="progressbar" aria-valuenow={utilizationPercent} aria-valuemin={0} aria-valuemax={100} aria-label="Budget utilization">
            <div
              className={`h-3 rounded-full transition-all duration-300 ${progressColor}`}
              style={{ width: `${Math.min(utilizationPercent, 100)}%` }}
            />
          </div>
          <p className="mt-1 text-xs text-secondary-500">
            {formatCurrency(budget.totalWbsAllocated)} of {formatCurrency(budget.totalAmount)} allocated to WBS
          </p>
        </div>

        {/* Activation error */}
        {activateBudget.isError && (
          <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
            Failed to activate budget. Please ensure all requirements are met and try again.
          </div>
        )}
      </CardContent>
    </Card>
  );
}
