import { useState } from 'react';
import { Button, Card, CardContent, Modal } from '@/components/ui';
import { formatLocaleDate } from '@/lib/utils';
import {
  useContract,
  useContractMilestones,
  useVariationOrders,
} from '../hooks/use-contracts';
import { ContractStatusBadge } from '../components/contract-status-badge';
import { MilestoneTracker } from '../components/milestone-tracker';
import { VariationOrderList } from '../components/variation-order-list';
import { CreateVOForm } from '../components/create-vo-form';
import { ContractAuditTrail } from '../components/contract-audit-trail';

interface ContractDetailPageProps {
  contractId: string;
  onBack: () => void;
}

export function ContractDetailPage({ contractId, onBack }: ContractDetailPageProps) {
  const [showVOModal, setShowVOModal] = useState(false);
  const [activeTab, setActiveTab] = useState<'details' | 'milestones' | 'variations' | 'audit'>('details');

  const { data: contract, isLoading: contractLoading } = useContract(contractId);
  const { data: milestones, isLoading: milestonesLoading } = useContractMilestones(contractId);
  const { data: variationOrders, isLoading: vosLoading } = useVariationOrders(contractId);

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0,
    }).format(value);
  };

  if (contractLoading) {
    return (
      <div className="flex justify-center py-12">
        <div className="h-8 w-8 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
      </div>
    );
  }

  if (!contract) {
    return (
      <div className="py-12 text-center">
        <p className="text-secondary-600">Contract not found.</p>
        <Button variant="outline" className="mt-4" onClick={onBack}>
          Back to List
        </Button>
      </div>
    );
  }

  const tabs = [
    { key: 'details' as const, label: 'Details' },
    { key: 'milestones' as const, label: 'Milestones' },
    { key: 'variations' as const, label: 'Variation Orders' },
    { key: 'audit' as const, label: 'Audit Trail' },
  ];

  return (
    <div className="w-full">
      {/* Header */}
      <div className="mb-6 flex items-start justify-between">
        <div>
          <Button variant="ghost" size="sm" onClick={onBack} className="mb-2">
            ← Back
          </Button>
          <h1 className="text-xl font-semibold text-secondary-900">
            {contract.contractNumber}
          </h1>
          <p className="mt-1 text-sm text-secondary-600">{contract.title}</p>
          <div className="mt-2 flex items-center gap-3">
            <ContractStatusBadge status={contract.status} />
            <span className="text-sm text-secondary-600">
              Created {formatLocaleDate(contract.createdAt)}
            </span>
          </div>
        </div>
      </div>

      {/* Tabs */}
      <div className="mb-6 border-b border-secondary-200">
        <nav className="-mb-px flex gap-6">
          {tabs.map((tab) => (
            <button
              key={tab.key}
              type="button"
              onClick={() => setActiveTab(tab.key)}
              className={`border-b-2 pb-3 text-sm font-medium transition-colors ${
                activeTab === tab.key
                  ? 'border-primary-600 text-primary-700'
                  : 'border-transparent text-secondary-500 hover:border-secondary-300 hover:text-secondary-700'
              }`}
            >
              {tab.label}
            </button>
          ))}
        </nav>
      </div>

      {/* Tab Content */}
      {activeTab === 'details' && (
        <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
          {/* Contract Details */}
          <div className="space-y-6 lg:col-span-2">
            <Card>
              <CardContent className="p-4">
                <h3 className="mb-3 text-base font-semibold text-secondary-900">
                  Contract Information
                </h3>
                <dl className="grid grid-cols-2 gap-x-4 gap-y-2 text-sm">
                  <dt className="text-secondary-600">Vendor</dt>
                  <dd className="font-medium">{contract.vendorName ?? '—'}</dd>
                  <dt className="text-secondary-600">Project</dt>
                  <dd className="font-medium">{contract.projectCode ?? '—'}</dd>
                  <dt className="text-secondary-600">Type</dt>
                  <dd className="font-medium">{contract.contractType}</dd>
                  <dt className="text-secondary-600">Original Value</dt>
                  <dd className="font-medium">{formatCurrency(contract.originalValue)}</dd>
                  <dt className="text-secondary-600">Current Value</dt>
                  <dd className="font-semibold text-primary-700">
                    {formatCurrency(contract.currentValue)}
                  </dd>
                  {contract.originalValue !== contract.currentValue && (
                    <>
                      <dt className="text-secondary-600">Value Change</dt>
                      <dd className={contract.currentValue > contract.originalValue ? 'text-red-600' : 'text-green-600'}>
                        {contract.currentValue > contract.originalValue ? '+' : ''}
                        {formatCurrency(contract.currentValue - contract.originalValue)}
                      </dd>
                    </>
                  )}
                  <dt className="text-secondary-600">Start Date</dt>
                  <dd>{formatLocaleDate(contract.startDate)}</dd>
                  <dt className="text-secondary-600">End Date</dt>
                  <dd>{formatLocaleDate(contract.endDate)}</dd>
                  {contract.revisedEndDate && (
                    <>
                      <dt className="text-secondary-600">Revised End Date</dt>
                      <dd className="text-orange-600">
                        {formatLocaleDate(contract.revisedEndDate)}
                      </dd>
                    </>
                  )}
                </dl>
              </CardContent>
            </Card>

            {/* Scope */}
            <Card>
              <CardContent className="p-4">
                <h3 className="mb-2 text-base font-semibold text-secondary-900">Scope</h3>
                <p className="whitespace-pre-wrap text-sm text-secondary-700">
                  {contract.scope}
                </p>
              </CardContent>
            </Card>
          </div>

          {/* Right column - Commercial Terms */}
          <div className="space-y-4">
            <Card>
              <CardContent className="p-4">
                <h4 className="mb-3 text-sm font-medium text-secondary-700">
                  Commercial Terms
                </h4>
                <dl className="space-y-2 text-sm">
                  <div className="flex justify-between">
                    <dt className="text-secondary-500">Payment Terms</dt>
                    <dd>{contract.paymentTerms ?? '—'}</dd>
                  </div>
                  <div className="flex justify-between">
                    <dt className="text-secondary-500">Retention</dt>
                    <dd>
                      {contract.retentionPercentage !== undefined
                        ? `${contract.retentionPercentage}%`
                        : '—'}
                    </dd>
                  </div>
                  <div className="flex justify-between">
                    <dt className="text-secondary-500">LD Rate</dt>
                    <dd>
                      {contract.liquidatedDamagesRate !== undefined
                        ? `${contract.liquidatedDamagesRate}%`
                        : '—'}
                    </dd>
                  </div>
                  <div className="flex justify-between">
                    <dt className="text-secondary-500">Defect Liability</dt>
                    <dd>
                      {contract.defectLiabilityDays !== undefined
                        ? `${contract.defectLiabilityDays} days`
                        : '—'}
                    </dd>
                  </div>
                  <div className="flex justify-between">
                    <dt className="text-secondary-500">Performance Bond</dt>
                    <dd>
                      {contract.performanceBondPercentage !== undefined
                        ? `${contract.performanceBondPercentage}%`
                        : '—'}
                    </dd>
                  </div>
                  <div className="flex justify-between">
                    <dt className="text-secondary-500">Advance Bond</dt>
                    <dd>
                      {contract.advancePaymentBondPercentage !== undefined
                        ? `${contract.advancePaymentBondPercentage}%`
                        : '—'}
                    </dd>
                  </div>
                </dl>
              </CardContent>
            </Card>

            {contract.insuranceRequirements && (
              <Card>
                <CardContent className="p-4">
                  <h4 className="mb-2 text-sm font-medium text-secondary-700">
                    Insurance Requirements
                  </h4>
                  <p className="text-sm text-secondary-600">
                    {contract.insuranceRequirements}
                  </p>
                </CardContent>
              </Card>
            )}

            {contract.changeOrderRules && (
              <Card>
                <CardContent className="p-4">
                  <h4 className="mb-2 text-sm font-medium text-secondary-700">
                    Change Order Rules
                  </h4>
                  <p className="text-sm text-secondary-600">
                    {contract.changeOrderRules}
                  </p>
                </CardContent>
              </Card>
            )}

            {contract.terminationClause && (
              <Card>
                <CardContent className="p-4">
                  <h4 className="mb-2 text-sm font-medium text-secondary-700">
                    Termination Clause
                  </h4>
                  <p className="text-sm text-secondary-600">
                    {contract.terminationClause}
                  </p>
                </CardContent>
              </Card>
            )}
          </div>
        </div>
      )}

      {activeTab === 'milestones' && (
        <Card>
          <CardContent className="p-4">
            {milestonesLoading ? (
              <div className="flex justify-center py-6">
                <div className="h-5 w-5 animate-spin rounded-full border-2 border-primary-600 border-t-transparent" />
              </div>
            ) : (
              <MilestoneTracker milestones={milestones ?? []} />
            )}
          </CardContent>
        </Card>
      )}

      {activeTab === 'variations' && (
        <Card>
          <CardContent className="p-4">
            {vosLoading ? (
              <div className="flex justify-center py-6">
                <div className="h-5 w-5 animate-spin rounded-full border-2 border-primary-600 border-t-transparent" />
              </div>
            ) : (
              <VariationOrderList
                variationOrders={variationOrders ?? []}
                onCreateVO={() => setShowVOModal(true)}
                canApprove
              />
            )}
          </CardContent>
        </Card>
      )}

      {activeTab === 'audit' && (
        <Card>
          <CardContent className="p-4">
            <ContractAuditTrail contractId={contractId} />
          </CardContent>
        </Card>
      )}

      {/* Create VO Modal */}
      <Modal
        isOpen={showVOModal}
        onClose={() => setShowVOModal(false)}
        title="Create Variation Order"
        size="document"
      >
        <CreateVOForm
          contractId={contractId}
          onSuccess={() => setShowVOModal(false)}
          onCancel={() => setShowVOModal(false)}
        />
      </Modal>
    </div>
  );
}
