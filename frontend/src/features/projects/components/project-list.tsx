import { useMemo, useState } from 'react';
import { Button, Badge, Input, Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui';
import { useProjectBudgetOverview, useProjects } from '../hooks/use-projects';
import type { Project, ProjectBudgetAttentionLevel, ProjectBudgetOverview } from '../types';
import { ProjectBudgetOverviewPanel } from './project-budget-overview-panel';
import type { ListQueryParams } from '@/types';

interface ProjectListProps {
  onCreateProject: () => void;
  onSelectProject: (project: Project) => void;
}

const statusVariant: Record<string, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
  draft: 'default',
  submitted: 'info',
  in_review: 'warning',
  need_revision: 'warning',
  rejected: 'danger',
  active: 'success',
  on_hold: 'warning',
  completed: 'info',
  cancelled: 'danger',
};

const statusLabel: Record<string, string> = {
  draft: 'Draft',
  submitted: 'Submitted',
  in_review: 'In Review',
  need_revision: 'Need Revision',
  rejected: 'Rejected',
  active: 'Active',
  on_hold: 'On Hold',
  completed: 'Completed',
  cancelled: 'Cancelled',
};

const attentionVariant: Record<ProjectBudgetAttentionLevel, 'success' | 'warning' | 'danger'> = {
  normal: 'success',
  watch: 'warning',
  critical: 'danger',
};

const attentionLabel: Record<ProjectBudgetAttentionLevel, string> = {
  normal: 'Normal',
  watch: 'Watch',
  critical: 'Critical',
};

function formatCurrency(value: number, currency = 'IDR'): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency,
    maximumFractionDigits: 0,
  }).format(value);
}

function formatSchedule(project: Project): string {
  if (!project.startDate && !project.endDate) return '-';
  return `${project.startDate ?? '-'} to ${project.endDate ?? '-'}`;
}

function getBudgetLabel(
  project: Project,
  budgetOverview: ProjectBudgetOverview | undefined,
  isBudgetOverviewError: boolean,
): string {
  const currency = budgetOverview?.currency ?? project.currency ?? 'IDR';
  const approvedBudget = budgetOverview?.totalApprovedBudget ?? project.totalBudget ?? 0;

  if (isBudgetOverviewError) {
    return 'Unavailable';
  }
  if (budgetOverview && budgetOverview.budgetLineCount === 0) {
    return 'Baseline not loaded';
  }

  return formatCurrency(approvedBudget, currency);
}

function getBudgetSubLabel(
  project: Project,
  budgetOverview: ProjectBudgetOverview | undefined,
  isBudgetOverviewError: boolean,
): string {
  const currency = budgetOverview?.currency ?? project.currency ?? 'IDR';

  if (isBudgetOverviewError) {
    return 'Budget overview unavailable';
  }
  if (!budgetOverview) {
    return 'Waiting for budget overview';
  }
  if (budgetOverview.budgetLineCount === 0) {
    return 'Upload or create budget lines';
  }

  return `${formatCurrency(budgetOverview.totalAvailableBudget, currency)} available`;
}

function getExposureLabel(project: Project, budgetOverview: ProjectBudgetOverview | undefined): string {
  const currency = budgetOverview?.currency ?? project.currency ?? 'IDR';

  if (!budgetOverview || budgetOverview.budgetLineCount === 0) {
    return '-';
  }

  if (budgetOverview.totalUnbudgetedExposure > 0) {
    return `${formatCurrency(budgetOverview.totalUnbudgetedExposure, currency)} unbudgeted`;
  }

  return `${formatCurrency(budgetOverview.totalForecastVariance, currency)} variance`;
}

