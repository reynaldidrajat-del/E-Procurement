import { useState } from 'react';
import { Button, Card, CardContent, Input, Select } from '@/components/ui';
import {
  useBackupRunbooks,
  useCreateOrganization,
  useCreateSIEMEvent,
  useEnterpriseOrganizations,
  useHardeningDashboard,
  useIdentityProviders,
  usePlatformSettings,
  useSIEMEvents,
  useUpsertIdentityProvider,
  useUpsertRunbook,
  useUpsertSetting,
} from '../hooks/use-platform';

const emptyDashboard = {
  organizationCount: 0,
  activeIdentityProviders: 0,
  pendingSiemEvents: 0,
  verifiedRunbooks: 0,
  auditAnchors: 0,
  securitySettings: 0,
};

export function PlatformHardeningPage() {
  const dashboard = useHardeningDashboard();
  const organizations = useEnterpriseOrganizations();
  const settings = usePlatformSettings();
  const providers = useIdentityProviders();
  const siemEvents = useSIEMEvents();
  const runbooks = useBackupRunbooks();
  const metrics = Array.isArray(dashboard.data) ? emptyDashboard : dashboard.data ?? emptyDashboard;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold text-secondary-900">Enterprise Hardening</h1>
        <p className="text-sm text-secondary-600">Organization hierarchy, SSO configuration, SIEM monitoring, backup runbooks, and environment controls.</p>
      </div>

      <div className="grid gap-4 md:grid-cols-3 xl:grid-cols-6">
        <Metric label="Organizations" value={metrics.organizationCount} />
        <Metric label="Active SSO" value={metrics.activeIdentityProviders} />
        <Metric label="Pending SIEM" value={metrics.pendingSiemEvents} />
        <Metric label="Verified DR" value={metrics.verifiedRunbooks} />
        <Metric label="Audit anchors" value={metrics.auditAnchors} />
        <Metric label="Security settings" value={metrics.securitySettings} />
      </div>

      <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_420px]">
        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Organization Hierarchy</h2>
            <div className="mt-4 overflow-x-auto">
              <table className="min-w-full divide-y divide-secondary-200 text-sm">
                <thead>
                  <tr className="text-left text-xs uppercase tracking-wide text-secondary-500">
                    <th className="py-2 pr-4">Code</th>
                    <th className="py-2 pr-4">Name</th>
                    <th className="py-2 pr-4">Type</th>
                    <th className="py-2">Country</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-secondary-100">
                  {(organizations.data ?? []).map((organization) => (
                    <tr key={organization.id}>
                      <td className="py-3 pr-4 font-mono text-xs text-secondary-600">{organization.code}</td>
                      <td className="py-3 pr-4 font-medium text-secondary-900">{organization.name}</td>
                      <td className="py-3 pr-4">{organization.orgType}</td>
                      <td className="py-3">{organization.countryCode}</td>
                    </tr>
                  ))}
                  {organizations.data?.length === 0 && (
                    <tr>
                      <td className="py-6 text-center text-secondary-500" colSpan={4}>No organizations configured.</td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>
          </CardContent>
        </Card>

        <HardeningActions />
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Identity Providers</h2>
            <div className="mt-4 space-y-3">
              {(providers.data ?? []).map((provider) => (
                <div key={provider.id} className="rounded-md border border-secondary-200 p-3">
                  <div className="flex items-center justify-between gap-3">
                    <p className="font-medium text-secondary-900">{provider.displayName}</p>
                    <span className="rounded-full bg-secondary-100 px-2 py-0.5 text-xs font-medium uppercase text-secondary-700">{provider.protocol}</span>
                  </div>
                  <p className="mt-1 text-sm text-secondary-500">{provider.status} / {provider.issuerUrl}</p>
                </div>
              ))}
              {providers.data?.length === 0 && <p className="text-sm text-secondary-500">No identity providers configured.</p>}
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Platform Settings</h2>
            <div className="mt-4 space-y-3">
              {(settings.data ?? []).map((setting) => (
                <div key={setting.id} className="rounded-md border border-secondary-200 p-3">
                  <div className="flex items-center justify-between gap-3">
                    <p className="font-medium text-secondary-900">{setting.settingKey}</p>
                    <span className="text-xs uppercase text-secondary-500">{setting.settingScope}</span>
                  </div>
                  <p className="mt-1 truncate font-mono text-xs text-secondary-500">{JSON.stringify(setting.settingValue)}</p>
                </div>
              ))}
              {settings.data?.length === 0 && <p className="text-sm text-secondary-500">No platform settings configured.</p>}
            </div>
          </CardContent>
        </Card>
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">SIEM Event Queue</h2>
            <div className="mt-4 space-y-3">
              {(siemEvents.data ?? []).slice(0, 8).map((event) => (
                <div key={event.id} className="rounded-md border border-secondary-200 p-3">
                  <div className="flex items-center justify-between gap-3">
                    <p className="font-medium text-secondary-900">{event.eventType}</p>
                    <span className="text-sm text-secondary-500">{event.severity} / {event.deliveryStatus}</span>
                  </div>
                  <p className="mt-1 text-xs text-secondary-500">{event.source}</p>
                </div>
              ))}
              {siemEvents.data?.length === 0 && <p className="text-sm text-secondary-500">No SIEM events queued.</p>}
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Backup and DR Runbooks</h2>
            <div className="mt-4 space-y-3">
              {(runbooks.data ?? []).map((runbook) => (
                <div key={runbook.id} className="rounded-md border border-secondary-200 p-3">
                  <div className="flex items-center justify-between gap-3">
                    <p className="font-medium text-secondary-900">{runbook.title}</p>
                    <span className="text-sm text-secondary-500">{runbook.verificationStatus}</span>
                  </div>
                  <p className="mt-1 text-xs text-secondary-500">{runbook.environment} / RPO {runbook.rpoMinutes}m / RTO {runbook.rtoMinutes}m</p>
                </div>
              ))}
              {runbooks.data?.length === 0 && <p className="text-sm text-secondary-500">No backup runbooks configured.</p>}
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

function HardeningActions() {
  const [orgCode, setOrgCode] = useState('');
  const [orgName, setOrgName] = useState('');
  const [providerKey, setProviderKey] = useState('');
  const [providerName, setProviderName] = useState('');
  const [issuerUrl, setIssuerUrl] = useState('');
  const [settingKey, setSettingKey] = useState('rate_limit.general');
  const [settingValue, setSettingValue] = useState('100');
  const [siemType, setSiemType] = useState('security_control_test');
  const [runbookKey, setRunbookKey] = useState('');
  const [runbookTitle, setRunbookTitle] = useState('');

  const createOrganization = useCreateOrganization();
  const upsertProvider = useUpsertIdentityProvider();
  const upsertSetting = useUpsertSetting();
  const createSIEMEvent = useCreateSIEMEvent();
  const upsertRunbook = useUpsertRunbook();

  return (
    <Card>
      <CardContent className="p-6">
        <h2 className="text-base font-semibold text-secondary-900">Admin Configuration</h2>
        <div className="mt-4 space-y-4">
          <section className="space-y-3">
            <h3 className="text-sm font-semibold text-secondary-900">Organization</h3>
            <Input label="Code" value={orgCode} onChange={(event) => setOrgCode(event.target.value)} />
            <Input label="Name" value={orgName} onChange={(event) => setOrgName(event.target.value)} />
            <Button
              type="button"
              variant="outline"
              disabled={!orgCode || !orgName}
              isLoading={createOrganization.isPending}
              onClick={() => createOrganization.mutate({ code: orgCode, name: orgName, orgType: 'business_unit', countryCode: 'ID' })}
            >
              Add Organization
            </Button>
          </section>

          <section className="space-y-3 border-t border-secondary-200 pt-4">
            <h3 className="text-sm font-semibold text-secondary-900">SSO Provider</h3>
            <Input label="Provider key" value={providerKey} onChange={(event) => setProviderKey(event.target.value)} />
            <Input label="Display name" value={providerName} onChange={(event) => setProviderName(event.target.value)} />
            <Input label="Issuer URL" value={issuerUrl} onChange={(event) => setIssuerUrl(event.target.value)} />
            <Button
              type="button"
              variant="outline"
              disabled={!providerKey || !providerName || !issuerUrl}
              isLoading={upsertProvider.isPending}
              onClick={() => upsertProvider.mutate({
                providerKey,
                displayName: providerName,
                protocol: 'oidc',
                issuerUrl,
                status: 'draft',
              })}
            >
              Save Provider
            </Button>
          </section>

          <section className="space-y-3 border-t border-secondary-200 pt-4">
            <h3 className="text-sm font-semibold text-secondary-900">Security Setting</h3>
            <Input label="Setting key" value={settingKey} onChange={(event) => setSettingKey(event.target.value)} />
            <Input label="Requests per minute" type="number" value={settingValue} onChange={(event) => setSettingValue(event.target.value)} />
            <Button
              type="button"
              variant="outline"
              disabled={!settingKey}
              isLoading={upsertSetting.isPending}
              onClick={() => upsertSetting.mutate({
                settingKey,
                settingScope: 'security',
                settingValue: { requests_per_minute: Number(settingValue) },
              })}
            >
              Save Setting
            </Button>
          </section>

          <section className="space-y-3 border-t border-secondary-200 pt-4">
            <h3 className="text-sm font-semibold text-secondary-900">SIEM Test Event</h3>
            <Input label="Event type" value={siemType} onChange={(event) => setSiemType(event.target.value)} />
            <Select
              label="Severity"
              value="info"
              onChange={() => undefined}
              options={[{ value: 'info', label: 'Info' }]}
            />
            <Button
              type="button"
              variant="outline"
              disabled={!siemType}
              isLoading={createSIEMEvent.isPending}
              onClick={() => createSIEMEvent.mutate({ eventType: siemType, severity: 'info', source: 'admin_ui' })}
            >
              Queue Event
            </Button>
          </section>

          <section className="space-y-3 border-t border-secondary-200 pt-4">
            <h3 className="text-sm font-semibold text-secondary-900">Backup Runbook</h3>
            <Input label="Runbook key" value={runbookKey} onChange={(event) => setRunbookKey(event.target.value)} />
            <Input label="Title" value={runbookTitle} onChange={(event) => setRunbookTitle(event.target.value)} />
            <Button
              type="button"
              variant="outline"
              disabled={!runbookKey || !runbookTitle}
              isLoading={upsertRunbook.isPending}
              onClick={() => upsertRunbook.mutate({
                runbookKey,
                title: runbookTitle,
                environment: 'production',
                rpoMinutes: 60,
                rtoMinutes: 240,
                storageLocation: 'operations backup storage',
                verificationStatus: 'scheduled',
              })}
            >
              Save Runbook
            </Button>
          </section>
        </div>
      </CardContent>
    </Card>
  );
}
