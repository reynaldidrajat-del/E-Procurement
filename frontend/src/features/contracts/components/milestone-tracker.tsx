import { Badge } from '@/components/ui';
import { formatLocaleDate, parseValidDate } from '@/lib/utils';
import { MILESTONE_STATUS_LABELS, MILESTONE_STATUS_VARIANTS } from '../types';
import type { ContractMilestone, MilestoneStatus } from '../types';

interface MilestoneTrackerProps {
  milestones: ContractMilestone[];
}

export function MilestoneTracker({ milestones }: MilestoneTrackerProps) {
  if (milestones.length === 0) {
    return (
      <div className="py-4 text-center text-sm text-secondary-500">
        No milestones defined for this contract.
      </div>
    );
  }

  const sortedMilestones = [...milestones].sort((a, b) => {
    const first = parseValidDate(a.dueDate)?.getTime() ?? 0;
    const second = parseValidDate(b.dueDate)?.getTime() ?? 0;
    return first - second;
  });

  const completedCount = milestones.filter((m) => m.status === 'completed').length;
  const progressPercent = milestones.length > 0
    ? Math.round((completedCount / milestones.length) * 100)
    : 0;

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h4 className="text-sm font-medium text-secondary-700">Milestones</h4>
        <span className="text-xs text-secondary-500">
          {completedCount}/{milestones.length} completed ({progressPercent}%)
        </span>
      </div>

      {/* Progress bar */}
      <div className="h-2 w-full overflow-hidden rounded-full bg-secondary-200">
        <div
          className="h-full rounded-full bg-primary-600 transition-all duration-300"
          style={{ width: `${progressPercent}%` }}
        />
      </div>

      {/* Milestone list */}
      <div className="space-y-3">
        {sortedMilestones.map((milestone, index) => (
          <MilestoneItem
            key={milestone.id}
            milestone={milestone}
            isLast={index === sortedMilestones.length - 1}
          />
        ))}
      </div>
    </div>
  );
}

interface MilestoneItemProps {
  milestone: ContractMilestone;
  isLast: boolean;
}

function MilestoneItem({ milestone, isLast }: MilestoneItemProps) {
  const dueDate = parseValidDate(milestone.dueDate);
  const isOverdue =
    milestone.status !== 'completed' &&
    dueDate !== null &&
    dueDate < new Date();

  const effectiveStatus: MilestoneStatus = isOverdue ? 'overdue' : milestone.status;

  const getIndicatorColor = () => {
    switch (effectiveStatus) {
      case 'completed':
        return 'bg-green-500';
      case 'in_progress':
        return 'bg-blue-500';
      case 'overdue':
        return 'bg-red-500';
      default:
        return 'bg-secondary-300';
    }
  };

  return (
    <div className="flex gap-3">
      {/* Timeline indicator */}
      <div className="flex flex-col items-center">
        <div className={`h-3 w-3 shrink-0 rounded-full ${getIndicatorColor()}`} />
        {!isLast && <div className="mt-1 w-0.5 flex-1 bg-secondary-200" />}
      </div>

      {/* Content */}
      <div className="flex-1 pb-4">
        <div className="flex items-start justify-between gap-2">
          <div className="flex-1">
            <p className="text-sm font-medium text-secondary-900">
              {milestone.description}
            </p>
            {milestone.deliverable && (
              <p className="mt-0.5 text-xs text-secondary-500">
                Deliverable: {milestone.deliverable}
              </p>
            )}
          </div>
          <Badge variant={MILESTONE_STATUS_VARIANTS[effectiveStatus] ?? 'default'}>
            {MILESTONE_STATUS_LABELS[effectiveStatus] ?? effectiveStatus}
          </Badge>
        </div>

        <div className="mt-1 flex items-center gap-3 text-xs text-secondary-500">
          <span>
            Due: {formatLocaleDate(milestone.dueDate)}
          </span>
          {milestone.completedAt && (
            <span>
              Completed: {formatLocaleDate(milestone.completedAt)}
            </span>
          )}
          {milestone.completionPercentage !== undefined && (
            <span>{milestone.completionPercentage}% complete</span>
          )}
        </div>
      </div>
    </div>
  );
}
