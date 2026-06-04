import { useState } from 'react';
import { Button, Badge } from '@/components/ui';
import {
  DocumentSection,
  PageHeader,
  WorkflowStageBar,
} from '@/components/shared/operational-layout';
import { formatLocaleDateTime } from '@/lib/utils';
import { useRfq, usePublishRfq } from '../hooks/use-rfq';
import { VendorInvitation } from '../components/vendor-invitation';
import { ClarificationManagement } from '../components/clarification-management';
import { AddendumManagement } from '../components/addendum-management';
import { BidList } from '../components/bid-list';
import type { RfqStatus } from '../types';

interface RfqDetailPageProps {
  rfqId: string;
  onBack: () => void;
}

type TabId = 'vendors' | 'clarifications' | 'addendums' | 'bids';

const tabs: Array<{ id: TabId; label: string; description: string }> = [
  { id: 'vendors', label: 'Supplier Selection', description: 'Invite and track supplier responses.' },
  { id: 'clarifications', label: 'Clarifications', description: 'Vendor questions and buyer answers.' },
  { id: 'addendums', label: 'Addendums', description: 'Controlled RFQ changes distributed to vendors.' },
  { id: 'bids', label: 'Vendor Offers', description: 'Submitted quotations and sealed bid visibility.' },
];

const statusVariant: Record<RfqStatus, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
  draft: 'default',
  published: 'info',
  clarification: 'info',
  closed: 'warning',
  evaluation: 'warning',
  awarded: 'success',
  cancelled: 'danger',
};

const workflowStatusMap: Record<RfqStatus, string> = {
  draft: 'draft',
  published: 'published',
  clarification: 'published',
  closed: 'bids',
  evaluation: 'comparison',
  awarded: 'award',
  cancelled: 'draft',
};

const rfqWorkflowStages = [
  { label: 'Draft', value: 'draft' },
  { label: 'Published', value: 'published' },
  { label: 'Vendor Offers', value: 'bids' },
  { label: 'Comparison', value: 'comparison' },
  { label: 'Award', value: 'award' },
  { label: 'PO', value: 'po' },
];

export function RfqDetailPage({ rfqId, onBack }: RfqDetailPageProps) {
  const [activeTab, setActiveTab] = useState<TabId>('vendors');
  const { data: rfq, isLoading } = useRfq(rfqId);
  const publishRfq = usePublishRfq(rfqId);

  if (isLoading || !rfq) {
    return (
      <div className="flex justify-center py-12">
        <div className="h-8 w-8 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
      </div>
    );
  }

  const canPublish = rfq.status === 'draft';
  const canCreateAddendum = ['published', 'clarification'].includes(rfq.status);
  const activeTabConfig = tabs.find((tab) => tab.id === activeTab);

  return (
    <div className="w-full space-y-6">
      <PageHeader
        eyebrow="Purchase / Goods Order / RFQ"
        title={`${rfq.rfqNumber} - ${rfq.title}`}
        description="Select suppliers, publish RFQ, manage clarification/addendum, and collect vendor offers for comparison."
        meta={
          <>
            <Badge variant={statusVariant[rfq.status]}>
              {rfq.status.charAt(0).toUpperCase() + rfq.status.slice(1)}
            </Badge>
            <span className="text-sm text-secondary-600">Level {rfq.level}</span>
            <span className="text-sm text-secondary-600">
              Deadline {formatLocaleDateTime(rfq.submissionDeadline)}
            </span>
          </>
        }
        actions={
          <>
            <Button variant="ghost" onClick={onBack}>
              Back to List
            </Button>
            {canPublish && (
              <Button
                onClick={() => publishRfq.mutate()}
                isLoading={publishRfq.isPending}
                className="bg-amber-500 text-slate-950 hover:bg-amber-400 focus:ring-amber-500"
              >
                Publish RFQ
              </Button>
            )}
          </>
        }
      />

      <WorkflowStageBar
        current={workflowStatusMap[rfq.status]}
        stages={rfqWorkflowStages}
      />

      <DocumentSection
        title="RFQ Header"
        description="RFQ controls used for supplier selection, bid visibility, and evaluation."
      >
        <dl className="grid grid-cols-2 gap-x-4 gap-y-2 text-sm md:grid-cols-4">
          <div>
            <dt className="text-secondary-500">Submission Deadline</dt>
            <dd className="font-medium text-secondary-900">
              {formatLocaleDateTime(rfq.submissionDeadline)}
            </dd>
          </div>
          <div>
            <dt className="text-secondary-500">Evaluation Weights</dt>
            <dd className="font-medium text-secondary-900">
              Tech {rfq.technicalWeight}% / Comm {rfq.commercialWeight}%
            </dd>
          </div>
          <div>
            <dt className="text-secondary-500">Bid Validity</dt>
            <dd className="font-medium text-secondary-900">{rfq.bidValidityDays} days</dd>
          </div>
          <div>
            <dt className="text-secondary-500">Sealed Bidding</dt>
            <dd className="font-medium text-secondary-900">
              {rfq.sealedBidding ? 'Yes' : 'No'}
              {rfq.sealedBidding && rfq.bidOpeningTime && (
                <span className="block text-xs text-secondary-500">
                  Opens: {formatLocaleDateTime(rfq.bidOpeningTime)}
                </span>
              )}
            </dd>
          </div>
        </dl>
      </DocumentSection>

      <div className="border-b border-secondary-200">
        <nav className="-mb-px flex flex-wrap gap-6" aria-label="RFQ sections">
          {tabs.map((tab) => (
            <button
              key={tab.id}
              type="button"
              className={`border-b-2 pb-3 text-sm font-medium transition-colors ${
                activeTab === tab.id
                  ? 'border-primary-600 text-primary-600'
                  : 'border-transparent text-secondary-500 hover:border-secondary-300 hover:text-secondary-700'
              }`}
              onClick={() => setActiveTab(tab.id)}
            >
              {tab.label}
            </button>
          ))}
        </nav>
      </div>

      <DocumentSection
        title={activeTabConfig?.label ?? 'RFQ Section'}
        description={activeTabConfig?.description ?? 'RFQ section controls.'}
      >
        {activeTab === 'vendors' && <VendorInvitation rfq={rfq} />}
        {activeTab === 'clarifications' && <ClarificationManagement rfqId={rfq.id} />}
        {activeTab === 'addendums' && (
          <AddendumManagement rfqId={rfq.id} canCreate={canCreateAddendum} />
        )}
        {activeTab === 'bids' && <BidList rfq={rfq} />}
      </DocumentSection>
    </div>
  );
}
