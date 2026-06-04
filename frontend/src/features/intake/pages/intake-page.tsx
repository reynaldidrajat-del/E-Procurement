import { useMemo } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Badge, Button, Card, CardContent, CardHeader, CardTitle, Input, Select } from '@/components/ui';
import { getApiErrorMessage } from '@/lib/api';
import { useProjects } from '@/features/projects/hooks/use-projects';
import { useWBSTree } from '@/features/projects/hooks/use-wbs';
import { useCostCodes } from '@/features/projects/hooks/use-cost-codes';
import { useBudgetSummary } from '@/features/projects/hooks/use-budgets';
import type { WBSNode } from '@/features/projects/types';
import {
  createIntakeSchema,
  requestTypeOptions,
  urgencyOptions,
  type CreateIntakeFormValues,
} from '../schemas/intake-schema';
import {
  useCreateIntakeRequest,
  useConvertIntakeToPR,
  useIntakeDashboard,
  useIntakeRequests,
  useIntakeRequestTypes,
  usePolicyCheck,
  useRecommendations,
} from '../hooks/use-intake';
import type { IntakeRequest, PolicyResult, QuestionDefinition } from '../types';

const currencyFormatter = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
});

const statusLabel: Record<string, string> = {
  draft: 'Draft',
  submitted: 'Submitted',
  needs_revision: 'Needs Revision',
  converted_to_pr: 'Converted to PR',
  cancelled: 'Cancelled',
};

function flattenWbs(nodes: WBSNode[] | undefined): WBSNode[] {
  if (!nodes) return [];
  return nodes.flatMap((node) => [node, ...flattenWbs(node.children)]);
}

function policyVariant(status: string): 'success' | 'warning' | 'danger' | 'default' {
  if (status === 'passed') return 'success';
  if (status === 'warning') return 'warning';
  if (status === 'blocked') return 'danger';
  return 'default';
}

function toPayload(values: CreateIntakeFormValues) {
  return {
    requestType: values.requestType,
    projectId: values.projectId || undefined,
    wbsId: values.wbsId || undefined,
    costCodeId: values.costCodeId || undefined,
    category: values.category || undefined,
    title: values.title,
    description: values.description || undefined,
    requiredDate: values.requiredDate || undefined,
    estimatedAmount: values.estimatedAmount ?? 0,
    urgency: values.urgency,
    answers: values.answers ?? {},
  };
}