export function ProjectList({ onCreateProject, onSelectProject }: ProjectListProps) {
  const [params, setParams] = useState<ListQueryParams>({
    page: 1,
    pageSize: 10,
    search: '',
  });

  const { data, isLoading } = useProjects(params);
  const {
    data: budgetOverview,
    isLoading: isBudgetOverviewLoading,
    isError: isBudgetOverviewError,
  } = useProjectBudgetOverview();
  const totalProjectCount = data?.pagination?.totalItems ?? data?.data.length ?? 0;

  const budgetOverviewByProjectId = useMemo(() => {
    return new Map((budgetOverview?.projects ?? []).map((project) => [project.projectId, project]));
  }, [budgetOverview]);

  const handleSearch = (value: string) => {
    setParams((prev) => ({ ...prev, search: value, page: 1 }));
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold text-secondary-950">Projects</h1>
          <p className="mt-1 max-w-3xl text-sm text-secondary-500">
            Procurement director view for project budget control, exposure, and execution priority.
          </p>
        </div>
        <Button onClick={onCreateProject}>Create Project</Button>
      </div>

      <ProjectBudgetOverviewPanel
        overview={budgetOverview}
        isLoading={isBudgetOverviewLoading}
        isError={isBudgetOverviewError}
        projectCount={totalProjectCount}
      />

      <div className="rounded-lg border border-secondary-200 bg-white">
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-secondary-200 px-5 py-4">
          <div>
            <h2 className="text-base font-semibold text-secondary-950">Project Register</h2>
            <p className="mt-1 text-sm text-secondary-500">
              Review schedule, status, available budget, and attention flags before opening detail control.
            </p>
          </div>
          <div className="w-full max-w-sm">
            <Input
              placeholder="Search projects..."
              value={params.search ?? ''}
              onChange={(event) => handleSearch(event.target.value)}
            />
          </div>
        </div>

        <div className="p-5">
          {isLoading ? (
            <div className="flex justify-center py-8">
              <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
            </div>
          ) : (
            <>
              <Table className="min-w-[980px] table-fixed">
                <TableHeader>
                  <TableRow>
                    <TableHead className="w-36">Code</TableHead>
                    <TableHead className="w-[28%]">Project</TableHead>
                    <TableHead className="w-52">Budget Control</TableHead>
                    <TableHead className="w-52">Exposure</TableHead>
                    <TableHead className="w-28">Status</TableHead>
                    <TableHead className="w-44">Attention</TableHead>
                    <TableHead className="w-24 text-right">Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {data?.data.map((project) => {
                    const projectBudgetOverview = budgetOverviewByProjectId.get(project.id);
                    const attentionLevel = projectBudgetOverview?.attentionLevel ?? 'normal';

                    return (
                      <TableRow key={project.id}>
                        <TableCell className="break-all font-mono text-sm">{project.projectCode}</TableCell>
                        <TableCell>
                          <div className="min-w-0">
                            <p className="font-medium text-secondary-950">{project.name}</p>
                            <p className="mt-1 text-xs text-secondary-500">
                              {project.location ?? '-'} | {formatSchedule(project)}
                            </p>
                            <p className="mt-1 text-xs text-secondary-500">
                              {projectBudgetOverview?.budgetLineCount ?? 0} budget lines
                            </p>
                          </div>
                        </TableCell>
                        <TableCell>
                          <div className="whitespace-nowrap">
                            <p className="font-medium text-secondary-950">
                              {getBudgetLabel(project, projectBudgetOverview, isBudgetOverviewError)}
                            </p>
                            <p className="mt-1 text-xs text-secondary-500">
                              {getBudgetSubLabel(project, projectBudgetOverview, isBudgetOverviewError)}
                            </p>
                          </div>
                        </TableCell>
                        <TableCell>
                          <div className="whitespace-nowrap text-sm">
                            <p className={projectBudgetOverview?.totalUnbudgetedExposure ? 'font-medium text-yellow-700' : 'text-secondary-700'}>
                              {getExposureLabel(project, projectBudgetOverview)}
                            </p>
                            {projectBudgetOverview?.isEndingSoon && (
                              <p className="mt-1 text-xs text-yellow-700">Ending within 45 days</p>
                            )}
                          </div>
                        </TableCell>
                        <TableCell>
                          <Badge variant={statusVariant[project.status] ?? 'default'}>
                            {statusLabel[project.status] ?? project.status}
                          </Badge>
                        </TableCell>
                        <TableCell>
                          <div className="space-y-1">
                            <Badge variant={attentionVariant[attentionLevel]}>{attentionLabel[attentionLevel]}</Badge>
                            {projectBudgetOverview?.attentionReason && (
                              <p className="max-w-48 text-xs text-secondary-500">{projectBudgetOverview.attentionReason}</p>
                            )}
                          </div>
                        </TableCell>
                        <TableCell className="text-right">
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => onSelectProject(project)}
                          >
                            View
                          </Button>
                        </TableCell>
                      </TableRow>
                    );
                  })}
                  {data?.data.length === 0 && (
                    <TableRow>
                      <TableCell colSpan={7} className="text-center text-secondary-500">
                        No projects found.
                      </TableCell>
                    </TableRow>
                  )}
                </TableBody>
              </Table>

              {data?.pagination && (
                <div className="mt-4 flex items-center justify-between">
                  <p className="text-sm text-secondary-600">
                    Showing {data.data.length} of {data.pagination.totalItems} projects
                  </p>
                  <div className="flex gap-2">
                    <Button
                      variant="outline"
                      size="sm"
                      disabled={!data.pagination.hasPrevious}
                      onClick={() => setParams((prev) => ({ ...prev, page: (prev.page ?? 1) - 1 }))}
                    >
                      Previous
                    </Button>
                    <Button
                      variant="outline"
                      size="sm"
                      disabled={!data.pagination.hasNext}
                      onClick={() => setParams((prev) => ({ ...prev, page: (prev.page ?? 1) + 1 }))}
                    >
                      Next
                    </Button>
                  </div>
                </div>
              )}
            </>
          )}
        </div>
      </div>
    </div>
  );
}
