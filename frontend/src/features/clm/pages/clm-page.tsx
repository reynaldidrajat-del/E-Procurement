import { useState } from 'react';
import { Button, Card, CardContent, Input, Select } from '@/components/ui';
import {
  useCheckContractCompliance,
  useClmDashboard,
  useContractClauses,
  useContractDocuments,
  useContractLifecycleRequests,
  useContractObligations,
  useContractTemplates,
  useCreateContractGuarantee,
  useCreateContractLifecycleRequest,
  useCreateContractObligation,
  useGenerateContractDocument,
} from '../hooks/use-clm';
import type { ComplianceCheck } from '../types';
import type { GenerateContractDocumentInput } from '../types';

const emptyDashboard = {
  pendingRequests: 0,
  pendingReviews: 0,
  overdueObligations: 0,
  expiringContracts30: 0,
  expiringGuarantees30: 0,
  unsignedDocuments: 0,
};

const documentTypeOptions = [
  { value: 'draft_contract', label: 'Draft contract' },
  { value: 'final_contract', label: 'Final contract' },
  { value: 'amendment', label: 'Amendment' },
  { value: 'appendix', label: 'Appendix' },
  { value: 'notice', label: 'Notice' },
];

const objectTypeOptions = [
  { value: 'pr', label: 'Purchase request' },
  { value: 'po', label: 'Purchase order' },
  { value: 'invoice', label: 'Invoice' },
];

const guaranteeTypeOptions = [
  { value: 'insurance', label: 'Insurance' },
  { value: 'performance_bond', label: 'Performance bond' },
  { value: 'advance_payment_bond', label: 'Advance payment bond' },
  { value: 'retention_bond', label: 'Retention bond' },
];

