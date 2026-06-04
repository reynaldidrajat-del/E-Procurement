import { useState } from 'react';
import type { ReactNode } from 'react';
import { Button, Card, CardContent, Input } from '@/components/ui';
import {
  useBenchmarkMetrics,
  useCreatePerformanceSample,
  useCreateQualityFinding,
  useDataPlatformDashboard,
  useDataQualityFindings,
  useQueryPerformanceSamples,
  useReportCacheEntries,
  useReportSubscriptions,
  useUpsertBenchmark,
  useUpsertReportSubscription,
} from '../hooks/use-data-platform';

const emptyDashboard = {
  cacheEntries: 0,
  activeSubscriptions: 0,
  openFindings: 0,
  criticalFindings: 0,
  performanceSamples: 0,
  benchmarkMetrics: 0,
};

export function DataPlatformPage() {
  const dashboard = useDataPlatformDashboard();
  const cacheEntries = useReportCacheEntries();
  const subscriptions = useReportSubscriptions();
  const findings = useDataQualityFindings();
  const samples = useQueryPerformanceSamples();
  const benchmarks = useBenchmarkMetrics();
  const metrics = Array.isArray(dashboard.data) ? emptyDashboard : dashboard.data ?? emptyDashboard;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold text-secondary-900">Data Platform</h1>
        <p className="text-sm text-secondary-600">Report cache, subscriptions, data-quality findings, query performance samples, and benchmark targets.</p>
      </div>

      <div className="grid gap-4 md:grid-cols-3 xl:grid-cols-6">
        <Metric label="Cache entries" value={metrics.cacheEntries} />
        <Metric label="Subscriptions" value={metrics.activeSubscriptions} />
        <Metric label="Open findings" value={metrics.openFindings} />
        <Metric label="Critical" value={metrics.criticalFindings} />
        <Metric label="Samples" value={metrics.performanceSamples} />
        <Metric label="Benchmarks" value={metrics.benchmarkMetrics} />
      </div>

      <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_420px]">
        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Data Quality Findings</h2>
            <div className="mt-4 overflow-x-auto">
              <table className="min-w-full divide-y divide-secondary-200 text-sm">
                <thead>
                  <tr className="text-left text-xs uppercase tracking-wide text-secondary-500">
                    <th className="py-2 pr-4">Rule</th>
                    <th className="py-2 pr-4">Entity</th>
                    <th className="py-2 pr-4">Severity</th>
                    <th className="py-2">Status</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-secondary-100">
                  {(findings.data ?? []).map((finding) => (
                    <tr key={finding.id}>
                      <td className="py-3 pr-4">
                        <p className="font-medium text-secondary-900">{finding.ruleName}</p>
                        <p className="text-xs text-secondary-500">{finding.description}</p>
                      </td>
                      <td className="py-3 pr-4">{finding.entityType}</td>
                      <td className="py-3 pr-4">{finding.severity}</td>
                      <td className="py-3">{finding.status}</td>
                    </tr>
                  ))}
                  {findings.data?.length === 0 && (
                    <tr>
                      <td className="py-6 text-center text-secondary-500" colSpan={4}>No data-quality findings found.</td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>
          </CardContent>
        </Card>

        <DataPlatformActions />
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <ListPanel title="Report Subscriptions" empty="No report subscriptions configured.">
          {(subscriptions.data ?? []).map((subscription) => (
            <PanelItem key={subscription.id} title={subscription.subscriptionKey} detail={`${subscription.reportType} / ${subscription.scheduleCron}`} />
          ))}
        </ListPanel>

        <ListPanel title="Report Cache" empty="No report cache entries found.">
          {(cacheEntries.data ?? []).map((entry) => (
            <PanelItem key={entry.id} title={entry.cacheKey} detail={`${entry.reportType} / expires ${entry.expiresAt}`} />
          ))}
        </ListPanel>
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <ListPanel title="Query Performance" empty="No query performance samples found.">
          {(samples.data ?? []).map((sample) => (
            <PanelItem key={sample.id} title={sample.queryKey} detail={`${sample.routePath} / ${sample.durationMs} ms`} />
          ))}
        </ListPanel>

        <ListPanel title="Benchmark Metrics" empty="No benchmark metrics configured.">
          {(benchmarks.data ?? []).map((benchmark) => (
            <PanelItem key={benchmark.id} title={benchmark.metricName} detail={`${benchmark.benchmarkValue} / ${benchmark.source}`} />
          ))}
        </ListPanel>
      </div>
    </div>
  );
}

