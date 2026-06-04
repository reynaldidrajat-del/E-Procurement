import { useState } from 'react';
import { Button, Badge, Modal, Card, CardHeader, CardTitle, CardContent } from '@/components/ui';
import { formatLocaleDate } from '@/lib/utils';
import { EditProjectForm } from '../components/edit-project-form';
import { WBSTreeView } from '../components/wbs-tree-view';
import { WBSForm } from '../components/wbs-form';
import { CostCodeList } from '../components/cost-code-list';
import { CostCodeForm } from '../components/cost-code-form';
import { BudgetSummary } from '../components/budget-summary';
import { BudgetUploadForm } from '../components/budget-upload-form';
import { BudgetLockForm } from '../components/budget-lock-form';
import { BudgetLineForm } from '../components/budget-line-form';
import { BudgetTransferForm } from '../components/budget-transfer-form';
import { BudgetTransferHistory } from '../components/budget-transfer-history';
import type { Project } from '../types';

interface ProjectDetailPageProps {
  project: Project;
  onBack: () => void;
}

type ActiveTab = 'overview' | 'wbs' | 'cost-codes' | 'budget';

const statusVariant: Record<string, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
  draft: 'default',
  active: 'success',
  on_hold: 'warning',
  completed: 'info',
  cancelled: 'danger',
};

const statusLabel: Record<string, string> = {
  draft: 'Draft',
  active: 'Active',
  on_hold: 'On Hold',
  completed: 'Completed',
  cancelled: 'Cancelled',
};