export function IntakePage() {
  const { data: requestTypes = [], isLoading: isTypesLoading } = useIntakeRequestTypes();
  const { data: dashboard, isLoading: isDashboardLoading } = useIntakeDashboard();
  const { data: recentRequests = [] } = useIntakeRequests({ limit: 8 });
  const createIntake = useCreateIntakeRequest();
  const policyCheck = usePolicyCheck();

  const {
    register,
    handleSubmit,
    watch,
    reset,
    setValue,
    formState: { errors },
  } = useForm<CreateIntakeFormValues>({
    resolver: zodResolver(createIntakeSchema),
    defaultValues: {
      requestType: 'material_purchase',
      projectId: '',
      wbsId: '',
      costCodeId: '',
      category: '',
      title: '',
      description: '',
      requiredDate: '',
      estimatedAmount: 0,
      urgency: 'normal',
      answers: {},
    },
  });

  const values = watch();
  const selectedProjectId = values.projectId ?? '';
  const selectedWbsId = values.wbsId ?? '';
  const selectedDefinition = requestTypes.find((definition) => definition.type === values.requestType);

  const { data: projectsData } = useProjects({ pageSize: 100 });
  const { data: wbsTree } = useWBSTree(selectedProjectId);
  const { data: costCodes } = useCostCodes(selectedProjectId);
  const { data: budgetSummary } = useBudgetSummary(selectedProjectId);
  const recommendations = useRecommendations({
    requestType: values.requestType,
    category: values.category,
    query: values.title || values.description,
    projectId: selectedProjectId,
  });

  const projectOptions = (projectsData?.data ?? [])
    .filter((project) => project.status === 'active')
    .map((project) => ({
      value: project.id,
      label: `${project.projectCode} - ${project.name}`,
    }));

  const budgetLines = useMemo(() => budgetSummary?.lines ?? [], [budgetSummary?.lines]);
  const budgetWbsIds = useMemo(() => new Set(budgetLines.map((line) => line.wbsId)), [budgetLines]);
  const budgetCostCodeIds = useMemo(
    () =>
      new Set(
        budgetLines
          .filter((line) => !selectedWbsId || line.wbsId === selectedWbsId)
          .map((line) => line.costCodeId),
      ),
    [budgetLines, selectedWbsId],
  );

  const wbsOptions = flattenWbs(wbsTree)
    .filter((node) => budgetWbsIds.has(node.id))
    .map((node) => ({ value: node.id, label: `${node.code} - ${node.name}` }));

  const costCodeOptions = (costCodes ?? [])
    .filter((costCode) => budgetCostCodeIds.has(costCode.id))
    .map((costCode) => ({
      value: costCode.id,
      label: `${costCode.code} - ${costCode.name} (${costCode.category})`,
    }));

  const runPolicyCheck = handleSubmit((formValues) => {
    policyCheck.mutate(toPayload(formValues));
  });

  const submitIntake = handleSubmit((formValues) => {
    createIntake.mutate(toPayload(formValues), {
      onSuccess: () => {
        reset({
          requestType: 'material_purchase',
          projectId: '',
          wbsId: '',
          costCodeId: '',
          category: '',
          title: '',
          description: '',
          requiredDate: '',
          estimatedAmount: 0,
          urgency: 'normal',
          answers: {},
        });
      },
    });
  });

  const projectField = register('projectId');
  const wbsField = register('wbsId');

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-gray-900">Guided Intake</h1>
        <p className="mt-2 text-gray-600">Policy-aware demand intake before purchase request creation.</p>
      </div>

      <DashboardSummary isLoading={isDashboardLoading} dashboard={dashboard} />

      <div className="grid gap-6 xl:grid-cols-[minmax(0,1.4fr)_minmax(360px,0.8fr)]">
        <Card>
          <CardHeader>
            <CardTitle>New Intake Request</CardTitle>
          </CardHeader>
          <CardContent>
            <form className="space-y-5" noValidate>
              {createIntake.isSuccess && (
                <div className="rounded-md bg-green-50 p-3 text-sm text-green-700" role="status">
                  Intake request saved and routed with policy status {createIntake.data.policyStatus}.
                </div>
              )}

              {(createIntake.error || policyCheck.error) && (
                <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
                  {getApiErrorMessage(
                    createIntake.error ?? policyCheck.error,
                    'Unable to process this intake request. Please try again.',
                  )}
                </div>
              )}

              <div className="grid gap-4 lg:grid-cols-2">
                <Select
                  label="Request Type"
                  options={requestTypeOptions.map((option) => ({ value: option.value, label: option.label }))}
                  error={errors.requestType?.message}
                  disabled={isTypesLoading}
                  {...register('requestType')}
                />
                <Select
                  label="Urgency"
                  options={urgencyOptions.map((option) => ({ value: option.value, label: option.label }))}
                  error={errors.urgency?.message}
                  {...register('urgency')}
                />
              </div>

              {selectedDefinition && (
                <div className="rounded-md border border-blue-200 bg-blue-50 p-4 text-sm text-blue-800">
                  <div className="font-medium">{selectedDefinition.label}</div>
                  <div className="mt-1">{selectedDefinition.routeHint}</div>
                </div>
              )}

              <div className="grid gap-4 lg:grid-cols-3">
                <Select
                  label="Project"
                  options={[{ value: '', label: 'Select project...' }, ...projectOptions]}
                  error={errors.projectId?.message}
                  {...projectField}
                  onChange={(event) => {
                    void projectField.onChange(event);
                    setValue('wbsId', '', { shouldDirty: true, shouldValidate: true });
                    setValue('costCodeId', '', { shouldDirty: true, shouldValidate: true });
                  }}
                />
                <Select
                  label="WBS"
                  options={[{ value: '', label: 'Select WBS...' }, ...wbsOptions]}
                  error={errors.wbsId?.message}
                  disabled={!selectedProjectId}
                  {...wbsField}
                  onChange={(event) => {
                    void wbsField.onChange(event);
                    setValue('costCodeId', '', { shouldDirty: true, shouldValidate: true });
                  }}
                />
                <Select
                  label="Cost Code"
                  options={[{ value: '', label: 'Select cost code...' }, ...costCodeOptions]}
                  error={errors.costCodeId?.message}
                  disabled={!selectedProjectId || !selectedWbsId}
                  {...register('costCodeId')}
                />
              </div>

              <div className="grid gap-4 lg:grid-cols-2">
                <Input
                  label="Category"
                  placeholder="e.g. Concrete, MEP, Consultant"
                  error={errors.category?.message}
                  {...register('category')}
                />
                <Input
                  label="Required Date"
                  type="date"
                  error={errors.requiredDate?.message}
                  {...register('requiredDate')}
                />
              </div>

              <Input
                label="Title"
                placeholder="Short request title"
                error={errors.title?.message}
                {...register('title')}
              />

              <div>
                <label className="mb-1 block text-sm font-medium text-secondary-700">Description</label>
                <textarea
                  className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                  rows={3}
                  placeholder="Scope, business reason, or item summary"
                  {...register('description')}
                />
                {errors.description && (
                  <p className="mt-1 text-sm text-red-600">{errors.description.message}</p>
                )}
              </div>

              <Input
                label="Estimated Amount"
                type="number"
                min={0}
                step={1000}
                error={errors.estimatedAmount?.message}
                {...register('estimatedAmount')}
              />

              {selectedDefinition?.questions.length ? (
                <div className="space-y-4 rounded-md border border-secondary-200 p-4">
                  <div className="text-sm font-semibold text-secondary-900">Guided Questions</div>
                  {selectedDefinition.questions.map((question) => (
                    <QuestionField key={question.key} question={question} register={register} />
                  ))}
                </div>
              ) : null}

              <div className="flex flex-wrap justify-end gap-3 border-t border-secondary-200 pt-4">
                <Button type="button" variant="outline" onClick={() => void runPolicyCheck()} isLoading={policyCheck.isPending}>
                  Check Policy
                </Button>
                <Button type="button" onClick={() => void submitIntake()} isLoading={createIntake.isPending}>
                  Save Intake
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>

        <div className="space-y-6">
          <PolicyPanel result={policyCheck.data ?? createIntake.data?.policyResult} />
          <RecommendationsPanel
            isLoading={recommendations.isLoading}
            recommendations={recommendations.data}
          />
        </div>
      </div>

      <RecentRequests requests={recentRequests} />
    </div>
  );
}

