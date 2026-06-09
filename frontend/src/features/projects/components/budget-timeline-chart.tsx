import {
  AreaChart,
  Area,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  Legend,
} from 'recharts';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui';
import { formatLocaleDate } from '@/lib/utils';
import { useBudgetTimeline } from '../hooks/use-budget-versions';

interface BudgetTimelineChartProps {
  projectId: string;
}

const currencyFormatter = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
});

function formatCurrency(value: number): string {
  return currencyFormatter.format(value);
}

function formatYAxis(value: number): string {
  if (value >= 1_000_000_000) {
    return `${(value / 1_000_000_000).toFixed(1)}B`;
  }
  if (value >= 1_000_000) {
    return `${(value / 1_000_000).toFixed(0)}M`;
  }
  if (value >= 1_000) {
    return `${(value / 1_000).toFixed(0)}K`;
  }
  return String(value);
}

interface ChartDataPoint {
  date: string;
  dateLabel: string;
  budgetTotal: number;
  cumulativeUsage: number;
  versionNumber: number;
  changeReason: string;
}

function CustomTooltip({
  active,
  payload,
}: {
  active?: boolean;
  payload?: Array<{ payload: ChartDataPoint; color: string; name: string; value: number }>;
}) {
  if (!active || !payload || payload.length === 0) return null;

  const first = payload[0];
  if (!first) return null;
  const data = first.payload;

  return (
    <div className="rounded-md border border-secondary-200 bg-white px-3 py-2 shadow-md">
      <p className="text-xs font-medium text-secondary-500">{data.dateLabel}</p>
      <p className="text-xs text-secondary-500">Version {data.versionNumber}</p>
      <div className="mt-1 space-y-1">
        <p className="text-sm">
          <span className="inline-block h-2 w-2 rounded-full bg-blue-500 mr-1" />
          Budget: {formatCurrency(data.budgetTotal)}
        </p>
        <p className="text-sm">
          <span className="inline-block h-2 w-2 rounded-full bg-amber-500 mr-1" />
          Usage: {formatCurrency(data.cumulativeUsage)}
        </p>
      </div>
      {data.changeReason && (
        <p className="mt-1 max-w-48 truncate text-xs text-secondary-500">
          {data.changeReason}
        </p>
      )}
    </div>
  );
}

export function BudgetTimelineChart({ projectId }: BudgetTimelineChartProps) {
  const { data: timeline, isLoading } = useBudgetTimeline(projectId);

  const chartData: ChartDataPoint[] = (timeline?.entries ?? []).map((entry) => ({
    date: entry.eventDate,
    dateLabel: formatLocaleDate(entry.eventDate),
    budgetTotal: entry.newTotal,
    cumulativeUsage: entry.committed + entry.spent,
    versionNumber: entry.versionNumber,
    changeReason: entry.reason,
  }));

  return (
    <Card>
      <CardHeader>
        <CardTitle>Budget Timeline</CardTitle>
        <p className="mt-1 text-sm text-secondary-500">
          Budget evolution over time showing total budget and cumulative usage.
        </p>
      </CardHeader>
      <CardContent>
        {isLoading ? (
          <div className="flex justify-center py-12">
            <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
          </div>
        ) : chartData.length === 0 ? (
          <div className="rounded-md border border-dashed border-secondary-300 p-6 text-center text-sm text-secondary-500">
            No budget timeline data available yet.
          </div>
        ) : (
          <div className="h-80 w-full">
            <ResponsiveContainer width="100%" height="100%">
              <AreaChart
                data={chartData}
                margin={{ top: 10, right: 30, left: 20, bottom: 10 }}
              >
                <CartesianGrid strokeDasharray="3 3" className="stroke-secondary-200" />
                <XAxis
                  dataKey="dateLabel"
                  tick={{ fontSize: 12 }}
                  className="text-secondary-600"
                />
                <YAxis
                  tickFormatter={formatYAxis}
                  tick={{ fontSize: 12 }}
                  className="text-secondary-600"
                />
                <Tooltip content={<CustomTooltip />} />
                <Legend />
                <Area
                  type="stepAfter"
                  dataKey="budgetTotal"
                  name="Budget Total (IDR)"
                  stroke="#3b82f6"
                  fill="#3b82f6"
                  fillOpacity={0.1}
                  strokeWidth={2}
                />
                <Area
                  type="monotone"
                  dataKey="cumulativeUsage"
                  name="Cumulative Usage (IDR)"
                  stroke="#f59e0b"
                  fill="#f59e0b"
                  fillOpacity={0.1}
                  strokeWidth={2}
                />
              </AreaChart>
            </ResponsiveContainer>
          </div>
        )}
      </CardContent>
    </Card>
  );
}
