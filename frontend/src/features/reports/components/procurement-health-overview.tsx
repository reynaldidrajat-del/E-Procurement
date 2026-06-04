import { Card, CardContent } from '@/components/ui';
import { formatDateTime } from '@/lib/utils';
import { useExecutiveDashboard, useOperationalDashboard } from '../hooks/use-dashboards';
import type {
  ExecutiveDashboard,
  OperationalDashboard,
} from '../types';

type HealthTone = 'good' | 'watch' | 'risk' | 'neutral';

interface HealthMetric {
  label: string;
  value: string;
  tone: HealthTone;
}

interface HealthSection {
  title: string;
  summary: string;
  tone: HealthTone;
  metrics: HealthMetric[];
}

const toneStyles: Record<HealthTone, { border: string; bg: string; text: string; dot: string }> = {
  good: {
    border: 'border-green-200',
    bg: 'bg-green-50',
    text: 'text-green-800',
    dot: 'bg-green-500',
  },
  watch: {
    border: 'border-amber-200',
    bg: 'bg-amber-50',
    text: 'text-amber-800',
    dot: 'bg-amber-500',
  },
  risk: {
    border: 'border-red-200',
    bg: 'bg-red-50',
    text: 'text-red-800',
    dot: 'bg-red-500',
  },
  neutral: {
    border: 'border-secondary-200',
    bg: 'bg-white',
    text: 'text-secondary-800',
    dot: 'bg-secondary-400',
  },
};

export function ProcurementHealthOverview() {
  const operational = useOperationalDashboard();
  const executive = useExecutiveDashboard();

  if (operational.isLoading || executive.isLoading) {
    return (
      <div className="grid grid-cols-1 gap-4 lg:grid-cols-4">
        {Array.from({ length: 4 }).map((_, index) => (
          <div key={index} className="h-36 animate-pulse rounded-lg bg-secondary-100" />
        ))}
      </div>
    );
  }

  if (operational.error || executive.error || !operational.data || !executive.data) {
    return (
      <div className="rounded-md bg-red-50 p-4 text-sm text-red-700" role="alert">
        Failed to load procurement health overview. Please try again.
      </div>
    );
  }

  const sections = buildHealthSections(operational.data, executive.data);
  const lastUpdated = mostRecentDate(operational.data.last_updated, executive.data.last_updated);

  return (
    <section className="space-y-3" aria-label="Procurement health overview">
      <div className="flex flex-col gap-1 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h2 className="text-xl font-semibold text-secondary-900">Procurement Health</h2>
          <p className="text-sm text-secondary-500">
            Competition, cycle health, integrity risk, and financial control.
          </p>
        </div>
        {lastUpdated && (
          <p className="text-xs text-secondary-500">
            Last updated: {formatDateTime(lastUpdated)}
          </p>
        )}
      </div>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-4">
        {sections.map((section) => (
          <HealthCard key={section.title} section={section} />
        ))}
      </div>
    </section>
  );
}

function HealthCard({ section }: { section: HealthSection }) {
  const styles = toneStyles[section.tone];

  return (
    <Card className={`${styles.border} ${styles.bg}`}>
      <CardContent className="space-y-4 p-4">
        <div className="flex items-start justify-between gap-3">
          <div>
            <p className="text-sm font-semibold text-secondary-900">{section.title}</p>
            <p className={`mt-1 text-xs font-medium ${styles.text}`}>{section.summary}</p>
          </div>
          <span className={`mt-1 h-2.5 w-2.5 rounded-full ${styles.dot}`} aria-hidden="true" />
        </div>

        <dl className="space-y-2">
          {section.metrics.map((metric) => {
            const metricStyle = toneStyles[metric.tone];
            return (
              <div key={metric.label} className="flex items-center justify-between gap-3">
                <dt className="text-xs text-secondary-500">{metric.label}</dt>
                <dd className={`text-sm font-semibold ${metricStyle.text}`}>{metric.value}</dd>
              </div>
            );
          })}
        </dl>
      </CardContent>
    </Card>
  );
}