export function ClmPage() {
  const dashboard = useClmDashboard();
  const templates = useContractTemplates();
  const clauses = useContractClauses();
  const requests = useContractLifecycleRequests();
  const metrics = dashboard.data ?? emptyDashboard;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold text-secondary-900">Contract Lifecycle</h1>
        <p className="text-sm text-secondary-600">Authoring, legal review, signatures, obligations, guarantees, and contract compliance.</p>
      </div>

      <div className="grid gap-4 md:grid-cols-3 xl:grid-cols-6">
        <Metric label="Requests" value={metrics.pendingRequests} />
        <Metric label="Reviews" value={metrics.pendingReviews} />
        <Metric label="Overdue obligations" value={metrics.overdueObligations} />
        <Metric label="Contracts expiring" value={metrics.expiringContracts30} />
        <Metric label="Guarantees expiring" value={metrics.expiringGuarantees30} />
        <Metric label="Unsigned docs" value={metrics.unsignedDocuments} />
      </div>

      <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_420px]">
        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Contract Requests</h2>
            <div className="mt-4 overflow-x-auto">
              <table className="min-w-full divide-y divide-secondary-200 text-sm">
                <thead>
                  <tr className="text-left text-xs uppercase tracking-wide text-secondary-500">
                    <th className="py-2 pr-4">Award</th>
                    <th className="py-2 pr-4">Status</th>
                    <th className="py-2 pr-4">Value</th>
                    <th className="py-2">Scope</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-secondary-100">
                  {(requests.data ?? []).map((request) => (
                    <tr key={request.id}>
                      <td className="py-3 pr-4">
                        <p className="font-medium text-secondary-900">{request.awardReference}</p>
                        <p className="font-mono text-xs text-secondary-500">{request.vendorId}</p>
                      </td>
                      <td className="py-3 pr-4 capitalize">{request.status.replace('_', ' ')}</td>
                      <td className="py-3 pr-4">{formatCurrency(request.estimatedValue)}</td>
                      <td className="py-3 text-secondary-600">{request.scopeSummary}</td>
                    </tr>
                  ))}
                  {requests.data?.length === 0 && (
                    <tr>
                      <td className="py-6 text-center text-secondary-500" colSpan={4}>No contract requests found.</td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>
          </CardContent>
        </Card>

        <CreateRequestPanel />
      </div>

      <ContractWorkbench templates={templates.data ?? []} />

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Template Library</h2>
            <div className="mt-4 space-y-3">
              {(templates.data ?? []).map((template) => (
                <div key={template.id} className="rounded-md border border-secondary-200 p-3">
                  <p className="font-medium text-secondary-900">{template.name}</p>
                  <p className="text-sm text-secondary-500">{template.procurementRoute} / {template.category} / {template.contractType}</p>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-6">
            <h2 className="text-base font-semibold text-secondary-900">Clause Library</h2>
            <div className="mt-4 space-y-3">
              {(clauses.data ?? []).slice(0, 6).map((clause) => (
                <div key={clause.id} className="rounded-md border border-secondary-200 p-3">
                  <div className="flex items-center justify-between gap-3">
                    <p className="font-medium text-secondary-900">{clause.title}</p>
                    <span className="rounded-full bg-secondary-100 px-2 py-0.5 text-xs font-medium capitalize text-secondary-700">{clause.riskLevel}</span>
                  </div>
                  <p className="mt-1 text-sm text-secondary-600">{clause.body}</p>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}

function Metric({ label, value }: { label: string; value: number }) {
  return (
    <Card>
      <CardContent className="p-4">
        <p className="text-xs font-medium uppercase tracking-wide text-secondary-500">{label}</p>
        <p className="mt-2 text-2xl font-semibold text-secondary-900">{value}</p>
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

function CreateRequestPanel() {
  const [awardReference, setAwardReference] = useState('');
  const [vendorId, setVendorId] = useState('');
  const [projectId, setProjectId] = useState('');
  const [scopeSummary, setScopeSummary] = useState('');
  const [estimatedValue, setEstimatedValue] = useState('');
  const createRequest = useCreateContractLifecycleRequest();

  const canSubmit = awardReference && vendorId && projectId && scopeSummary && Number(estimatedValue) > 0;

  return (
    <Card>
      <CardContent className="p-6">
        <h2 className="text-base font-semibold text-secondary-900">Create Request</h2>
        <div className="mt-4 space-y-3">
          <Input label="Award reference" value={awardReference} onChange={(event) => setAwardReference(event.target.value)} />
          <Input label="Vendor ID" value={vendorId} onChange={(event) => setVendorId(event.target.value)} />
          <Input label="Project ID" value={projectId} onChange={(event) => setProjectId(event.target.value)} />
          <Input label="Estimated value" type="number" value={estimatedValue} onChange={(event) => setEstimatedValue(event.target.value)} />
          <label className="block text-sm font-medium text-secondary-700">
            Scope summary
            <textarea
              className="mt-1 block w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500"
              rows={3}
              value={scopeSummary}
              onChange={(event) => setScopeSummary(event.target.value)}
            />
          </label>
          <Button
            type="button"
            className="w-full"
            disabled={!canSubmit}
            isLoading={createRequest.isPending}
            onClick={() => {
              createRequest.mutate({
                awardReference,
                vendorId,
                projectId,
                scopeSummary,
                estimatedValue: Number(estimatedValue),
              }, {
                onSuccess: () => {
                  setAwardReference('');
                  setVendorId('');
                  setProjectId('');
                  setScopeSummary('');
                  setEstimatedValue('');
                },
              });
            }}
          >
            Create Contract Request
          </Button>
        </div>
      </CardContent>
    </Card>
  );
}

function ContractWorkbench({ templates }: { templates: Array<{ id: string; name: string }> }) {
  const [contractId, setContractId] = useState('');
  const [templateId, setTemplateId] = useState('');
  const [documentTitle, setDocumentTitle] = useState('');
  const [documentType, setDocumentType] = useState<GenerateContractDocumentInput['documentType']>('draft_contract');
  const [obligationTitle, setObligationTitle] = useState('');
  const [obligationDueDate, setObligationDueDate] = useState('');
  const [guaranteeReference, setGuaranteeReference] = useState('');
  const [guaranteeExpiry, setGuaranteeExpiry] = useState('');
  const [complianceResult, setComplianceResult] = useState<ComplianceCheck | undefined>();

  const documents = useContractDocuments(contractId);
  const obligations = useContractObligations(contractId);
  const generateDocument = useGenerateContractDocument(contractId);
  const createObligation = useCreateContractObligation(contractId);
  const createGuarantee = useCreateContractGuarantee(contractId);

  const templateOptions = [
    { value: '', label: 'Select template', disabled: true },
    ...templates.map((template) => ({ value: template.id, label: template.name })),
  ];

  return (
    <Card>
      <CardContent className="p-6">
        <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
          <div>
            <h2 className="text-base font-semibold text-secondary-900">Contract Workbench</h2>
            <p className="text-sm text-secondary-500">Enter a contract ID to manage documents, obligations, guarantees, and compliance checks.</p>
          </div>
          <Input className="font-mono" label="Contract ID" value={contractId} onChange={(event) => setContractId(event.target.value)} />
        </div>

        <div className="mt-6 grid gap-6 xl:grid-cols-3">
          <section className="space-y-3">
            <h3 className="text-sm font-semibold text-secondary-900">Authoring</h3>
            <Select label="Template" options={templateOptions} value={templateId} onChange={(event) => setTemplateId(event.target.value)} />
            <Select
              label="Document type"
              options={documentTypeOptions}
              value={documentType}
              onChange={(event) => setDocumentType(event.target.value as GenerateContractDocumentInput['documentType'])}
            />
            <Input label="Document title" value={documentTitle} onChange={(event) => setDocumentTitle(event.target.value)} />
            <Button
              type="button"
              variant="outline"
              disabled={!contractId || !templateId || !documentTitle}
              isLoading={generateDocument.isPending}
              onClick={() => generateDocument.mutate({
                templateId,
                title: documentTitle,
                documentType,
              })}
            >
              Generate Document
            </Button>
            <div className="space-y-2">
              {(documents.data ?? []).map((document) => (
                <div key={document.id} className="rounded-md bg-secondary-50 p-3 text-sm">
                  <p className="font-medium text-secondary-900">{document.title}</p>
                  <p className="text-secondary-500">v{document.version} / {document.status}</p>
                </div>
              ))}
            </div>
          </section>

          <section className="space-y-3">
            <h3 className="text-sm font-semibold text-secondary-900">Obligations & Guarantees</h3>
            <Input label="Obligation title" value={obligationTitle} onChange={(event) => setObligationTitle(event.target.value)} />
            <Input label="Due date" type="date" value={obligationDueDate} onChange={(event) => setObligationDueDate(event.target.value)} />
            <Button
              type="button"
              variant="outline"
              disabled={!contractId || !obligationTitle || !obligationDueDate}
              isLoading={createObligation.isPending}
              onClick={() => createObligation.mutate({
                obligationType: 'delivery',
                title: obligationTitle,
                dueDate: obligationDueDate,
              })}
            >
              Add Obligation
            </Button>
            <Select label="Guarantee type" options={guaranteeTypeOptions} value="performance_bond" disabled />
            <Input label="Guarantee reference" value={guaranteeReference} onChange={(event) => setGuaranteeReference(event.target.value)} />
            <Input label="Guarantee expiry" type="date" value={guaranteeExpiry} onChange={(event) => setGuaranteeExpiry(event.target.value)} />
            <Button
              type="button"
              variant="outline"
              disabled={!contractId || !guaranteeReference || !guaranteeExpiry}
              isLoading={createGuarantee.isPending}
              onClick={() => createGuarantee.mutate({
                guaranteeType: 'performance_bond',
                providerName: 'Manual entry',
                referenceNumber: guaranteeReference,
                amount: 1,
                expiryDate: guaranteeExpiry,
              })}
            >
              Add Guarantee
            </Button>
            <div className="space-y-2">
              {(obligations.data ?? []).map((obligation) => (
                <div key={obligation.id} className="rounded-md bg-secondary-50 p-3 text-sm">
                  <p className="font-medium text-secondary-900">{obligation.title}</p>
                  <p className="text-secondary-500">{obligation.status} / {obligation.dueDate}</p>
                </div>
              ))}
            </div>
          </section>

          <CompliancePanel contractId={contractId} result={complianceResult} onResult={setComplianceResult} />
        </div>
      </CardContent>
    </Card>
  );
}

function CompliancePanel({
  contractId,
  result,
  onResult,
}: {
  contractId: string;
  result: ComplianceCheck | undefined;
  onResult: (result: ComplianceCheck | undefined) => void;
}) {
  const [objectType, setObjectType] = useState<'pr' | 'po' | 'invoice'>('po');
  const [objectId, setObjectId] = useState('');
  const [vendorId, setVendorId] = useState('');
  const [amount, setAmount] = useState('');
  const checkCompliance = useCheckContractCompliance(contractId);

  return (
    <section className="space-y-3">
      <h3 className="text-sm font-semibold text-secondary-900">Compliance Check</h3>
      <Select label="Object type" options={objectTypeOptions} value={objectType} onChange={(event) => setObjectType(event.target.value as 'pr' | 'po' | 'invoice')} />
      <Input label="Object ID" value={objectId} onChange={(event) => setObjectId(event.target.value)} />
      <Input label="Vendor ID" value={vendorId} onChange={(event) => setVendorId(event.target.value)} />
      <Input label="Amount" type="number" value={amount} onChange={(event) => setAmount(event.target.value)} />
      <Button
        type="button"
        variant="outline"
        disabled={!contractId || !objectId}
        isLoading={checkCompliance.isPending}
        onClick={() => {
          const input = {
            objectType,
            objectId,
          };
          const payload = {
            ...input,
            ...(vendorId ? { vendorId } : {}),
            ...(amount ? { amount: Number(amount) } : {}),
          };
          checkCompliance.mutate(payload, {
            onSuccess: onResult,
            onError: () => onResult(undefined),
          });
        }}
      >
        Check Compliance
      </Button>
      {result && (
        <div className="rounded-md border border-secondary-200 p-3 text-sm">
          <p className="font-medium capitalize text-secondary-900">Status: {result.status}</p>
          <div className="mt-2 space-y-1">
            {Object.entries(result.checks).map(([key, check]) => (
              <p key={key} className="text-secondary-600">
                <span className="font-medium capitalize">{key}:</span> {check.status} - {check.message}
              </p>
            ))}
          </div>
        </div>
      )}
    </section>
  );
}
