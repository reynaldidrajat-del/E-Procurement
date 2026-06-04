import { useMemo } from 'react';
import { Badge, Card, CardHeader, CardTitle, CardContent } from '@/components/ui';
import { differenceInDays, min as dateMin, max as dateMax } from 'date-fns';
import { formatDate, parseValidDate } from '@/lib/utils';
import { usePlanRoadmap } from '../hooks/use-procurement-plans';
import { procurementRouteOptions } from '../schemas/procurement-plan-schema';
import type { RoadmapItem } from '../types';

interface RoadmapViewProps {
  planId: string;
}

const phaseColors = {
  rfq: 'bg-blue-400',
  po: 'bg-indigo-400',
  delivery: 'bg-emerald-400',
};

function getRouteLabel(value: string): string {
  return procurementRouteOptions.find((o) => o.value === value)?.label ?? value;
}

function formatCurrency(value: number): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(value);
}

export function RoadmapView({ planId }: RoadmapViewProps) {
  const { data: roadmapItems, isLoading } = usePlanRoadmap(planId);

  const { timelineStart, timelineEnd, totalDays } = useMemo(() => {
    if (!roadmapItems || roadmapItems.length === 0) {
      const now = new Date();
      return { timelineStart: now, timelineEnd: now, totalDays: 1 };
    }

    const allDates = roadmapItems
      .flatMap((item) => [
        parseValidDate(item.plannedRfqDate),
        parseValidDate(item.plannedPoDate),
        parseValidDate(item.plannedDeliveryDate),
      ])
      .filter((date): date is Date => date !== null);

    if (allDates.length === 0) {
      const now = new Date();
      return { timelineStart: now, timelineEnd: now, totalDays: 1 };
    }

    const start = dateMin(allDates);
    const end = dateMax(allDates);
    const days = Math.max(differenceInDays(end, start), 1);

    return { timelineStart: start, timelineEnd: end, totalDays: days };
  }, [roadmapItems]);

  const getBarPosition = (dateStr: string): number => {
    const date = parseValidDate(dateStr);
    if (!date) return 0;

    const offset = differenceInDays(date, timelineStart);
    return (offset / totalDays) * 100;
  };

  const getBarWidth = (startStr: string, endStr: string): number => {
    const start = parseValidDate(startStr);
    const end = parseValidDate(endStr);
    if (!start || !end) return 1;

    const duration = differenceInDays(end, start);
    return Math.max((duration / totalDays) * 100, 1);
  };

  if (isLoading) {
    return (
      <div className="flex justify-center py-8">
        <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
      </div>
    );
  }

  if (!roadmapItems || roadmapItems.length === 0) {
    return (
      <Card>
        <CardContent>
          <p className="py-8 text-center text-secondary-500">
            No packages to display in roadmap. Add packages to see the timeline.
          </p>
        </CardContent>
      </Card>
    );
  }

  const sortedItems = [...roadmapItems].sort((a, b) => {
    const first = parseValidDate(a.plannedRfqDate)?.getTime() ?? 0;
    const second = parseValidDate(b.plannedRfqDate)?.getTime() ?? 0;
    return first - second;
  });

  return (
    <Card>
      <CardHeader>
        <CardTitle>Procurement Roadmap</CardTitle>
      </CardHeader>
      <CardContent>
        {/* Legend */}
        <div className="mb-4 flex flex-wrap items-center gap-4 text-xs">
          <div className="flex items-center gap-1">
            <div className={`h-3 w-3 rounded ${phaseColors.rfq}`} />
            <span>RFQ Phase</span>
          </div>
          <div className="flex items-center gap-1">
            <div className={`h-3 w-3 rounded ${phaseColors.po}`} />
            <span>PO Phase</span>
          </div>
          <div className="flex items-center gap-1">
            <div className={`h-3 w-3 rounded ${phaseColors.delivery}`} />
            <span>Delivery Phase</span>
          </div>
          <div className="flex items-center gap-1">
            <Badge variant="warning" className="text-xs">Long Lead</Badge>
            <span>&gt;12 weeks delivery</span>
          </div>
        </div>

        {/* Timeline header */}
        <div className="mb-2 flex justify-between text-xs text-secondary-500">
          <span>{formatDate(timelineStart)}</span>
          <span>{formatDate(timelineEnd)}</span>
        </div>

        {/* Gantt rows */}
        <div className="space-y-2">
          {sortedItems.map((item) => (
            <RoadmapRow
              key={item.packageId}
              item={item}
              getBarPosition={getBarPosition}
              getBarWidth={getBarWidth}
            />
          ))}
        </div>
      </CardContent>
    </Card>
  );
}

interface RoadmapRowProps {
  item: RoadmapItem;
  getBarPosition: (dateStr: string) => number;
  getBarWidth: (startStr: string, endStr: string) => number;
}

function RoadmapRow({ item, getBarPosition, getBarWidth }: RoadmapRowProps) {
  const rfqLeft = getBarPosition(item.plannedRfqDate);
  const rfqWidth = getBarWidth(item.plannedRfqDate, item.plannedPoDate);
  const poLeft = getBarPosition(item.plannedPoDate);
  const poWidth = getBarWidth(item.plannedPoDate, item.plannedDeliveryDate);

  return (
    <div
      className={`rounded border p-2 ${
        item.isLongLead ? 'border-amber-400 bg-amber-50' : 'border-secondary-200 bg-white'
      }`}
    >
      {/* Package info */}
      <div className="mb-1 flex items-center justify-between">
        <div className="flex items-center gap-2">
          <span className="font-mono text-xs font-medium text-secondary-700">
            {item.packageCode}
          </span>
          <span className="text-sm text-secondary-900">{item.packageName}</span>
          {item.isLongLead && <Badge variant="warning">Long Lead</Badge>}
        </div>
        <div className="flex items-center gap-3 text-xs text-secondary-500">
          <span>{getRouteLabel(item.procurementRoute)}</span>
          <span>{formatCurrency(item.estimatedBudget)}</span>
          <span>{item.deliveryLeadDays} days lead</span>
        </div>
      </div>

      {/* Timeline bar */}
      <div className="relative h-5 w-full rounded bg-secondary-100">
        {/* RFQ phase bar */}
        <div
          className={`absolute top-0 h-full rounded-l ${phaseColors.rfq}`}
          style={{ left: `${rfqLeft}%`, width: `${rfqWidth}%` }}
          title={`RFQ: ${formatDate(item.plannedRfqDate, 'dd MMM')} -> ${formatDate(item.plannedPoDate, 'dd MMM')}`}
        />
        {/* Delivery phase bar */}
        <div
          className={`absolute top-0 h-full rounded-r ${phaseColors.delivery}`}
          style={{ left: `${poLeft}%`, width: `${poWidth}%` }}
          title={`Delivery: ${formatDate(item.plannedPoDate, 'dd MMM')} -> ${formatDate(item.plannedDeliveryDate, 'dd MMM')}`}
        />
      </div>
    </div>
  );
}
