import { useEffect, useMemo, useState } from 'react';
import { Button, Badge, Modal, Card, CardHeader, CardTitle, CardContent, Select } from '@/components/ui';
import { getApiErrorMessage } from '@/lib/api';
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
import { ProjectBudgetDashboard } from '../components/project-budget-dashboard';
import { ProjectBudgetForm } from '../components/project-budget-form';
import { WBSBudgetAllocationTable } from '../components/wbs-budget-allocation-table';
import { BOQManagementTable } from '../components/boq-management-table';
import { BudgetIncreaseRequestForm } from '../components/budget-increase-request-form';
import { BudgetIncreaseRequestList } from '../components/budget-increase-request-list';
import { BudgetTimelineChart } from '../components/budget-timeline-chart';
import { BudgetVersionHistory } from '../components/budget-version-history';
import { useWBSTree } from '../hooks/use-wbs';
import { useProjectBudget } from '../hooks/use-project-budget';
import { useSubmitProject } from '../hooks/use-projects';
import type { Project, WBSNode } from '../types';

interface ProjectDetailPageProps {
  project: Project;
  onBack: () => void;
}

type ActiveTab = 'overview' | 'wbs' | 'cost-codes';

const statusVariant: Record<string, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
  draft: 'default',
  submitted: 'info',
  in_review: 'warning',
  need_revision: 'warning',
  rejected: 'danger',
  active: 'success',
  on_hold: 'warning',
  completed: 'info',
  cancelled: 'danger',
};

const statusLabel: Record<string, string> = {
  draft: 'Draft',
  submitted: 'Submitted',
  in_review: 'In Review',
  need_revision: 'Need Revision',
  rejected: 'Rejected',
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
  const [showProjectBudgetModal, setShowProjectBudgetModal] = useState(false);
  const [showBudgetIncreaseModal, setShowBudgetIncreaseModal] = useState(false);

  const handleCreateWBS = (parentId?: string) => {
    setWbsParentId(parentId);
    setShowWBSModal(true);
  };

  const tabs: { key: ActiveTab; label: string }[] = [
    { key: 'overview', label: 'Overview' },
    { key: 'wbs', label: 'WBS' },
    { key: 'cost-codes', label: 'Cost Codes' },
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
        <div className="flex flex-wrap gap-2 lg:justify-end">
          <ProjectWorkflowAction project={project} />
          <Button variant="outline" size="sm" onClick={() => setShowEditModal(true)}>
            Edit Project
          </Button>
        </div>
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
        <div className="space-y-6">
          <ProjectOverviewCard project={project} />
          <ProjectBudgetWorkspace
            projectId={project.id}
            onCreateProjectBudget={() => setShowProjectBudgetModal(true)}
            onUploadBudget={() => setShowBudgetUploadModal(true)}
            onAddBudgetLine={() => setShowBudgetLineModal(true)}
            onTransferBudgetLine={() => setShowBudgetTransferModal(true)}
            onRequestBudgetIncrease={() => setShowBudgetIncreaseModal(true)}
          />
        </div>
      )}

      {activeTab === 'wbs' && (
        <div className="space-y-6">
          <WBSTreeView projectId={project.id} onCreateWBS={handleCreateWBS} />
          <Card>
            <CardHeader>
              <CardTitle>BOQ Management</CardTitle>
              <p className="mt-1 text-sm text-secondary-500">
                Manage bill of quantities by WBS and connect available quantities to purchase requests.
              </p>
            </CardHeader>
            <CardContent>
              <ProjectBOQWorkspace projectId={project.id} />
            </CardContent>
          </Card>
        </div>
      )}

      {activeTab === 'cost-codes' && (
        <CostCodeList projectId={project.id} onCreateCostCode={() => setShowCostCodeModal(true)} />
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
        isOpen={showProjectBudgetModal}
        onClose={() => setShowProjectBudgetModal(false)}
        title="Set Project Budget"
        size="md"
      >
        <ProjectBudgetForm
          projectId={project.id}
          onSuccess={() => setShowProjectBudgetModal(false)}
          onCancel={() => setShowProjectBudgetModal(false)}
        />
      </Modal>

      <Modal
        isOpen={showBudgetIncreaseModal}
        onClose={() => setShowBudgetIncreaseModal(false)}
        title="Request Budget Increase"
        size="lg"
      >
        <BudgetIncreaseRequestForm
          projectId={project.id}
          onSuccess={() => setShowBudgetIncreaseModal(false)}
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
        title="Transfer Budget Line"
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

const submittableProjectStatuses = new Set<Project['status']>([
  'draft',
  'need_revision',
  'rejected',
]);

function ProjectWorkflowAction({ project }: { project: Project }) {
  const { data: projectBudget, isLoading: isBudgetLoading } = useProjectBudget(project.id);
  const submitProject = useSubmitProject(project.id);
  const isSubmittable = submittableProjectStatuses.has(project.status);

  if (!isSubmittable) {
    return null;
  }

  const budgetReady = projectBudget?.status === 'active' || projectBudget?.status === 'revised';
  const disabled = isBudgetLoading || !budgetReady;

  return (
    <div className="flex flex-col items-start gap-1 sm:items-end">
      <Button
        size="sm"
        onClick={() => submitProject.mutate()}
        isLoading={submitProject.isPending}
        disabled={disabled}
        title={budgetReady ? 'Submit project for approval' : 'Activate project budget before submit'}
      >
        Submit for Approval
      </Button>
      {submitProject.error && (
        <p className="text-xs text-red-600">
          {getApiErrorMessage(submitProject.error, 'Failed to submit project approval.')}
        </p>
      )}
    </div>
  );
}

function ProjectOverviewCard({ project }: { project: Project }) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Project Details</CardTitle>
      </CardHeader>
      <CardContent>
        <dl className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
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
  );
}