export function ProjectDetailPage({ project, onBack }: ProjectDetailPageProps) {
  const [activeTab, setActiveTab] = useState<ActiveTab>('overview');
  const [showEditModal, setShowEditModal] = useState(false);
  const [showWBSModal, setShowWBSModal] = useState(false);
  const [wbsParentId, setWbsParentId] = useState<string | undefined>(undefined);
  const [showCostCodeModal, setShowCostCodeModal] = useState(false);
  const [showBudgetUploadModal, setShowBudgetUploadModal] = useState(false);
  const [showBudgetLineModal, setShowBudgetLineModal] = useState(false);
  const [showBudgetTransferModal, setShowBudgetTransferModal] = useState(false);

  const handleCreateWBS = (parentId?: string) => {
    setWbsParentId(parentId);
    setShowWBSModal(true);
  };

  const tabs: { key: ActiveTab; label: string }[] = [
    { key: 'overview', label: 'Overview' },
    { key: 'wbs', label: 'WBS' },
    { key: 'cost-codes', label: 'Cost Codes' },
    { key: 'budget', label: 'Budget' },
  ];

  return (
    <div className="w-full">
      <div className="mb-6 flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
        <div className="flex items-center gap-4">
          <Button variant="ghost" size="sm" onClick={onBack}>
            Back
          </Button>
          <div>
            <div className="flex flex-wrap items-center gap-2">
              <h1 className="text-xl font-semibold text-secondary-900">{project.name}</h1>
              <Badge variant={statusVariant[project.status] ?? 'default'}>
                {statusLabel[project.status] ?? project.status}
              </Badge>
            </div>
            <p className="text-sm text-secondary-500">
              Code: <span className="font-mono">{project.projectCode}</span>
              {project.location && <> - {project.location}</>}
            </p>
          </div>
        </div>
        <Button variant="outline" size="sm" onClick={() => setShowEditModal(true)}>
          Edit Project
        </Button>
      </div>

      <div className="mb-6 border-b border-secondary-200">
        <nav className="-mb-px flex gap-6 overflow-x-auto">
          {tabs.map((tab) => (
            <button
              key={tab.key}
              type="button"
              onClick={() => setActiveTab(tab.key)}
              className={`whitespace-nowrap border-b-2 pb-3 text-sm font-medium transition-colors ${
                activeTab === tab.key
                  ? 'border-primary-600 text-primary-600'
                  : 'border-transparent text-secondary-500 hover:border-secondary-300 hover:text-secondary-700'
              }`}
            >
              {tab.label}
            </button>
          ))}
        </nav>
      </div>

      {activeTab === 'overview' && (
        <Card>
          <CardHeader>
            <CardTitle>Project Details</CardTitle>
          </CardHeader>
          <CardContent>
            <dl className="grid gap-4 sm:grid-cols-2">
              <div>
                <dt className="text-sm font-medium text-secondary-500">Project Code</dt>
                <dd className="mt-1 font-mono text-sm text-secondary-900">{project.projectCode}</dd>
              </div>
              <div>
                <dt className="text-sm font-medium text-secondary-500">Status</dt>
                <dd className="mt-1">
                  <Badge variant={statusVariant[project.status] ?? 'default'}>
                    {statusLabel[project.status] ?? project.status}
                  </Badge>
                </dd>
              </div>
              <div>
                <dt className="text-sm font-medium text-secondary-500">Location</dt>
                <dd className="mt-1 text-sm text-secondary-900">{project.location ?? '-'}</dd>
              </div>
              <div>
                <dt className="text-sm font-medium text-secondary-500">Start Date</dt>
                <dd className="mt-1 text-sm text-secondary-900">{project.startDate ?? '-'}</dd>
              </div>
              <div>
                <dt className="text-sm font-medium text-secondary-500">End Date</dt>
                <dd className="mt-1 text-sm text-secondary-900">{project.endDate ?? '-'}</dd>
              </div>
              <div>
                <dt className="text-sm font-medium text-secondary-500">Created</dt>
                <dd className="mt-1 text-sm text-secondary-900">{formatLocaleDate(project.createdAt)}</dd>
              </div>
            </dl>
          </CardContent>
        </Card>
      )}

      {activeTab === 'wbs' && (
        <WBSTreeView projectId={project.id} onCreateWBS={handleCreateWBS} />
      )}

      {activeTab === 'cost-codes' && (
        <CostCodeList projectId={project.id} onCreateCostCode={() => setShowCostCodeModal(true)} />
      )}

      {activeTab === 'budget' && (
        <div className="space-y-6">
          <div className="flex flex-col gap-3 rounded-lg border border-secondary-200 bg-white px-4 py-4 shadow-sm lg:flex-row lg:items-center lg:justify-between">
            <div>
              <h2 className="text-base font-semibold text-secondary-900">Project Budget Workspace</h2>
              <p className="mt-1 text-sm text-secondary-500">
                Manage overview, detailed lines, transfers, and outside-budget exposure from one place.
              </p>
            </div>
            <div className="flex flex-wrap gap-2">
              <Button size="sm" variant="outline" onClick={() => setShowBudgetUploadModal(true)}>
                Upload Budget
              </Button>
              <Button size="sm" variant="outline" onClick={() => setShowBudgetLineModal(true)}>
                Add Line
              </Button>
              <Button size="sm" onClick={() => setShowBudgetTransferModal(true)}>
                Transfer Budget
              </Button>
            </div>
          </div>
          <BudgetSummary projectId={project.id} />
          <BudgetTransferHistory projectId={project.id} />
          <BudgetLockForm projectId={project.id} onSuccess={() => { /* refresh handled by query invalidation */ }} />
        </div>
      )}

      <Modal
        isOpen={showEditModal}
        onClose={() => setShowEditModal(false)}
        title="Edit Project"
        size="xl"
      >
        <EditProjectForm
          project={project}
          onSuccess={() => setShowEditModal(false)}
          onCancel={() => setShowEditModal(false)}
        />
      </Modal>

      <Modal
        isOpen={showWBSModal}
        onClose={() => setShowWBSModal(false)}
        title={wbsParentId ? 'Add Child WBS' : 'Add Root WBS'}
        size="md"
      >
        <WBSForm
          projectId={project.id}
          parentId={wbsParentId}
          onSuccess={() => setShowWBSModal(false)}
          onCancel={() => setShowWBSModal(false)}
        />
      </Modal>

      <Modal
        isOpen={showCostCodeModal}
        onClose={() => setShowCostCodeModal(false)}
        title="Add Cost Code"
        size="md"
      >
        <CostCodeForm
          projectId={project.id}
          onSuccess={() => setShowCostCodeModal(false)}
          onCancel={() => setShowCostCodeModal(false)}
        />
      </Modal>

      <Modal
        isOpen={showBudgetUploadModal}
        onClose={() => setShowBudgetUploadModal(false)}
        title="Upload Budget"
        size="document"
      >
        <BudgetUploadForm
          projectId={project.id}
          onSuccess={() => setShowBudgetUploadModal(false)}
          onCancel={() => setShowBudgetUploadModal(false)}
        />
      </Modal>

      <Modal
        isOpen={showBudgetLineModal}
        onClose={() => setShowBudgetLineModal(false)}
        title="Add Budget Line"
        size="xl"
      >
        <BudgetLineForm
          projectId={project.id}
          onSuccess={() => setShowBudgetLineModal(false)}
          onCancel={() => setShowBudgetLineModal(false)}
        />
      </Modal>

      <Modal
        isOpen={showBudgetTransferModal}
        onClose={() => setShowBudgetTransferModal(false)}
        title="Transfer Budget"
        size="xl"
      >
        <BudgetTransferForm
          projectId={project.id}
          onSuccess={() => setShowBudgetTransferModal(false)}
          onCancel={() => setShowBudgetTransferModal(false)}
        />
      </Modal>
    </div>
  );
}
