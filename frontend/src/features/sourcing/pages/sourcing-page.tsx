import { useState } from 'react';
import { Button, Card, CardContent, Input, Select } from '@/components/ui';
import { formatLocaleDateTime } from '@/lib/utils';
import {
  useComputeAwardScenario,
  useCreateNegotiationRound,
  useCreateSourcingCriteria,
  useCreateSourcingEvent,
  useOpenSourcingBids,
  useSourcingCriteria,
  useSourcingDashboard,
  useSourcingEvents,
  useSourcingTemplates,
  useUpdateSourcingStage,
} from '../hooks/use-sourcing';
import type { AwardScenario, SourcingEvent, SourcingStage } from '../types';

const stageOptions = [
  'opportunity',
  'planning',
  'published',
  'bidding',
  'opening',
  'evaluation',
  'negotiation',
  'award',
  'approval',
  'completed',
  'cancelled',
].map((stage) => ({ value: stage, label: stage.replace('_', ' ') }));

const scenarioOptions: Array<{ value: AwardScenario; label: string }> = [
  { value: 'lowest_evaluated_price', label: 'Lowest evaluated price' },
  { value: 'split_award', label: 'Split award' },
  { value: 'technical_pass_fail', label: 'Technical pass/fail' },
  { value: 'weighted_score', label: 'Weighted score' },
  { value: 'preferred_vendor', label: 'Preferred vendor' },
  { value: 'budget_constrained', label: 'Budget constrained' },
];