function DashboardSummary({
  dashboard,
  isLoading,
}: {
  dashboard: ReturnType<typeof useIntakeDashboard>['data'];
  isLoading: boolean;
}) {
  const cards = [
    { label: 'Total', value: dashboard?.total ?? 0 },
    { label: 'Submitted', value: dashboard?.submitted ?? 0 },
    { label: 'Warnings', value: dashboard?.warnings ?? 0 },
    { label: 'Blocked', value: dashboard?.blocked ?? 0 },
  ];

  return (
    <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
      {cards.map((card) => (
        <Card key={card.label}>
          <CardContent className="py-5">
            <div className="text-sm font-medium text-secondary-500">{card.label}</div>
            <div className="mt-2 text-2xl font-semibold text-secondary-900">
              {isLoading ? <span className="inline-block h-7 w-16 animate-pulse rounded bg-secondary-100" /> : card.value}
            </div>
          </CardContent>
        </Card>
      ))}
    </div>
  );
}

function QuestionField({
  question,
  register,
}: {
  question: QuestionDefinition;
  register: ReturnType<typeof useForm<CreateIntakeFormValues>>['register'];
}) {
  const fieldName = `answers.${question.key}` as `answers.${string}`;

  if (question.type === 'textarea') {
    const inputId = `intake-${question.key}`;
    return (
      <div>
        <label htmlFor={inputId} className="mb-1 block text-sm font-medium text-secondary-700">
          {question.label}
          {question.required ? <span className="text-red-600"> *</span> : null}
        </label>
        <textarea
          id={inputId}
          className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
          rows={3}
          placeholder={question.placeholder}
          {...register(fieldName)}
        />
        {question.helpText ? <p className="mt-1 text-sm text-secondary-500">{question.helpText}</p> : null}
      </div>
    );
  }

  return (
    <Input
      label={`${question.label}${question.required ? ' *' : ''}`}
      type={question.type === 'number' ? 'number' : 'text'}
      helperText={question.helpText}
      placeholder={question.placeholder}
      {...register(fieldName)}
    />
  );
}

