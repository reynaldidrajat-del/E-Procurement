import { useState } from 'react';
import { Button, Card, CardContent, Input, Select } from '@/components/ui';
import {
  useAnalyticsDashboard,
  useClassifications,
  useCreateExportJob,
  useCreateSavingsPipelineItem,
  useExportJobs,
  useFraudBoard,
  useSavingsPipeline,
  useSpendCube,
  useUpsertClassification,
} from '../hooks/use-analytics';

const emptyDashboard = {
  classifiedSpendPercent: 0,
  spendUnderContract: 0,
  savingsRealized: 0,
  dataCompletenessScore: 0,
  openRedFlags: 0,
  topSupplierShare: 0,
};

const stageOptions = [
  { value: 'identified', label: 'Identified' },
  { value: 'negotiated', label: 'Negotiated' },
  { value: 'awarded', label: 'Awarded' },
  { value: 'realized', label: 'Realized' },
];

export function ControlTowerPage() {
  const dashboard = useAnalyticsDashboard();
  const spendCube = useSpendCube();
  const savings = useSavingsPipeline();
  const fraudBoard = useFraudBoard();
  const exportJobs = useExportJobs();
  const metrics = Array.isArray(dashboard.data) ? emptyDashboard : dashboard.data ?? emptyDashboard;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold text-secondary-900">Spend Control Tower</h1>
        <p className="text-sm text-secondary-600">Governance analytics, spend cube, category quality, savings, concentration, exports, and red flags.</p>
      </div>

      <div className="grid gap-4 md:grid-cols-3 xl:grid-cols-6">
        <Metric label="Classified spend" value={`${metrics.classifiedSpendPercent}%`} />
        <Metric label="Under contract" value={`${metrics.spendUnderContract}%`} />
        <Metric label="Savings realized" value={formatCurrency(metrics.savingsRealized)} />
        <Metric label="Data score" value={`${metrics.dataCompletenessScore}%`} />
        <Metric label="Open red flags" value={metrics.openRedFlags} />
        <Metric label="Top supplier" value={`${metrics.topSupplierShare}%`} />
      </div>

      <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_420px]">
        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Spend Cube</h2>
            <div className="mt-4 overflow-x-auto">
              <table className="min-w-full divide-y divide-secondary-200 text-sm">
                <thead>
                  <tr className="text-left text-xs uppercase tracking-wide text-secondary-500">
                    <th className="py-2 pr-4">Month</th>
                    <th className="py-2 pr-4">Category</th>
                    <th className="py-2 pr-4">Route</th>
                    <th className="py-2 pr-4">Status</th>
                    <th className="py-2">Amount</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-secondary-100">
                  {(spendCube.data ?? []).slice(0, 12).map((row) => (
                    <tr key={`${row.sourceType}-${row.sourceId}`}>
                      <td className="py-3 pr-4">{row.spendMonth}</td>
                      <td className="py-3 pr-4">{row.category}</td>
                      <td className="py-3 pr-4">{row.procurementRoute.replace('_', ' ')}</td>
                      <td className="py-3 pr-4">{row.status}</td>
                      <td className="py-3">{formatCurrency(row.amount)}</td>
                    </tr>
                  ))}
                  {spendCube.data?.length === 0 && (
                    <tr>
                      <td className="py-6 text-center text-secondary-500" colSpan={5}>No spend cube rows found.</td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>
          </CardContent>
        </Card>

        <ControlTowerActions />
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Savings Pipeline</h2>
            <div className="mt-4 space-y-3">
              {(savings.data ?? []).map((item) => (
                <div key={item.id} className="rounded-md border border-secondary-200 p-3">
                  <div className="flex items-center justify-between gap-3">
                    <p className="font-medium text-secondary-900">{item.category}</p>
                    <span className="text-sm text-secondary-500">{formatCurrency(item.savingsAmount)}</span>
                  </div>
                  <p className="text-sm capitalize text-secondary-500">{item.stage}</p>
                </div>
              ))}
              {savings.data?.length === 0 && <p className="text-sm text-secondary-500">No savings pipeline items found.</p>}
            </div>
          </CardContent>
        </Card>

        <ClassificationPanel />
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Fraud Investigation Board</h2>
            <div className="mt-4 space-y-3">
              {(fraudBoard.data ?? []).slice(0, 8).map((flag) => (
                <div key={flag.id} className="rounded-md border border-secondary-200 p-3">
                  <div className="flex items-center justify-between gap-3">
                    <p className="font-medium text-secondary-900">{flag.flagType.replace(/_/g, ' ')}</p>
                    <span className="rounded-full bg-secondary-100 px-2 py-0.5 text-xs font-medium capitalize text-secondary-700">{flag.severity}</span>
                  </div>
                  <p className="mt-1 text-sm text-secondary-600">{flag.description}</p>
                </div>
              ))}
              {fraudBoard.data?.length === 0 && <p className="text-sm text-secondary-500">No fraud flags found.</p>}
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Export Jobs</h2>
            <div className="mt-4 space-y-3">
              {(exportJobs.data ?? []).map((job) => (
                <div key={job.id} className="rounded-md border border-secondary-200 p-3">
                  <div className="flex items-center justify-between gap-3">
                    <p className="font-medium text-secondary-900">{job.exportType}</p>
                    <span className="text-sm text-secondary-500">{job.status}</span>
                  </div>
                  <p className="text-sm text-secondary-500">{job.rowCount} rows</p>
                </div>
              ))}
              {exportJobs.data?.length === 0 && <p className="text-sm text-secondary-500">No export jobs found.</p>}
            </div>
          </CardContent>
        </Card>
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

function ControlTowerActions() {
  const [category, setCategory] = useState('');
  const [stage, setStage] = useState('identified');
  const [baselineAmount, setBaselineAmount] = useState('');
  const [currentAmount, setCurrentAmount] = useState('');
  const createSavings = useCreateSavingsPipelineItem();
  const createExport = useCreateExportJob();

  return (
    <Card>
      <CardContent className="p-6">
        <h2 className="text-base font-semibold text-secondary-900">Control Actions</h2>
        <div className="mt-4 space-y-4">
          <section className="space-y-3">
            <h3 className="text-sm font-semibold text-secondary-900">Savings Pipeline</h3>
            <Input label="Category" value={category} onChange={(event) => setCategory(event.target.value)} />
            <Select label="Stage" options={stageOptions} value={stage} onChange={(event) => setStage(event.target.value)} />
            <Input label="Baseline amount" type="number" value={baselineAmount} onChange={(event) => setBaselineAmount(event.target.value)} />
            <Input label="Current amount" type="number" value={currentAmount} onChange={(event) => setCurrentAmount(event.target.value)} />
            <Button
              type="button"
              variant="outline"
              disabled={!category || !baselineAmount || !currentAmount}
              isLoading={createSavings.isPending}
              onClick={() => createSavings.mutate({
                category,
                stage,
                baselineAmount: Number(baselineAmount),
                currentAmount: Number(currentAmount),
              })}
            >
              Add Savings Item
            </Button>
          </section>

          <section className="space-y-3 border-t border-secondary-200 pt-4">
            <h3 className="text-sm font-semibold text-secondary-900">Async Export</h3>
            <div className="flex flex-wrap gap-2">
              <Button type="button" variant="outline" isLoading={createExport.isPending} onClick={() => createExport.mutate('ocds')}>OCDS Export</Button>
              <Button type="button" variant="outline" isLoading={createExport.isPending} onClick={() => createExport.mutate('spend_cube')}>Spend Cube</Button>
            </div>
          </section>
        </div>
      </CardContent>
    </Card>
  );
}

function ClassificationPanel() {
  const classifications = useClassifications();
  const upsert = useUpsertClassification();
  const [sourceCategory, setSourceCategory] = useState('');
  const [internalCategory, setInternalCategory] = useState('');
  const [unspscCode, setUnspscCode] = useState('');

  return (
    <Card>
      <CardContent className="p-6">
        <h2 className="text-base font-semibold text-secondary-900">UNSPSC Governance</h2>
        <div className="mt-4 grid gap-3 md:grid-cols-4">
          <Input label="Source" value={sourceCategory} onChange={(event) => setSourceCategory(event.target.value)} />
          <Input label="Internal category" value={internalCategory} onChange={(event) => setInternalCategory(event.target.value)} />
          <Input label="UNSPSC" value={unspscCode} onChange={(event) => setUnspscCode(event.target.value)} />
          <div className="flex items-end">
            <Button
              type="button"
              className="w-full"
              disabled={!sourceCategory || !internalCategory}
              isLoading={upsert.isPending}
              onClick={() => {
                const payload = {
                  sourceCategory,
                  internalCategory,
                  confidenceScore: 100,
                  status: 'approved',
                  ...(unspscCode ? { unspscCode } : {}),
                };
                upsert.mutate(payload);
              }}
            >
              Save
            </Button>
          </div>
        </div>
        <div className="mt-4 grid gap-3 md:grid-cols-2">
          {(classifications.data ?? []).map((item) => (
            <div key={item.id} className="rounded-md bg-secondary-50 p-3 text-sm">
              <p className="font-medium text-secondary-900">{item.sourceCategory}</p>
              <p className="text-secondary-500">{item.internalCategory} {item.unspscCode ? `/ ${item.unspscCode}` : ''}</p>
            </div>
          ))}
        </div>
      </CardContent>
    </Card>
  );
}

function formatCurrency(value: number): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(value);
}
