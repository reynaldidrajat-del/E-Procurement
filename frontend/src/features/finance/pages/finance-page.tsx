import { useState } from 'react';
import { Button, Card, CardContent, Input, Select } from '@/components/ui';
import {
  useCreatePaymentProposal,
  useCreatePaymentRun,
  useFinanceDashboard,
  useFinanceTolerances,
  useIntegrationEvents,
  useInvoiceExceptions,
  usePaymentProposals,
  usePaymentRuns,
  usePostInvoiceToAP,
  useUpsertFinanceTolerance,
} from '../hooks/use-finance';

const emptyDashboard = {
  touchlessInvoiceRate: 0,
  matchExceptionRate: 0,
  paymentOnTimeRate: 0,
  apPending: 0,
  apPostingFailures: 0,
  openInvoiceExceptions: 0,
  pendingPaymentProposals: 0,
};

const toleranceOptions = [
  { value: 'quantity', label: 'Quantity' },
  { value: 'price', label: 'Price' },
  { value: 'tax', label: 'Tax' },
  { value: 'freight', label: 'Freight' },
  { value: 'retention', label: 'Retention' },
  { value: 'progress_claim', label: 'Progress claim' },
];

export function FinancePage() {
  const dashboard = useFinanceDashboard();
  const exceptions = useInvoiceExceptions();
  const proposals = usePaymentProposals();
  const paymentRuns = usePaymentRuns();
  const events = useIntegrationEvents();
  const metrics = Array.isArray(dashboard.data) ? emptyDashboard : dashboard.data ?? emptyDashboard;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold text-secondary-900">Finance Integration</h1>
        <p className="text-sm text-secondary-600">AP posting, tax, tolerances, payment proposals, remittances, and ERP integration monitoring.</p>
      </div>

      <div className="grid gap-4 md:grid-cols-3 xl:grid-cols-7">
        <Metric label="Touchless" value={`${metrics.touchlessInvoiceRate}%`} />
        <Metric label="Exceptions" value={`${metrics.matchExceptionRate}%`} />
        <Metric label="On-time pay" value={`${metrics.paymentOnTimeRate}%`} />
        <Metric label="AP pending" value={metrics.apPending} />
        <Metric label="AP failures" value={metrics.apPostingFailures} />
        <Metric label="Open issues" value={metrics.openInvoiceExceptions} />
        <Metric label="Proposals" value={metrics.pendingPaymentProposals} />
      </div>

      <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_420px]">
        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Invoice Exception Workbench</h2>
            <div className="mt-4 overflow-x-auto">
              <table className="min-w-full divide-y divide-secondary-200 text-sm">
                <thead>
                  <tr className="text-left text-xs uppercase tracking-wide text-secondary-500">
                    <th className="py-2 pr-4">Invoice</th>
                    <th className="py-2 pr-4">Issue</th>
                    <th className="py-2 pr-4">Status</th>
                    <th className="py-2">Amount</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-secondary-100">
                  {(exceptions.data ?? []).map((item) => (
                    <tr key={item.invoiceId}>
                      <td className="py-3 pr-4">
                        <p className="font-medium text-secondary-900">{item.invoiceNumber}</p>
                        <p className="font-mono text-xs text-secondary-500">{item.vendorId}</p>
                      </td>
                      <td className="py-3 pr-4">{item.issue}</td>
                      <td className="py-3 pr-4">{item.status} / {item.matchStatus}</td>
                      <td className="py-3">{formatCurrency(item.amount)}</td>
                    </tr>
                  ))}
                  {exceptions.data?.length === 0 && (
                    <tr>
                      <td className="py-6 text-center text-secondary-500" colSpan={4}>No invoice exceptions found.</td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>
          </CardContent>
        </Card>

        <FinanceActions />
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Payment Proposals</h2>
            <div className="mt-4 space-y-3">
              {(proposals.data ?? []).map((proposal) => (
                <div key={proposal.id} className="rounded-md border border-secondary-200 p-3">
                  <div className="flex items-center justify-between gap-3">
                    <p className="font-medium text-secondary-900">{proposal.proposalNumber}</p>
                    <span className="text-sm text-secondary-500">{formatCurrency(proposal.totalAmount)}</span>
                  </div>
                  <p className="text-sm text-secondary-500">{proposal.status} / due by {proposal.dueOnOrBefore}</p>
                </div>
              ))}
              {proposals.data?.length === 0 && <p className="text-sm text-secondary-500">No payment proposals found.</p>}
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Payment Runs</h2>
            <div className="mt-4 space-y-3">
              {(paymentRuns.data ?? []).map((run) => (
                <div key={run.id} className="rounded-md border border-secondary-200 p-3">
                  <div className="flex items-center justify-between gap-3">
                    <p className="font-medium text-secondary-900">{run.runNumber}</p>
                    <span className="text-sm text-secondary-500">{formatCurrency(run.totalAmount)}</span>
                  </div>
                  <p className="text-sm text-secondary-500">{run.status} {run.bankReference ? `/ ${run.bankReference}` : ''}</p>
                </div>
              ))}
              {paymentRuns.data?.length === 0 && <p className="text-sm text-secondary-500">No payment runs found.</p>}
            </div>
          </CardContent>
        </Card>
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <TolerancePanel />
        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Integration Audit & Retry Queue</h2>
            <div className="mt-4 space-y-3">
              {(events.data ?? []).slice(0, 8).map((event) => (
                <div key={event.id} className="rounded-md border border-secondary-200 p-3">
                  <div className="flex items-center justify-between gap-3">
                    <p className="font-medium text-secondary-900">{event.eventType}</p>
                    <span className="rounded-full bg-secondary-100 px-2 py-0.5 text-xs font-medium capitalize text-secondary-700">{event.status}</span>
                  </div>
                  <p className="font-mono text-xs text-secondary-500">{event.idempotencyKey}</p>
                  {event.lastError && <p className="mt-1 text-sm text-red-600">{event.lastError}</p>}
                </div>
              ))}
              {events.data?.length === 0 && <p className="text-sm text-secondary-500">No integration events found.</p>}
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

function FinanceActions() {
  const [invoiceId, setInvoiceId] = useState('');
  const [idempotencyKey, setIdempotencyKey] = useState('');
  const [proposalDueDate, setProposalDueDate] = useState('');
  const [proposalVendorId, setProposalVendorId] = useState('');
  const [proposalId, setProposalId] = useState('');
  const [bankReference, setBankReference] = useState('');
  const postAP = usePostInvoiceToAP();
  const createProposal = useCreatePaymentProposal();
  const createRun = useCreatePaymentRun();

  return (
    <Card>
      <CardContent className="p-6">
        <h2 className="text-base font-semibold text-secondary-900">Finance Actions</h2>
        <div className="mt-4 space-y-4">
          <section className="space-y-3">
            <h3 className="text-sm font-semibold text-secondary-900">AP Posting</h3>
            <Input label="Invoice ID" value={invoiceId} onChange={(event) => setInvoiceId(event.target.value)} />
            <Input label="Idempotency key" value={idempotencyKey} onChange={(event) => setIdempotencyKey(event.target.value)} />
            <Button type="button" variant="outline" disabled={!invoiceId || !idempotencyKey} isLoading={postAP.isPending} onClick={() => postAP.mutate({ invoiceId, idempotencyKey })}>
              Post to AP
            </Button>
          </section>

          <section className="space-y-3 border-t border-secondary-200 pt-4">
            <h3 className="text-sm font-semibold text-secondary-900">Payment Proposal</h3>
            <Input label="Vendor ID" value={proposalVendorId} onChange={(event) => setProposalVendorId(event.target.value)} />
            <Input label="Due on or before" type="date" value={proposalDueDate} onChange={(event) => setProposalDueDate(event.target.value)} />
            <Button
              type="button"
              variant="outline"
              disabled={!proposalDueDate}
              isLoading={createProposal.isPending}
              onClick={() => createProposal.mutate({ dueOnOrBefore: proposalDueDate, ...(proposalVendorId ? { vendorId: proposalVendorId } : {}) })}
            >
              Create Proposal
            </Button>
          </section>

          <section className="space-y-3 border-t border-secondary-200 pt-4">
            <h3 className="text-sm font-semibold text-secondary-900">Payment Run</h3>
            <Input label="Proposal ID" value={proposalId} onChange={(event) => setProposalId(event.target.value)} />
            <Input label="Bank reference" value={bankReference} onChange={(event) => setBankReference(event.target.value)} />
            <Button
              type="button"
              variant="outline"
              disabled={!proposalId}
              isLoading={createRun.isPending}
              onClick={() => createRun.mutate({ proposalId, ...(bankReference ? { bankReference } : {}) })}
            >
              Create Payment Run
            </Button>
          </section>
        </div>
      </CardContent>
    </Card>
  );
}

function TolerancePanel() {
  const tolerances = useFinanceTolerances();
  const upsertTolerance = useUpsertFinanceTolerance();
  const [toleranceType, setToleranceType] = useState('price');
  const [percentTolerance, setPercentTolerance] = useState('0');
  const [amountTolerance, setAmountTolerance] = useState('0');

  return (
    <Card>
      <CardContent className="p-6">
        <h2 className="text-base font-semibold text-secondary-900">Tolerance Configuration</h2>
        <div className="mt-4 grid gap-3 md:grid-cols-4">
          <Select label="Type" options={toleranceOptions} value={toleranceType} onChange={(event) => setToleranceType(event.target.value)} />
          <Input label="Percent" type="number" value={percentTolerance} onChange={(event) => setPercentTolerance(event.target.value)} />
          <Input label="Amount" type="number" value={amountTolerance} onChange={(event) => setAmountTolerance(event.target.value)} />
          <div className="flex items-end">
            <Button
              type="button"
              className="w-full"
              isLoading={upsertTolerance.isPending}
              onClick={() => upsertTolerance.mutate({
                toleranceType,
                percentTolerance: Number(percentTolerance),
                amountTolerance: Number(amountTolerance),
              })}
            >
              Save
            </Button>
          </div>
        </div>
        <div className="mt-4 grid gap-3 md:grid-cols-2">
          {(tolerances.data ?? []).map((tolerance) => (
            <div key={tolerance.id} className="rounded-md bg-secondary-50 p-3 text-sm">
              <p className="font-medium capitalize text-secondary-900">{tolerance.toleranceType.replace('_', ' ')}</p>
              <p className="text-secondary-500">{tolerance.percentTolerance}% / {formatCurrency(tolerance.amountTolerance)}</p>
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
