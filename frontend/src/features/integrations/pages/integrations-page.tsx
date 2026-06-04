import { useState } from 'react';
import type { ReactNode } from 'react';
import { Button, Card, CardContent, Input, Select } from '@/components/ui';
import {
  useCreateIntegrationJob,
  useCreateSyncRun,
  useIntegrationConnectors,
  useIntegrationDashboard,
  useIntegrationJobs,
  useIntegrationWebhooks,
  useMasterDataSyncRuns,
  useSupplierNetworkMessages,
  useUpsertConnector,
  useUpsertWebhook,
} from '../hooks/use-integrations';

const emptyDashboard = {
  activeConnectors: 0,
  queuedJobs: 0,
  failedJobs: 0,
  activeWebhooks: 0,
  recentSyncRuns: 0,
  queuedSupplierMessages: 0,
};

export function IntegrationsPage() {
  const dashboard = useIntegrationDashboard();
  const connectors = useIntegrationConnectors();
  const jobs = useIntegrationJobs();
  const webhooks = useIntegrationWebhooks();
  const syncRuns = useMasterDataSyncRuns();
  const supplierMessages = useSupplierNetworkMessages();
  const metrics = Array.isArray(dashboard.data) ? emptyDashboard : dashboard.data ?? emptyDashboard;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold text-secondary-900">Integrations</h1>
        <p className="text-sm text-secondary-600">Connector registry, outbound jobs, webhooks, master-data sync, and supplier-network message monitoring.</p>
      </div>

      <div className="grid gap-4 md:grid-cols-3 xl:grid-cols-6">
        <Metric label="Connectors" value={metrics.activeConnectors} />
        <Metric label="Queued jobs" value={metrics.queuedJobs} />
        <Metric label="Failed jobs" value={metrics.failedJobs} />
        <Metric label="Webhooks" value={metrics.activeWebhooks} />
        <Metric label="Sync runs" value={metrics.recentSyncRuns} />
        <Metric label="Network queue" value={metrics.queuedSupplierMessages} />
      </div>

      <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_420px]">
        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Connectors</h2>
            <div className="mt-4 overflow-x-auto">
              <table className="min-w-full divide-y divide-secondary-200 text-sm">
                <thead>
                  <tr className="text-left text-xs uppercase tracking-wide text-secondary-500">
                    <th className="py-2 pr-4">Key</th>
                    <th className="py-2 pr-4">Type</th>
                    <th className="py-2 pr-4">Status</th>
                    <th className="py-2">Health</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-secondary-100">
                  {(connectors.data ?? []).map((connector) => (
                    <tr key={connector.id}>
                      <td className="py-3 pr-4">
                        <p className="font-medium text-secondary-900">{connector.displayName}</p>
                        <p className="font-mono text-xs text-secondary-500">{connector.connectorKey}</p>
                      </td>
                      <td className="py-3 pr-4">{connector.connectorType}</td>
                      <td className="py-3 pr-4">{connector.status}</td>
                      <td className="py-3">{connector.lastHealthStatus}</td>
                    </tr>
                  ))}
                  {connectors.data?.length === 0 && (
                    <tr>
                      <td className="py-6 text-center text-secondary-500" colSpan={4}>No connectors configured.</td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>
          </CardContent>
        </Card>

        <IntegrationActions firstConnectorId={connectors.data?.[0]?.id} />
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <ListPanel title="Integration Jobs" empty="No integration jobs queued.">
          {(jobs.data ?? []).map((job) => (
            <PanelItem key={job.id} title={job.jobKey} detail={`${job.jobType} / ${job.status} / attempts ${job.attempts}`} />
          ))}
        </ListPanel>

        <ListPanel title="Webhooks" empty="No webhooks configured.">
          {(webhooks.data ?? []).map((webhook) => (
            <PanelItem key={webhook.id} title={webhook.webhookKey} detail={`${webhook.eventType} / ${webhook.targetUrl}`} />
          ))}
        </ListPanel>
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <ListPanel title="Master Data Sync" empty="No sync runs found.">
          {(syncRuns.data ?? []).map((run) => (
            <PanelItem key={run.id} title={run.syncType} detail={`${run.direction} / ${run.status} / failed ${run.recordsFailed}`} />
          ))}
        </ListPanel>

        <ListPanel title="Supplier Network Messages" empty="No supplier-network messages found.">
          {(supplierMessages.data ?? []).map((message) => (
            <PanelItem key={message.id} title={message.messageType} detail={`${message.direction} / ${message.status}`} />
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

function IntegrationActions({ firstConnectorId }: { firstConnectorId: string | undefined }) {
  const [connectorKey, setConnectorKey] = useState('tax-einvoice-default');
  const [displayName, setDisplayName] = useState('Tax E-Invoice Connector');
  const [connectorType, setConnectorType] = useState('tax');
  const [jobKey, setJobKey] = useState('manual-integration-job');
  const [webhookKey, setWebhookKey] = useState('procurement-webhook');

  const upsertConnector = useUpsertConnector();
  const createJob = useCreateIntegrationJob();
  const upsertWebhook = useUpsertWebhook();
  const createSyncRun = useCreateSyncRun();

  return (
    <Card>
      <CardContent className="p-6">
        <h2 className="text-base font-semibold text-secondary-900">Integration Actions</h2>
        <div className="mt-4 space-y-4">
          <section className="space-y-3">
            <h3 className="text-sm font-semibold text-secondary-900">Connector</h3>
            <Input label="Connector key" value={connectorKey} onChange={(event) => setConnectorKey(event.target.value)} />
            <Input label="Display name" value={displayName} onChange={(event) => setDisplayName(event.target.value)} />
            <Select
              label="Type"
              value={connectorType}
              onChange={(event) => setConnectorType(event.target.value)}
              options={[
                { value: 'erp', label: 'ERP' },
                { value: 'tax', label: 'Tax' },
                { value: 'bank', label: 'Bank' },
                { value: 'supplier_network', label: 'Supplier network' },
                { value: 'webhook', label: 'Webhook' },
              ]}
            />
            <Button type="button" variant="outline" disabled={!connectorKey || !displayName} isLoading={upsertConnector.isPending} onClick={() => upsertConnector.mutate({ connectorKey, displayName, connectorType })}>
              Save Connector
            </Button>
          </section>

          <section className="space-y-3 border-t border-secondary-200 pt-4">
            <h3 className="text-sm font-semibold text-secondary-900">Job</h3>
            <Input label="Job key" value={jobKey} onChange={(event) => setJobKey(event.target.value)} />
            <Button type="button" variant="outline" disabled={!firstConnectorId || !jobKey} isLoading={createJob.isPending} onClick={() => firstConnectorId && createJob.mutate({ connectorId: firstConnectorId, jobKey, jobType: 'manual_test' })}>
              Queue Job
            </Button>
          </section>

          <section className="space-y-3 border-t border-secondary-200 pt-4">
            <h3 className="text-sm font-semibold text-secondary-900">Webhook</h3>
            <Input label="Webhook key" value={webhookKey} onChange={(event) => setWebhookKey(event.target.value)} />
            <Button type="button" variant="outline" disabled={!webhookKey} isLoading={upsertWebhook.isPending} onClick={() => upsertWebhook.mutate({ webhookKey, eventType: 'procurement.changed', targetUrl: 'https://example.com/webhook' })}>
              Save Webhook
            </Button>
          </section>

          <section className="space-y-3 border-t border-secondary-200 pt-4">
            <h3 className="text-sm font-semibold text-secondary-900">Master Data Sync</h3>
            <Button type="button" variant="outline" disabled={!firstConnectorId} isLoading={createSyncRun.isPending} onClick={() => firstConnectorId && createSyncRun.mutate({ connectorId: firstConnectorId, syncType: 'vendors' })}>
              Start Vendor Sync
            </Button>
          </section>
        </div>
      </CardContent>
    </Card>
  );
}
