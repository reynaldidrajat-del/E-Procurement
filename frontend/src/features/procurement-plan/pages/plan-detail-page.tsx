import { useState } from 'react';
import { Button, Badge, Modal } from '@/components/ui';
import { useProcurementPlan, useApprovePlan } from '../hooks/use-procurement-plans';
import { PackageList } from '../components/package-list';
import { PackageForm } from '../components/package-form';
import { RoadmapView } from '../components/roadmap-view';
import { BudgetAllocation } from '../components/budget-allocation';
import type { ProcurementPackage } from '../types';

interface PlanDetailPageProps {
  planId: string;
  onBack: () => void;
}

const statusVariant: Record<string, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
  draft: 'default',
  submitted: 'info',
  approved: 'success',
  locked: 'success',
  revised: 'warning',
  rejected: 'danger',
};

const statusLabel: Record<string, string> = {
  draft: 'Draft',
  submitted: 'Submitted',
  approved: 'Approved',
  locked: 'Locked',
  revised: 'Revised',
  rejected: 'Rejected',
};

export function PlanDetailPage({ planId, onBack }: PlanDetailPageProps) {
  const { data: plan, isLoading } = useProcurementPlan(planId);
  const approvePlan = useApprovePlan(planId);
  const [showPackageModal, setShowPackageModal] = useState(false);
  const [editingPackage, setEditingPackage] = useState<ProcurementPackage | undefined>(undefined);
  const [activeTab, setActiveTab] = useState<'packages' | 'roadmap' | 'budget'>('packages');

  if (isLoading) {
    return (
      <div className="flex justify-center py-8">
        <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
      </div>
    );
  }

  if (!plan) {
    return (
      <div className="w-full">
        <p className="text-secondary-500">Plan not found.</p>
        <Button variant="outline" onClick={onBack} className="mt-4">
          Back to Plans
        </Button>
      </div>
    );
  }

  const isApproved = plan.status === 'approved' || plan.status === 'locked';

  const handleAddPackage = () => {
    setEditingPackage(undefined);
    setShowPackageModal(true);
  };

  const handleEditPackage = (pkg: ProcurementPackage) => {
    setEditingPackage(pkg);
    setShowPackageModal(true);
  };

  const handlePackageSuccess = () => {
    setShowPackageModal(false);
    setEditingPackage(undefined);
  };

  const handleApprove = () => {
    approvePlan.mutate();
  };

  return (
    <div className="w-full">
      {/* Header */}
      <div className="mb-6 flex items-center justify-between">
        <div className="flex items-center gap-4">
          <Button variant="outline" size="sm" onClick={onBack}>
            ← Back
          </Button>
          <div>
            <h1 className="text-xl font-semibold text-secondary-900">
              {plan.planName}
            </h1>
            <p className="text-sm text-secondary-500">
              Project: {plan.projectCode ?? plan.projectId.slice(0, 8)} | 
              FY: {plan.fiscalYear} | 
              WBS: {plan.wbsCode ?? (plan.wbsId ? plan.wbsId.slice(0, 8) : '-')} | 
              Cost Code: {plan.costCodeCode ?? (plan.costCodeId ? plan.costCodeId.slice(0, 8) : '-')}
            </p>
          </div>
        </div>
        <div className="flex items-center gap-3">
          <Badge variant={statusVariant[plan.status] ?? 'default'}>
            {statusLabel[plan.status] ?? plan.status}
          </Badge>
          {plan.status === 'draft' && (
            <Button
              size="sm"
              onClick={handleApprove}
              isLoading={approvePlan.isPending}
            >
              Approve & Lock Baseline
            </Button>
          )}
        </div>
      </div>

      {/* Tabs */}
      <div className="mb-6 border-b border-secondary-200">
        <nav className="-mb-px flex gap-6">
          <button
            type="button"
            className={`border-b-2 pb-3 text-sm font-medium ${
              activeTab === 'packages'
                ? 'border-primary-600 text-primary-600'
                : 'border-transparent text-secondary-500 hover:text-secondary-700'
            }`}
            onClick={() => setActiveTab('packages')}
          >
            Packages
          </button>
          <button
            type="button"
            className={`border-b-2 pb-3 text-sm font-medium ${
              activeTab === 'roadmap'
                ? 'border-primary-600 text-primary-600'
                : 'border-transparent text-secondary-500 hover:text-secondary-700'
            }`}
            onClick={() => setActiveTab('roadmap')}
          >
            Roadmap
          </button>
          <button
            type="button"
            className={`border-b-2 pb-3 text-sm font-medium ${
              activeTab === 'budget'
                ? 'border-primary-600 text-primary-600'
                : 'border-transparent text-secondary-500 hover:text-secondary-700'
            }`}
            onClick={() => setActiveTab('budget')}
          >
            Budget Allocation
          </button>
        </nav>
      </div>

      {/* Tab content */}
      {activeTab === 'packages' && (
        <PackageList
          planId={planId}
          onAddPackage={handleAddPackage}
          onEditPackage={handleEditPackage}
        />
      )}

      {activeTab === 'roadmap' && <RoadmapView planId={planId} />}

      {activeTab === 'budget' && <BudgetAllocation planId={planId} />}

      {/* Package modal */}
      <Modal
        isOpen={showPackageModal}
        onClose={() => setShowPackageModal(false)}
        title={editingPackage ? 'Edit Package' : 'Add Package'}
        size="document"
      >
        <PackageForm
          planId={planId}
          existingPackage={editingPackage}
          isBaseLocked={isApproved}
          onSuccess={handlePackageSuccess}
          onCancel={() => setShowPackageModal(false)}
        />
      </Modal>
    </div>
  );
}
