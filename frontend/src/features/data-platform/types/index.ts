export interface DataPlatformDashboard {
  cacheEntries: number;
  activeSubscriptions: number;
  openFindings: number;
  criticalFindings: number;
  performanceSamples: number;
  benchmarkMetrics: number;
}

export interface ReportCacheEntry {
  id: string;
  cacheKey: string;
  reportType: string;
  filterHash: string;
  payload: Record<string, unknown>;
  expiresAt: string;
  generatedAt: string;
  generatedBy?: string;
}

export interface ReportSubscription {
  id: string;
  subscriptionKey: string;
  reportType: string;
  deliveryChannel: 'email' | 'in_app' | 'webhook';
  recipients: unknown[];
  filterJson: Record<string, unknown>;
  scheduleCron: string;
  isActive: boolean;
  nextRunAt?: string;
  createdBy?: string;
  createdAt: string;
}

export interface DataQualityFinding {
  id: string;
  findingKey: string;
  entityType: string;
  entityId?: string;
  ruleName: string;
  severity: 'info' | 'warning' | 'critical';
  status: 'open' | 'acknowledged' | 'resolved' | 'dismissed';
  description: string;
  recommendedAction?: string;
  detectedAt: string;
}

export interface QueryPerformanceSample {
  id: string;
  queryKey: string;
  routePath: string;
  durationMs: number;
  rowCount: number;
  cacheHit: boolean;
  sampledAt: string;
}

export interface BenchmarkMetric {
  id: string;
  benchmarkKey: string;
  metricName: string;
  category?: string;
  benchmarkValue: number;
  source: string;
  effectiveFrom: string;
  effectiveTo?: string;
  createdAt: string;
}