function Metric({ label, value }: { label: string; value: string | number }) {
  return (
    <Card>
      <CardContent className="p-4">
        <p className="text-xs font-medium uppercase tracking-wide text-secondary-500">{label}</p>
        <p className="mt-2 text-xl font-semibold text-secondary-900">{value}</p>
      </CardContent>
    </Card>
  );
}

function ListPanel({ title, empty, children }: { title: string; empty: string; children: ReactNode }) {
  const hasChildren = Array.isArray(children) ? children.length > 0 : Boolean(children);
  return (
    <Card>
      <CardContent className="p-6">
        <h2 className="text-base font-semibold text-secondary-900">{title}</h2>
        <div className="mt-4 space-y-3">
          {hasChildren ? children : <p className="text-sm text-secondary-500">{empty}</p>}
        </div>
      </CardContent>
    </Card>
  );
}

function PanelItem({ title, detail }: { title: string; detail: string }) {
  return (
    <div className="rounded-md border border-secondary-200 p-3">
      <p className="font-medium text-secondary-900">{title}</p>
      <p className="mt-1 text-sm text-secondary-500">{detail}</p>
    </div>
  );
}

function DataPlatformActions() {
  const [findingKey, setFindingKey] = useState('manual-quality-finding');
  const [description, setDescription] = useState('Manual data-quality review required.');
  const [subscriptionKey, setSubscriptionKey] = useState('weekly-executive-report');
  const [queryKey, setQueryKey] = useState('analytics.dashboard');
  const [durationMs, setDurationMs] = useState('250');
  const [benchmarkKey, setBenchmarkKey] = useState('classified-spend-target-custom');
  const [benchmarkValue, setBenchmarkValue] = useState('95');

  const createFinding = useCreateQualityFinding();
  const upsertSubscription = useUpsertReportSubscription();
  const createSample = useCreatePerformanceSample();
  const upsertBenchmark = useUpsertBenchmark();

  return (
    <Card>
      <CardContent className="p-6">
        <h2 className="text-base font-semibold text-secondary-900">Data Platform Actions</h2>
        <div className="mt-4 space-y-4">
          <section className="space-y-3">
            <h3 className="text-sm font-semibold text-secondary-900">Quality Finding</h3>
            <Input label="Finding key" value={findingKey} onChange={(event) => setFindingKey(event.target.value)} />
            <Input label="Description" value={description} onChange={(event) => setDescription(event.target.value)} />
            <Button type="button" variant="outline" disabled={!findingKey || !description} isLoading={createFinding.isPending} onClick={() => createFinding.mutate({
              findingKey,
              entityType: 'spend',
              ruleName: 'Manual completeness check',
              description,
            })}>
              Add Finding
            </Button>
          </section>

          <section className="space-y-3 border-t border-secondary-200 pt-4">
            <h3 className="text-sm font-semibold text-secondary-900">Report Subscription</h3>
            <Input label="Subscription key" value={subscriptionKey} onChange={(event) => setSubscriptionKey(event.target.value)} />
            <Button type="button" variant="outline" disabled={!subscriptionKey} isLoading={upsertSubscription.isPending} onClick={() => upsertSubscription.mutate({
              subscriptionKey,
              reportType: 'executive',
              scheduleCron: '0 8 * * 1',
            })}>
              Save Subscription
            </Button>
          </section>

          <section className="space-y-3 border-t border-secondary-200 pt-4">
            <h3 className="text-sm font-semibold text-secondary-900">Performance Sample</h3>
            <Input label="Query key" value={queryKey} onChange={(event) => setQueryKey(event.target.value)} />
            <Input label="Duration ms" type="number" value={durationMs} onChange={(event) => setDurationMs(event.target.value)} />
            <Button type="button" variant="outline" disabled={!queryKey} isLoading={createSample.isPending} onClick={() => createSample.mutate({
              queryKey,
              routePath: '/analytics/dashboard',
              durationMs: Number(durationMs),
            })}>
              Add Sample
            </Button>
          </section>

          <section className="space-y-3 border-t border-secondary-200 pt-4">
            <h3 className="text-sm font-semibold text-secondary-900">Benchmark</h3>
            <Input label="Benchmark key" value={benchmarkKey} onChange={(event) => setBenchmarkKey(event.target.value)} />
            <Input label="Target value" type="number" value={benchmarkValue} onChange={(event) => setBenchmarkValue(event.target.value)} />
            <Button type="button" variant="outline" disabled={!benchmarkKey} isLoading={upsertBenchmark.isPending} onClick={() => upsertBenchmark.mutate({
              benchmarkKey,
              metricName: 'classified_spend_percentage',
              benchmarkValue: Number(benchmarkValue),
            })}>
              Save Benchmark
            </Button>
          </section>
        </div>
      </CardContent>
    </Card>
  );
}