function buildHealthSections(
  operational: OperationalDashboard | undefined,
  executive: ExecutiveDashboard | undefined,
): HealthSection[] {
  if (!operational || !executive) {
    return [];
  }

  const competitionTone = worstTone([
    toneForMaximum(executive.direct_appointment_ratio, 20, 35),
    toneForMaximum(executive.single_bidder_ratio, 30, 50),
    toneForMinimum(operational.vendor_response_rate, 70, 50),
  ]);

  const processTone = worstTone([
    toneForMaximum(operational.rfq_overdue_count, 0, 3),
    toneForMaximum(operational.po_pending_issuance_count, 3, 10),
    toneForMaximum(operational.invoice_pending_verification_count, 3, 10),
  ]);

  const integrityTone = worstTone([
    toneForMaximum(executive.fraud_red_flags.total_active, 0, 3),
    toneForMaximum(executive.vendor_concentration_risks.length, 0, 3),
    toneForMaximum(operational.vendor_document_expiry_count, 0, 5),
  ]);

  const financialTone = worstTone([
    toneForNegative(executive.cost_savings),
    toneForMaximum(executive.procurement_cycle_time_days, 21, 45),
  ]);

  return [
    {
      title: 'Competition',
      summary: labelForTone(competitionTone),
      tone: competitionTone,
      metrics: [
        {
          label: 'Vendor response',
          value: `${operational.vendor_response_rate.toFixed(1)}%`,
          tone: toneForMinimum(operational.vendor_response_rate, 70, 50),
        },
        {
          label: 'Direct appointment',
          value: `${executive.direct_appointment_ratio.toFixed(1)}%`,
          tone: toneForMaximum(executive.direct_appointment_ratio, 20, 35),
        },
        {
          label: 'Single bidder',
          value: `${executive.single_bidder_ratio.toFixed(1)}%`,
          tone: toneForMaximum(executive.single_bidder_ratio, 30, 50),
        },
      ],
    },
    {
      title: 'Process Flow',
      summary: labelForTone(processTone),
      tone: processTone,
      metrics: [
        {
          label: 'RFQs active',
          value: String(operational.rfq_active_count),
          tone: 'neutral',
        },
        {
          label: 'RFQs overdue',
          value: String(operational.rfq_overdue_count),
          tone: toneForMaximum(operational.rfq_overdue_count, 0, 3),
        },
        {
          label: 'PO / invoice backlog',
          value: `${operational.po_pending_issuance_count} / ${operational.invoice_pending_verification_count}`,
          tone: worstTone([
            toneForMaximum(operational.po_pending_issuance_count, 3, 10),
            toneForMaximum(operational.invoice_pending_verification_count, 3, 10),
          ]),
        },
      ],
    },
    {
      title: 'Integrity',
      summary: labelForTone(integrityTone),
      tone: integrityTone,
      metrics: [
        {
          label: 'Active fraud flags',
          value: String(executive.fraud_red_flags.total_active),
          tone: toneForMaximum(executive.fraud_red_flags.total_active, 0, 3),
        },
        {
          label: 'Concentration risks',
          value: String(executive.vendor_concentration_risks.length),
          tone: toneForMaximum(executive.vendor_concentration_risks.length, 0, 3),
        },
        {
          label: 'Docs expiring',
          value: String(operational.vendor_document_expiry_count),
          tone: toneForMaximum(operational.vendor_document_expiry_count, 0, 5),
        },
      ],
    },
    {
      title: 'Financial Control',
      summary: labelForTone(financialTone),
      tone: financialTone,
      metrics: [
        {
          label: 'Cost savings',
          value: formatCurrency(executive.cost_savings),
          tone: toneForNegative(executive.cost_savings),
        },
        {
          label: 'Cycle time',
          value: `${executive.procurement_cycle_time_days.toFixed(0)} days`,
          tone: toneForMaximum(executive.procurement_cycle_time_days, 21, 45),
        },
        {
          label: 'Projects tracked',
          value: String(executive.total_procurement_by_project.length),
          tone: 'neutral',
        },
      ],
    },
  ];
}

function toneForMaximum(value: number, watchAt: number, riskAt: number): HealthTone {
  if (value >= riskAt) return 'risk';
  if (value > watchAt) return 'watch';
  return 'good';
}

function toneForMinimum(value: number, goodAt: number, riskBelow: number): HealthTone {
  if (value < riskBelow) return 'risk';
  if (value < goodAt) return 'watch';
  return 'good';
}

function toneForNegative(value: number): HealthTone {
  if (value < 0) return 'risk';
  if (value === 0) return 'neutral';
  return 'good';
}

function worstTone(tones: HealthTone[]): HealthTone {
  if (tones.includes('risk')) return 'risk';
  if (tones.includes('watch')) return 'watch';
  if (tones.includes('good')) return 'good';
  return 'neutral';
}

function labelForTone(tone: HealthTone): string {
  switch (tone) {
    case 'good':
      return 'Healthy';
    case 'watch':
      return 'Needs attention';
    case 'risk':
      return 'High risk';
    case 'neutral':
      return 'No signal';
  }
}

function formatCurrency(value: number): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(value);
}

function mostRecentDate(...dates: string[]): string | undefined {
  const timestamps = dates
    .map((date) => new Date(date).getTime())
    .filter((timestamp) => Number.isFinite(timestamp));

  if (timestamps.length === 0) {
    return undefined;
  }

  return new Date(Math.max(...timestamps)).toISOString();
}