function PolicyPanel({ result }: { result: PolicyResult | undefined }) {
  if (!result) {
    return (
      <Card>
        <CardHeader>
          <CardTitle>Policy Check</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="text-sm text-secondary-500">Run a policy check to see budget, package, duplicate, and route guidance.</div>
        </CardContent>
      </Card>
    );
  }

  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between gap-3">
        <CardTitle>Policy Check</CardTitle>
        <Badge variant={policyVariant(result.status)}>{result.status.replace('_', ' ')}</Badge>
      </CardHeader>
      <CardContent className="space-y-4">
        {result.budget && (
          <div className="rounded-md border border-secondary-200 p-3">
            <div className="text-sm font-medium text-secondary-900">Budget</div>
            <div className="mt-2 grid grid-cols-2 gap-2 text-sm">
              <span className="text-secondary-500">Available</span>
              <span className="text-right font-medium">{currencyFormatter.format(result.budget.availableBudget)}</span>
              <span className="text-secondary-500">Requested</span>
              <span className="text-right font-medium">{currencyFormatter.format(result.budget.requestedAmount)}</span>
              <span className="text-secondary-500">Shortfall</span>
              <span className="text-right font-medium">{currencyFormatter.format(result.budget.shortfall)}</span>
            </div>
          </div>
        )}

        {result.matchedPackage && (
          <div className="rounded-md border border-green-200 bg-green-50 p-3 text-sm text-green-800">
            <div className="font-medium">{result.matchedPackage.packageCode}</div>
            <div className="mt-1">{result.matchedPackage.description}</div>
          </div>
        )}

        <MessageList title="Blockers" messages={result.blockers} variant="danger" />
        <MessageList title="Warnings" messages={result.warnings} variant="warning" />

        {result.duplicateMatches.length > 0 && (
          <div>
            <div className="text-sm font-medium text-secondary-900">Similar Requests</div>
            <div className="mt-2 space-y-2">
              {result.duplicateMatches.map((match) => (
                <div key={`${match.sourceType}-${match.id}`} className="rounded-md border border-secondary-200 p-3 text-sm">
                  <div className="font-medium text-secondary-900">{match.referenceNumber}</div>
                  <div className="text-secondary-600">{match.title}</div>
                  <div className="mt-1 text-xs text-secondary-500">{match.similarityReason}</div>
                </div>
              ))}
            </div>
          </div>
        )}

        {result.recommendedRoute && (
          <div className="rounded-md bg-secondary-50 p-3 text-sm text-secondary-700">
            Route: <span className="font-medium">{result.recommendedRoute}</span>
            {result.requiredApprover ? <> · Approver: <span className="font-medium">{result.requiredApprover}</span></> : null}
          </div>
        )}
      </CardContent>
    </Card>
  );
}

function MessageList({
  title,
  messages,
  variant,
}: {
  title: string;
  messages: PolicyResult['warnings'];
  variant: 'warning' | 'danger';
}) {
  if (messages.length === 0) return null;
  const classes =
    variant === 'danger'
      ? 'border-red-200 bg-red-50 text-red-800'
      : 'border-yellow-200 bg-yellow-50 text-yellow-800';
  return (
    <div className={`rounded-md border p-3 text-sm ${classes}`}>
      <div className="font-medium">{title}</div>
      <ul className="mt-2 list-disc space-y-1 pl-5">
        {messages.map((message) => (
          <li key={message.code}>{message.message}</li>
        ))}
      </ul>
    </div>
  );
}

