import { Card, CardHeader, CardTitle, CardContent, Badge } from '@/components/ui';
import { useVendorRiskScore } from '../hooks/use-fraud';
import {
  RISK_LEVEL_CONFIG,
  RISK_PARAMETER_LABELS,
  type RiskLevel,
  type RiskParameters,
  type VendorRiskScore,
} from '../types';

interface VendorRiskScoreDisplayProps {
  vendorId: string;
  compact?: boolean;
}

/**
 * Vendor Risk Score Display (Req 18.4, 18.5)
 * Shows vendor risk score with parameter breakdown and risk level classification.
 */
export function VendorRiskScoreDisplay({
  vendorId,
  compact,
}: VendorRiskScoreDisplayProps) {
  const { data: riskData, isLoading, error } = useVendorRiskScore(vendorId);

  if (isLoading) {
    return (
      <div className="animate-pulse">
        <div className="h-20 rounded-lg bg-secondary-100" />
      </div>
    );
  }

  if (error) {
    return (
      <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
        Failed to load vendor risk score.
      </div>
    );
  }

  if (!riskData) {
    return (
      <span className="text-xs text-secondary-400 italic">No risk data</span>
    );
  }

  if (compact) {
    return <CompactRiskScore riskData={riskData} />;
  }

  return <FullRiskScoreCard riskData={riskData} />;
}

// --- Compact display for inline use ---

function CompactRiskScore({ riskData }: { riskData: VendorRiskScore }) {
  const config = RISK_LEVEL_CONFIG[riskData.risk_level];

  return (
    <div className="inline-flex items-center gap-2 rounded-md border border-secondary-200 bg-secondary-50 px-3 py-1.5">
      <RiskScoreGauge score={riskData.risk_score} level={riskData.risk_level} size="sm" />
      <div>
        <span className={`text-sm font-semibold ${config.color}`}>
          {riskData.risk_score}/100
        </span>
        <Badge
          variant={getRiskBadgeVariant(riskData.risk_level)}
          size="sm"
          className="ml-2"
        >
          {config.label}
        </Badge>
      </div>
    </div>
  );
}

// --- Full card display ---

