import type { ReactNode } from 'react';
import { cn } from '@/lib/utils';

type Tone = 'default' | 'info' | 'success' | 'warning' | 'danger';

const toneStyles: Record<Tone, { border: string; bg: string; text: string; accent: string }> = {
  default: {
    border: 'border-secondary-200',
    bg: 'bg-white',
    text: 'text-secondary-700',
    accent: 'bg-secondary-500',
  },
  info: {
    border: 'border-blue-200',
    bg: 'bg-blue-50',
    text: 'text-blue-700',
    accent: 'bg-blue-500',
  },
  success: {
    border: 'border-green-200',
    bg: 'bg-green-50',
    text: 'text-green-700',
    accent: 'bg-green-500',
  },
  warning: {
    border: 'border-amber-200',
    bg: 'bg-amber-50',
    text: 'text-amber-700',
    accent: 'bg-amber-500',
  },
  danger: {
    border: 'border-red-200',
    bg: 'bg-red-50',
    text: 'text-red-700',
    accent: 'bg-red-500',
  },
};

interface PageHeaderProps {
  eyebrow?: string;
  title: string;
  description?: string;
  meta?: ReactNode;
  actions?: ReactNode;
}

export function PageHeader({ eyebrow, title, description, meta, actions }: PageHeaderProps) {
  return (
    <div className="mb-5 flex flex-col gap-4 border-b border-secondary-200 pb-5 lg:flex-row lg:items-start lg:justify-between">
      <div className="min-w-0">
        {eyebrow && (
          <p className="text-xs font-semibold uppercase tracking-normal text-primary-700">
            {eyebrow}
          </p>
        )}
        <h1 className="mt-1 text-2xl font-semibold text-secondary-950">{title}</h1>
        {description && (
          <p className="mt-1 max-w-3xl text-sm text-secondary-600">{description}</p>
        )}
        {meta && <div className="mt-3 flex flex-wrap items-center gap-2">{meta}</div>}
      </div>
      {actions && <div className="flex shrink-0 flex-wrap gap-2">{actions}</div>}
    </div>
  );
}

interface KpiCardProps {
  label: string;
  value: string | number;
  helper?: string;
  tone?: Tone;
}

export function KpiCard({ label, value, helper, tone = 'default' }: KpiCardProps) {
  const styles = toneStyles[tone];

  return (
    <div className={cn('rounded-md border p-4 shadow-sm', styles.border, styles.bg)}>
      <div className="flex items-center gap-2">
        <span className={cn('h-2 w-2 rounded-full', styles.accent)} />
        <p className="text-xs font-medium text-secondary-600">{label}</p>
      </div>
      <p className="mt-2 text-2xl font-semibold text-secondary-950">{value}</p>
      {helper && <p className={cn('mt-1 text-xs', styles.text)}>{helper}</p>}
    </div>
  );
}

interface KpiGridProps {
  children: ReactNode;
  columns?: 'four' | 'five' | 'six';
}

export function KpiGrid({ children, columns = 'five' }: KpiGridProps) {
  const columnClass = {
    four: 'lg:grid-cols-4',
    five: 'lg:grid-cols-5',
    six: 'lg:grid-cols-6',
  }[columns];

  return (
    <div className={cn('grid grid-cols-1 gap-3 sm:grid-cols-2', columnClass)}>
      {children}
    </div>
  );
}

interface FilterBarProps {
  children: ReactNode;
}

export function FilterBar({ children }: FilterBarProps) {
  return (
    <div className="rounded-md border border-secondary-200 bg-white p-3 shadow-sm">
      <div className="flex flex-col gap-3 lg:flex-row lg:items-end">{children}</div>
    </div>
  );
}

interface WorkflowStage {
  label: string;
  value: string;
}

interface WorkflowStageBarProps {
  stages: WorkflowStage[];
  current: string;
}

export function WorkflowStageBar({ stages, current }: WorkflowStageBarProps) {
  const currentIndex = Math.max(0, stages.findIndex((stage) => stage.value === current));

  return (
    <div className="rounded-md border border-secondary-200 bg-white px-4 py-3 shadow-sm">
      <div className="flex min-w-0 items-center overflow-x-auto">
        {stages.map((stage, index) => {
          const isDone = index < currentIndex;
          const isCurrent = index === currentIndex;

          return (
            <div key={stage.value} className="flex min-w-[8rem] items-center">
              <div className="flex items-center gap-2">
                <span
                  className={cn(
                    'flex h-7 w-7 items-center justify-center rounded-full border text-xs font-semibold',
                    isDone && 'border-green-500 bg-green-500 text-white',
                    isCurrent && 'border-primary-600 bg-primary-600 text-white',
                    !isDone && !isCurrent && 'border-secondary-300 bg-white text-secondary-500',
                  )}
                >
                  {index + 1}
                </span>
                <span
                  className={cn(
                    'whitespace-nowrap text-xs font-medium',
                    isCurrent ? 'text-primary-700' : isDone ? 'text-green-700' : 'text-secondary-500',
                  )}
                >
                  {stage.label}
                </span>
              </div>
              {index < stages.length - 1 && (
                <span
                  className={cn(
                    'mx-3 h-px min-w-8 flex-1',
                    index < currentIndex ? 'bg-green-300' : 'bg-secondary-200',
                  )}
                />
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
}

interface DocumentSectionProps {
  title: string;
  description?: string;
  actions?: ReactNode;
  children: ReactNode;
  className?: string;
}

export function DocumentSection({
  title,
  description,
  actions,
  children,
  className,
}: DocumentSectionProps) {
  return (
    <section className={cn('rounded-md border border-secondary-200 bg-white shadow-sm', className)}>
      <div className="flex flex-col gap-3 border-b border-secondary-200 px-4 py-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h2 className="text-sm font-semibold text-secondary-950">{title}</h2>
          {description && <p className="mt-1 text-xs text-secondary-500">{description}</p>}
        </div>
        {actions && <div className="flex flex-wrap gap-2">{actions}</div>}
      </div>
      <div className="p-4">{children}</div>
    </section>
  );
}

interface EmptyStateProps {
  title: string;
  description?: string;
  action?: ReactNode;
}

export function EmptyState({ title, description, action }: EmptyStateProps) {
  return (
    <div className="rounded-md border border-dashed border-secondary-300 bg-secondary-50 px-4 py-8 text-center">
      <p className="text-sm font-medium text-secondary-800">{title}</p>
      {description && <p className="mt-1 text-sm text-secondary-500">{description}</p>}
      {action && <div className="mt-4 flex justify-center">{action}</div>}
    </div>
  );
}