export function SourcingPage() {
  const [selectedEvent, setSelectedEvent] = useState<SourcingEvent | undefined>();
  const [rfqId, setRfqId] = useState('');
  const [title, setTitle] = useState('');
  const [templateId, setTemplateId] = useState('');
  const [summary, setSummary] = useState('');

  const dashboard = useSourcingDashboard();
  const templates = useSourcingTemplates();
  const events = useSourcingEvents();
  const createEvent = useCreateSourcingEvent();

  const templateOptions = [
    { value: '', label: 'No template' },
    ...(templates.data ?? []).map((template) => ({ value: template.id, label: template.name })),
  ];

  const handleCreateEvent = () => {
    if (!rfqId || !title) {
      return;
    }
    const selectedTemplate = templates.data?.find((template) => template.id === templateId);
    createEvent.mutate(
      {
        rfqId,
        title,
        templateId: templateId || undefined,
        opportunitySummary: summary || undefined,
        eventType: 'tender',
        sealedBidding: selectedTemplate?.sealedBiddingDefault ?? false,
        lateBidPolicy: 'reject',
      },
      {
        onSuccess: (event) => {
          setSelectedEvent(event);
          setRfqId('');
          setTitle('');
          setTemplateId('');
          setSummary('');
        },
      },
    );
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold text-secondary-900">Strategic Sourcing</h1>
          <p className="text-sm text-secondary-600">Pipeline, committees, criteria, bid opening, negotiation, and award scenarios.</p>
        </div>
      </div>

      <div className="grid gap-4 md:grid-cols-3">
        <Metric label="Events" value={Object.values(dashboard.data?.eventsByStage ?? {}).reduce((sum, count) => sum + count, 0)} />
        <Metric label="Open rounds" value={dashboard.data?.openNegotiationRounds ?? 0} />
        <Metric label="Draft awards" value={dashboard.data?.pendingAwards ?? 0} />
      </div>

      <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_420px]">
        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Sourcing Pipeline</h2>
            <div className="mt-4 overflow-x-auto">
              <table className="min-w-full divide-y divide-secondary-200 text-sm">
                <thead>
                  <tr className="text-left text-xs uppercase tracking-wide text-secondary-500">
                    <th className="py-2 pr-4">Event</th>
                    <th className="py-2 pr-4">Stage</th>
                    <th className="py-2 pr-4">Controls</th>
                    <th className="py-2">Updated</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-secondary-100">
                  {(events.data ?? []).map((event) => (
                    <tr key={event.id}>
                      <td className="py-3 pr-4">
                        <button
                          type="button"
                          className="text-left font-medium text-primary-700 hover:text-primary-900"
                          onClick={() => setSelectedEvent(event)}
                        >
                          {event.title}
                        </button>
                        <p className="font-mono text-xs text-secondary-500">{event.rfqId}</p>
                      </td>
                      <td className="py-3 pr-4 capitalize">{event.stage}</td>
                      <td className="py-3 pr-4">
                        {event.sealedBidding ? 'Sealed' : 'Open'} / {event.lateBidPolicy.replace('_', ' ')}
                      </td>
                      <td className="py-3">{formatLocaleDateTime(event.updatedAt)}</td>
                    </tr>
                  ))}
                  {events.data?.length === 0 && (
                    <tr>
                      <td className="py-6 text-center text-secondary-500" colSpan={4}>No sourcing events found.</td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Create Event</h2>
            <div className="mt-4 space-y-3">
              <Input label="RFQ ID" value={rfqId} onChange={(event) => setRfqId(event.target.value)} />
              <Select label="Template" options={templateOptions} value={templateId} onChange={(event) => setTemplateId(event.target.value)} />
              <Input label="Title" value={title} onChange={(event) => setTitle(event.target.value)} />
              <label className="block text-sm font-medium text-secondary-700">
                Opportunity summary
                <textarea
                  className="mt-1 block w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500"
                  rows={3}
                  value={summary}
                  onChange={(event) => setSummary(event.target.value)}
                />
              </label>
              <Button type="button" className="w-full" disabled={!rfqId || !title} isLoading={createEvent.isPending} onClick={handleCreateEvent}>
                Create Sourcing Event
              </Button>
            </div>
          </CardContent>
        </Card>
      </div>

      {selectedEvent && <EventWorkbench event={selectedEvent} />}
    </div>
  );
}

function Metric({ label, value }: { label: string; value: number }) {
  return (
    <Card>
      <CardContent className="p-4">
        <p className="text-sm text-secondary-500">{label}</p>
        <p className="mt-1 text-2xl font-semibold text-secondary-900">{value}</p>
      </CardContent>
    </Card>
  );
}

function EventWorkbench({ event }: { event: SourcingEvent }) {
  const [stage, setStage] = useState<SourcingStage>(event.stage);
  const [criteriaName, setCriteriaName] = useState('');
  const [criteriaWeight, setCriteriaWeight] = useState('10');
  const [openingMinutes, setOpeningMinutes] = useState('');
  const [roundInstructions, setRoundInstructions] = useState('');
  const [scenario, setScenario] = useState<AwardScenario>('weighted_score');
  const [budget, setBudget] = useState('');

  const criteria = useSourcingCriteria(event.id);
  const updateStage = useUpdateSourcingStage(event.id);
  const createCriteria = useCreateSourcingCriteria(event.id);
  const openBids = useOpenSourcingBids(event.id);
  const createRound = useCreateNegotiationRound(event.id);
  const computeAward = useComputeAwardScenario(event.id);

  return (
    <Card>
      <CardContent className="p-6">
        <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
          <div>
            <h2 className="text-base font-semibold text-secondary-900">{event.title}</h2>
            <p className="text-sm text-secondary-500">{event.opportunitySummary ?? 'No opportunity summary.'}</p>
          </div>
          <div className="flex gap-2">
            <Select options={stageOptions} value={stage} onChange={(item) => setStage(item.target.value as SourcingStage)} />
            <Button type="button" variant="outline" isLoading={updateStage.isPending} onClick={() => updateStage.mutate(stage)}>Update Stage</Button>
          </div>
        </div>

        <div className="mt-6 grid gap-6 xl:grid-cols-3">
          <section>
            <h3 className="text-sm font-semibold text-secondary-900">Criteria</h3>
            <div className="mt-3 space-y-3">
              <Input label="Name" value={criteriaName} onChange={(item) => setCriteriaName(item.target.value)} />
              <Input label="Weight" type="number" value={criteriaWeight} onChange={(item) => setCriteriaWeight(item.target.value)} />
              <Button
                type="button"
                className="w-full"
                disabled={!criteriaName}
                isLoading={createCriteria.isPending}
                onClick={() =>
                  createCriteria.mutate({
                    criteriaType: 'technical',
                    name: criteriaName,
                    weight: Number(criteriaWeight),
                    passFail: false,
                    sortOrder: (criteria.data?.length ?? 0) + 1,
                  }, { onSuccess: () => setCriteriaName('') })
                }
              >
                Add Criteria
              </Button>
              {(criteria.data ?? []).map((item) => (
                <div key={item.id} className="border-t border-secondary-200 pt-2 text-sm">
                  <p className="font-medium">{item.name}</p>
                  <p className="text-secondary-500">{item.criteriaType}, {item.weight}%</p>
                </div>
              ))}
            </div>
          </section>

          <section>
            <h3 className="text-sm font-semibold text-secondary-900">Bid Opening and BAFO</h3>
            <textarea
              className="mt-3 block w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500"
              rows={4}
              value={openingMinutes}
              onChange={(item) => setOpeningMinutes(item.target.value)}
            />
            <Button type="button" className="mt-3 w-full" disabled={!openingMinutes} isLoading={openBids.isPending} onClick={() => openBids.mutate(openingMinutes)}>
              Record Opening
            </Button>
            <textarea
              className="mt-4 block w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500"
              rows={3}
              value={roundInstructions}
              onChange={(item) => setRoundInstructions(item.target.value)}
            />
            <Button type="button" className="mt-3 w-full" variant="outline" disabled={!roundInstructions} isLoading={createRound.isPending} onClick={() => createRound.mutate({ roundType: 'bafo', instructions: roundInstructions }, { onSuccess: () => setRoundInstructions('') })}>
              Create BAFO Round
            </Button>
          </section>

          <section>
            <h3 className="text-sm font-semibold text-secondary-900">Award Scenario</h3>
            <div className="mt-3 space-y-3">
              <Select options={scenarioOptions} value={scenario} onChange={(item) => setScenario(item.target.value as AwardScenario)} />
              <Input label="Budget" type="number" value={budget} onChange={(item) => setBudget(item.target.value)} />
              <Button type="button" className="w-full" isLoading={computeAward.isPending} onClick={() => computeAward.mutate({ scenario, budget: budget ? Number(budget) : undefined })}>
                Compute Recommendation
              </Button>
              {computeAward.data && (
                <div className="rounded-md border border-secondary-200 bg-secondary-50 p-3 text-sm">
                  <p className="font-medium">Recommended vendor</p>
                  <p className="font-mono text-xs text-secondary-700">{computeAward.data.recommendedVendorId ?? 'No recommendation'}</p>
                </div>
              )}
            </div>
          </section>
        </div>
      </CardContent>
    </Card>
  );
}