function FullRiskScoreCard({ riskData }: { riskData: VendorRiskScore }) {
  const config = RISK_LEVEL_CONFIG[riskData.risk_level];

  return (
    <Card>
      <CardHeader>
        <div className="flex items-center justify-between">
          <CardTitle>Vendor Risk Score</CardTitle>
          <Badge variant={getRiskBadgeVariant(riskData.risk_level)}>
            {config.label} ({config.range})
          </Badge>
        </div>
      </CardHeader>
      <CardContent>
        <div className="space-y-6">
          {/* Score Overview */}
          <div className="flex items-center gap-6">
            <RiskScoreGauge score={riskData.risk_score} level={riskData.risk_level} size="lg" />
            <div>
              <p className="text-sm text-secondary-500">Overall Risk Score</p>
              <p className={`text-3xl font-bold ${config.color}`}>
                {riskData.risk_score}
                <span className="text-lg text-secondary-400">/100</span>
              </p>
              <p className="text-xs text-secondary-500 mt-1">
                {riskData.vendor_name}
              </p>
            </div>
          </div>

          {/* Parameter Breakdown */}
          <div>
            <p className="text-sm font-medium text-secondary-700 mb-3">
              Parameter Breakdown
            </p>
            <div className="space-y-2">
              {(Object.keys(RISK_PARAMETER_LABELS) as Array<keyof RiskParameters>).map(
                (param) => (
                  <ParameterBar
                    key={param}
                    label={RISK_PARAMETER_LABELS[param]}
                    value={riskData.parameters[param]}
                  />
                ),
              )}
            </div>
          </div>

          {/* Risk Level Legend */}
          <div className="rounded-lg bg-secondary-50 p-3">
            <p className="text-xs font-medium text-secondary-600 mb-2">
              Risk Level Classification
            </p>
            <div className="grid grid-cols-2 gap-2 md:grid-cols-4">
              {(['low', 'medium', 'high', 'restricted'] as const).map((level) => {
                const levelConfig = RISK_LEVEL_CONFIG[level];
                const isActive = level === riskData.risk_level;
                return (
                  <div
                    key={level}
                    className={`rounded px-2 py-1 text-center text-xs ${
                      isActive
                        ? `${levelConfig.bgColor} ${levelConfig.color} font-semibold ring-1 ring-current`
                        : 'bg-white text-secondary-500'
                    }`}
                  >
                    <p>{levelConfig.label}</p>
                    <p className="text-[10px]">{levelConfig.range}</p>
                  </div>
                );
              })}
            </div>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}

// --- Parameter bar ---

function ParameterBar({ label, value }: { label: string; value: number }) {
  const barColor = getBarColor(value);

  return (
    <div className="flex items-center gap-3">
      <span className="w-40 text-xs text-secondary-600 truncate" title={label}>
        {label}
      </span>
      <div className="flex-1 h-2 rounded-full bg-secondary-100">
        <div
          className={`h-2 rounded-full transition-all ${barColor}`}
          style={{ width: `${Math.min(100, Math.max(0, value))}%` }}
        />
      </div>
      <span className={`w-8 text-right text-xs font-medium ${getScoreTextColor(value)}`}>
        {Math.round(value)}
      </span>
    </div>
  );
}

// --- Risk Score Gauge ---

function RiskScoreGauge({
  score,
  level,
  size,
}: {
  score: number;
  level: RiskLevel;
  size: 'sm' | 'lg';
}) {
  const config = RISK_LEVEL_CONFIG[level];
  const dimensions = size === 'lg' ? 'h-16 w-16' : 'h-8 w-8';
  const textSize = size === 'lg' ? 'text-lg' : 'text-xs';
  const strokeWidth = size === 'lg' ? 4 : 3;
  const radius = size === 'lg' ? 28 : 12;
  const circumference = 2 * Math.PI * radius;
  const progress = (score / 100) * circumference;
  const viewBox = size === 'lg' ? '0 0 64 64' : '0 0 32 32';
  const center = size === 'lg' ? 32 : 16;

  return (
    <div className={`relative ${dimensions}`}>
      <svg className="h-full w-full -rotate-90" viewBox={viewBox}>
        <circle
          cx={center}
          cy={center}
          r={radius}
          fill="none"
          stroke="currentColor"
          strokeWidth={strokeWidth}
          className="text-secondary-200"
        />
        <circle
          cx={center}
          cy={center}
          r={radius}
          fill="none"
          stroke="currentColor"
          strokeWidth={strokeWidth}
          strokeDasharray={circumference}
          strokeDashoffset={circumference - progress}
          strokeLinecap="round"
          className={config.color}
        />
      </svg>
      {size === 'lg' && (
        <span className={`absolute inset-0 flex items-center justify-center ${textSize} font-bold ${config.color}`}>
          {score}
        </span>
      )}
    </div>
  );
}

// --- Helpers ---

function getRiskBadgeVariant(level: RiskLevel): 'success' | 'warning' | 'danger' | 'default' {
  switch (level) {
    case 'low':
      return 'success';
    case 'medium':
      return 'warning';
    case 'high':
    case 'restricted':
      return 'danger';
  }
}

function getBarColor(value: number): string {
  if (value >= 75) return 'bg-green-500';
  if (value >= 50) return 'bg-yellow-500';
  if (value >= 25) return 'bg-orange-500';
  return 'bg-red-500';
}

function getScoreTextColor(value: number): string {
  if (value >= 75) return 'text-green-600';
  if (value >= 50) return 'text-yellow-600';
  if (value >= 25) return 'text-orange-600';
  return 'text-red-600';
}