interface ProjectBudgetWorkspaceProps {
  projectId: string;
  onCreateProjectBudget: () => void;
  onUploadBudget: () => void;
  onAddBudgetLine: () => void;
  onTransferBudgetLine: () => void;
  onRequestBudgetIncrease: () => void;
}

function ProjectBudgetWorkspace({
  projectId,
  onCreateProjectBudget,
  onUploadBudget,
  onAddBudgetLine,
  onTransferBudgetLine,
  onRequestBudgetIncrease,
}: ProjectBudgetWorkspaceProps) {
  const { data: projectBudget, isLoading: isProjectBudgetLoading } = useProjectBudget(projectId);

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-3 rounded-lg border border-secondary-200 bg-white px-4 py-4 shadow-sm lg:flex-row lg:items-center lg:justify-between">
        <div>
          <h2 className="text-base font-semibold text-secondary-900">Budget Control</h2>
          <p className="mt-1 text-sm text-secondary-500">
            Manage project budget, budget lines, transfers, and approved budget changes.
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          {!projectBudget && (
            <Button
              size="sm"
              variant="outline"
              onClick={onCreateProjectBudget}
              disabled={isProjectBudgetLoading}
            >
              Set Project Budget
            </Button>
          )}
          <Button size="sm" variant="outline" onClick={onUploadBudget}>
            Upload Budget
          </Button>
          <Button size="sm" variant="outline" onClick={onAddBudgetLine}>
            Add Line
          </Button>
          <Button size="sm" onClick={onTransferBudgetLine}>
            Transfer Budget Line
          </Button>
        </div>
      </div>

      <ProjectBudgetDashboard
        projectId={projectId}
        onCreateBudget={onCreateProjectBudget}
        onRequestIncrease={onRequestBudgetIncrease}
      />

      <Card>
        <CardHeader>
          <CardTitle>WBS Budget Allocation</CardTitle>
          <p className="mt-1 text-sm text-secondary-500">
            Auto-calculated from WBS budget lines and usage.
          </p>
        </CardHeader>
        <CardContent>
          <WBSBudgetAllocationTable projectId={projectId} />
        </CardContent>
      </Card>

      <BudgetTimelineChart projectId={projectId} />
      <BudgetIncreaseRequestList projectId={projectId} />
      <BudgetVersionHistory projectId={projectId} />
      <BudgetSummary projectId={projectId} />
      <BudgetTransferHistory projectId={projectId} />
      <BudgetLockForm projectId={projectId} onSuccess={() => { /* refresh handled by query invalidation */ }} />
    </div>
  );
}

interface WBSSelectOption {
  node: WBSNode;
  label: string;
  isParent: boolean;
}

function hasChildWBS(node: WBSNode): boolean {
  return (node.children?.length ?? 0) > 0;
}

function flattenWBSSelectOptions(nodes: WBSNode[], prefix = ''): WBSSelectOption[] {
  return nodes.flatMap((node) => {
    const isParent = hasChildWBS(node);
    const label = `${prefix}${node.code} - ${node.name}${isParent ? ' (parent - aggregate only)' : ''}`;

    return [
      { node, label, isParent },
      ...flattenWBSSelectOptions(node.children ?? [], `${prefix}  `),
    ];
  });
}

function ProjectBOQWorkspace({ projectId }: { projectId: string }) {
  const { data: wbsTree = [], isLoading } = useWBSTree(projectId);
  const wbsOptions = useMemo(() => flattenWBSSelectOptions(wbsTree), [wbsTree]);
  const lineTargetOptions = useMemo(
    () => wbsOptions.filter((option) => !option.isParent),
    [wbsOptions],
  );
  const [selectedWbsId, setSelectedWbsId] = useState('');

  useEffect(() => {
    if (lineTargetOptions.length === 0) {
      setSelectedWbsId('');
      return;
    }

    const selectedOption = lineTargetOptions.find((option) => option.node.id === selectedWbsId);
    const firstLineTarget = lineTargetOptions[0];
    if (!selectedOption && firstLineTarget) {
      setSelectedWbsId(firstLineTarget.node.id);
    }
  }, [lineTargetOptions, selectedWbsId]);

  const selectedWbs = lineTargetOptions.find((option) => option.node.id === selectedWbsId)?.node;

  if (isLoading) {
    return (
      <div className="flex justify-center py-8">
        <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
      </div>
    );
  }

  if (wbsOptions.length === 0) {
    return (
      <div className="rounded-md border border-dashed border-secondary-300 p-6 text-center text-sm text-secondary-500">
        Create WBS nodes first to manage BOQ lines.
      </div>
    );
  }

  if (lineTargetOptions.length === 0) {
    return (
      <div className="rounded-md border border-dashed border-secondary-300 p-6 text-center text-sm text-secondary-500">
        Add a leaf WBS node before managing BOQ lines. Parent WBS totals are accumulated from their child WBS nodes.
      </div>
    );
  }

  return (
    <div className="space-y-4">
      <div className="max-w-xl">
        <Select
          label="WBS"
          value={selectedWbsId}
          onChange={(event) => setSelectedWbsId(event.target.value)}
          helperText="Parent WBS nodes are aggregate-only. Add BOQ lines to leaf WBS nodes."
          options={wbsOptions.map((option) => ({
            value: option.node.id,
            label: option.label,
            disabled: option.isParent,
          }))}
        />
      </div>

      {selectedWbs ? (
        <BOQManagementTable projectId={projectId} wbsId={selectedWbs.id} />
      ) : (
        <div className="rounded-md border border-dashed border-secondary-300 p-6 text-center text-sm text-secondary-500">
          Select a WBS to manage BOQ lines.
        </div>
      )}
    </div>
  );
}