function RecommendationsPanel({
  recommendations,
  isLoading,
}: {
  recommendations: ReturnType<typeof useRecommendations>['data'];
  isLoading: boolean;
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Recommendations</CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        {isLoading && <div className="h-20 animate-pulse rounded-md bg-secondary-100" />}
        {!isLoading && !recommendations && (
          <div className="text-sm text-secondary-500">Add title or category to load catalog and supplier recommendations.</div>
        )}
        {recommendations && recommendations.catalogItems.length === 0 && recommendations.suppliers.length === 0 && (
          <div className="text-sm text-secondary-500">No recommendation found for the current intake details.</div>
        )}
        {recommendations?.catalogItems.map((item) => (
          <div key={`${item.itemType}-${item.id}`} className="rounded-md border border-secondary-200 p-3 text-sm">
            <div className="flex items-start justify-between gap-3">
              <div>
                <div className="font-medium text-secondary-900">{item.name}</div>
                <div className="text-secondary-500">{item.vendorName}</div>
              </div>
              <Badge variant="info">{item.itemType}</Badge>
            </div>
            <div className="mt-2 text-secondary-600">
              {item.category}
              {item.indicativePrice ? ` · ${currencyFormatter.format(item.indicativePrice)}` : ''}
            </div>
          </div>
        ))}
        {recommendations?.suppliers.map((supplier) => (
          <div key={supplier.id} className="rounded-md border border-secondary-200 p-3 text-sm">
            <div className="flex items-start justify-between gap-3">
              <div>
                <div className="font-medium text-secondary-900">{supplier.vendorName}</div>
                <div className="text-secondary-500">{supplier.matchReason}</div>
              </div>
              <Badge variant={supplier.status === 'preferred' ? 'success' : 'default'}>{supplier.status}</Badge>
            </div>
          </div>
        ))}
      </CardContent>
    </Card>
  );
}

function RecentRequests({ requests }: { requests: IntakeRequest[] }) {
  const convertToPR = useConvertIntakeToPR();
  const convertedPrNumber = convertToPR.data?.purchaseRequest.prNumber;

  return (
    <Card>
      <CardHeader>
        <CardTitle>Recent Intake Requests</CardTitle>
      </CardHeader>
      <CardContent>
        {convertedPrNumber && (
          <div className="mb-4 rounded-md border border-success-200 bg-success-50 p-3 text-sm text-success-700">
            Converted to purchase request {convertedPrNumber}.
          </div>
        )}
        {convertToPR.error && (
          <div className="mb-4 rounded-md border border-danger-200 bg-danger-50 p-3 text-sm text-danger-700">
            {getApiErrorMessage(convertToPR.error, 'Unable to convert this intake request.')}
          </div>
        )}
        {requests.length === 0 ? (
          <div className="rounded-md border border-dashed border-secondary-300 p-8 text-center text-sm text-secondary-500">
            No intake requests yet.
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-secondary-200">
              <thead>
                <tr className="text-left text-xs font-medium uppercase tracking-wide text-secondary-500">
                  <th className="px-3 py-2">Number</th>
                  <th className="px-3 py-2">Title</th>
                  <th className="px-3 py-2">Status</th>
                  <th className="px-3 py-2">Policy</th>
                  <th className="px-3 py-2 text-right">Estimate</th>
                  <th className="px-3 py-2 text-right">Action</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-secondary-100 text-sm">
                {requests.map((request) => (
                  <tr key={request.id}>
                    <td className="px-3 py-3 font-medium text-secondary-900">{request.requestNumber}</td>
                    <td className="px-3 py-3 text-secondary-700">{request.title}</td>
                    <td className="px-3 py-3">
                      <Badge>{statusLabel[request.status] ?? request.status}</Badge>
                    </td>
                    <td className="px-3 py-3">
                      <Badge variant={policyVariant(request.policyStatus)}>{request.policyStatus}</Badge>
                    </td>
                    <td className="px-3 py-3 text-right text-secondary-700">
                      {currencyFormatter.format(request.estimatedAmount)}
                    </td>
                    <td className="px-3 py-3 text-right">
                      {request.status === 'submitted' && request.policyStatus !== 'blocked' ? (
                        <Button
                          size="sm"
                          variant="outline"
                          isLoading={convertToPR.isPending && convertToPR.variables?.intakeId === request.id}
                          onClick={() => convertToPR.mutate({ intakeId: request.id })}
                        >
                          Convert to PR
                        </Button>
                      ) : request.convertedPrId ? (
                        <span className="text-xs text-secondary-500">PR created</span>
                      ) : (
                        <span className="text-xs text-secondary-400">-</span>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </CardContent>
    </Card>
  );
}
