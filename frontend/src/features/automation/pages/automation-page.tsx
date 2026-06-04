import { useState } from 'react';
import { Button, Card, CardContent, Input } from '@/components/ui';
import {
  useAutomationDashboard,
  useCreateDomainEvent,
  useDomainEvents,
  useEventSubscriptions,
  useUpsertRule,
  useUpsertRuleSet,
  useUpsertSubscription,
  useWorkflowRules,
  useWorkflowRuleSets,
} from '../hooks/use-automation';

const emptyDashboard = {
  activeRuleSets: 0,
  activeRules: 0,
  pendingEvents: 0,
  failedEvents: 0,
  deadLetterEvents: 0,
  activeSubscriptions: 0,
};

export function AutomationPage() {
  const dashboard = useAutomationDashboard();
  const ruleSets = useWorkflowRuleSets();
  const rules = useWorkflowRules();
  const events = useDomainEvents();
  const subscriptions = useEventSubscriptions();
  const metrics = Array.isArray(dashboard.data) ? emptyDashboard : dashboard.data ?? emptyDashboard;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold text-secondary-900">Workflow Automation</h1>
        <p className="text-sm text-secondary-600">Configurable workflow rules, domain event outbox, retry subscriptions, and dead-letter monitoring.</p>
      </div>

      <div className="grid gap-4 md:grid-cols-3 xl:grid-cols-6">
        <Metric label="Rule sets" value={metrics.activeRuleSets} />
        <Metric label="Rules" value={metrics.activeRules} />
        <Metric label="Pending events" value={metrics.pendingEvents} />
        <Metric label="Failed events" value={metrics.failedEvents} />
        <Metric label="Dead letters" value={metrics.deadLetterEvents} />
        <Metric label="Subscriptions" value={metrics.activeSubscriptions} />
      </div>

      <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_420px]">
        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Workflow Rule Sets</h2>
            <div className="mt-4 overflow-x-auto">
              <table className="min-w-full divide-y divide-secondary-200 text-sm">
                <thead>
                  <tr className="text-left text-xs uppercase tracking-wide text-secondary-500">
                    <th className="py-2 pr-4">Key</th>
                    <th className="py-2 pr-4">Name</th>
                    <th className="py-2 pr-4">Object</th>
                    <th className="py-2">Status</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-secondary-100">
                  {(ruleSets.data ?? []).map((ruleSet) => (
                    <tr key={ruleSet.id}>
                      <td className="py-3 pr-4 font-mono text-xs text-secondary-600">{ruleSet.ruleSetKey}</td>
                      <td className="py-3 pr-4 font-medium text-secondary-900">{ruleSet.name}</td>
                      <td className="py-3 pr-4">{ruleSet.objectType}</td>
                      <td className="py-3">{ruleSet.isActive ? 'Active' : 'Inactive'}</td>
                    </tr>
                  ))}
                  {ruleSets.data?.length === 0 && (
                    <tr>
                      <td className="py-6 text-center text-secondary-500" colSpan={4}>No rule sets configured.</td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>
          </CardContent>
        </Card>

        <AutomationActions firstRuleSetId={ruleSets.data?.[0]?.id} />
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Active Rules</h2>
            <div className="mt-4 space-y-3">
              {(rules.data ?? []).map((rule) => (
                <div key={rule.id} className="rounded-md border border-secondary-200 p-3">
                  <div className="flex items-center justify-between gap-3">
                    <p className="font-medium text-secondary-900">{rule.ruleName}</p>
                    <span className="text-sm text-secondary-500">Priority {rule.priority}</span>
                  </div>
                  <p className="mt-1 truncate font-mono text-xs text-secondary-500">{JSON.stringify(rule.conditionJson)}</p>
                </div>
              ))}
              {rules.data?.length === 0 && <p className="text-sm text-secondary-500">No workflow rules configured.</p>}
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Event Subscriptions</h2>
            <div className="mt-4 space-y-3">
              {(subscriptions.data ?? []).map((subscription) => (
                <div key={subscription.id} className="rounded-md border border-secondary-200 p-3">
                  <p className="font-medium text-secondary-900">{subscription.subscriptionKey}</p>
                  <p className="mt-1 text-sm text-secondary-500">{subscription.eventType} / {subscription.handlerName}</p>
                </div>
              ))}
              {subscriptions.data?.length === 0 && <p className="text-sm text-secondary-500">No event subscriptions configured.</p>}
            </div>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardContent className="p-6">
          <h2 className="text-base font-semibold text-secondary-900">Domain Event Outbox</h2>
          <div className="mt-4 overflow-x-auto">
            <table className="min-w-full divide-y divide-secondary-200 text-sm">
              <thead>
                <tr className="text-left text-xs uppercase tracking-wide text-secondary-500">
                  <th className="py-2 pr-4">Event</th>
                  <th className="py-2 pr-4">Aggregate</th>
                  <th className="py-2 pr-4">Status</th>
                  <th className="py-2">Attempts</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-secondary-100">
                {(events.data ?? []).map((event) => (
                  <tr key={event.id}>
                    <td className="py-3 pr-4 font-medium text-secondary-900">{event.eventType}</td>
                    <td className="py-3 pr-4 font-mono text-xs text-secondary-600">{event.aggregateType} / {event.aggregateId}</td>
                    <td className="py-3 pr-4">{event.status}</td>
                    <td className="py-3">{event.attempts}</td>
                  </tr>
                ))}
                {events.data?.length === 0 && (
                  <tr>
                    <td className="py-6 text-center text-secondary-500" colSpan={4}>No domain events queued.</td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </CardContent>
      </Card>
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

function AutomationActions({ firstRuleSetId }: { firstRuleSetId: string | undefined }) {
  const [ruleSetKey, setRuleSetKey] = useState('approval-routing-custom');
  const [ruleSetName, setRuleSetName] = useState('Custom Approval Routing');
  const [ruleName, setRuleName] = useState('High value approval');
  const [eventType, setEventType] = useState('procurement.changed');
  const [aggregateId, setAggregateId] = useState('');
  const [subscriptionKey, setSubscriptionKey] = useState('analytics-refresh-custom');

  const upsertRuleSet = useUpsertRuleSet();
  const upsertRule = useUpsertRule();
  const createEvent = useCreateDomainEvent();
  const upsertSubscription = useUpsertSubscription();

  return (
    <Card>
      <CardContent className="p-6">
        <h2 className="text-base font-semibold text-secondary-900">Automation Actions</h2>
        <div className="mt-4 space-y-4">
          <section className="space-y-3">
            <h3 className="text-sm font-semibold text-secondary-900">Rule Set</h3>
            <Input label="Rule set key" value={ruleSetKey} onChange={(event) => setRuleSetKey(event.target.value)} />
            <Input label="Name" value={ruleSetName} onChange={(event) => setRuleSetName(event.target.value)} />
            <Button
              type="button"
              variant="outline"
              disabled={!ruleSetKey || !ruleSetName}
              isLoading={upsertRuleSet.isPending}
              onClick={() => upsertRuleSet.mutate({
                ruleSetKey,
                name: ruleSetName,
                objectType: 'approval_request',
                description: 'Configurable approval routing rules.',
              })}
            >
              Save Rule Set
            </Button>
          </section>

          <section className="space-y-3 border-t border-secondary-200 pt-4">
            <h3 className="text-sm font-semibold text-secondary-900">Rule</h3>
            <Input label="Rule name" value={ruleName} onChange={(event) => setRuleName(event.target.value)} />
            <Button
              type="button"
              variant="outline"
              disabled={!firstRuleSetId || !ruleName}
              isLoading={upsertRule.isPending}
              onClick={() => {
                if (firstRuleSetId) {
                  upsertRule.mutate({ ruleSetId: firstRuleSetId, ruleName, priority: 10 });
                }
              }}
            >
              Save Rule
            </Button>
          </section>

          <section className="space-y-3 border-t border-secondary-200 pt-4">
            <h3 className="text-sm font-semibold text-secondary-900">Domain Event</h3>
            <Input label="Event type" value={eventType} onChange={(event) => setEventType(event.target.value)} />
            <Input label="Aggregate ID" value={aggregateId} onChange={(event) => setAggregateId(event.target.value)} />
            <Button
              type="button"
              variant="outline"
              disabled={!eventType || !aggregateId}
              isLoading={createEvent.isPending}
              onClick={() => createEvent.mutate({
                eventType,
                aggregateType: 'manual_test',
                aggregateId,
              })}
            >
              Queue Event
            </Button>
          </section>

          <section className="space-y-3 border-t border-secondary-200 pt-4">
            <h3 className="text-sm font-semibold text-secondary-900">Subscription</h3>
            <Input label="Subscription key" value={subscriptionKey} onChange={(event) => setSubscriptionKey(event.target.value)} />
            <Button
              type="button"
              variant="outline"
              disabled={!subscriptionKey || !eventType}
              isLoading={upsertSubscription.isPending}
              onClick={() => upsertSubscription.mutate({
                subscriptionKey,
                eventType,
                handlerName: 'analytics.refresh',
              })}
            >
              Save Subscription
            </Button>
          </section>
        </div>
      </CardContent>
    </Card>
  );
}
