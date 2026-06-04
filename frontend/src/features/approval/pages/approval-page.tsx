import { useState } from 'react';
import { PendingApprovalsList } from '../components/pending-approvals-list';
import { ApprovalActions } from '../components/approval-actions';
import { ApprovalHistoryTimeline } from '../components/approval-history-timeline';
import { DoaMatrixTable } from '../components/doa-matrix-table';
import { DelegateManagement } from '../components/delegate-management';
import type { ApprovalRequest } from '../types';

type TabView = 'pending' | 'matrix' | 'delegates';

type ViewState =
  | { mode: 'tabs' }
  | { mode: 'detail'; approval: ApprovalRequest };

export function ApprovalPage() {
  const [activeTab, setActiveTab] = useState<TabView>('pending');
  const [view, setView] = useState<ViewState>({ mode: 'tabs' });

  if (view.mode === 'detail') {
    return (
      <div className="space-y-6">
        <div className="flex items-center gap-4">
          <button
            onClick={() => setView({ mode: 'tabs' })}
            className="text-sm text-primary-600 hover:text-primary-800"
          >
            ← Back to Approvals
          </button>
          <h1 className="text-xl font-semibold text-secondary-900">
            Approval Detail
          </h1>
        </div>

        <ApprovalActions
          approval={view.approval}
          onActionComplete={() => setView({ mode: 'tabs' })}
        />

        <ApprovalHistoryTimeline approval={view.approval} />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <h1 className="text-xl font-semibold text-secondary-900">Approval Workflow</h1>

      {/* Tab Navigation */}
      <div className="border-b border-secondary-200">
        <nav className="-mb-px flex gap-6">
          <button
            onClick={() => setActiveTab('pending')}
            className={`border-b-2 pb-3 text-sm font-medium transition-colors ${
              activeTab === 'pending'
                ? 'border-primary-500 text-primary-600'
                : 'border-transparent text-secondary-500 hover:border-secondary-300 hover:text-secondary-700'
            }`}
          >
            Pending Approvals
          </button>
          <button
            onClick={() => setActiveTab('matrix')}
            className={`border-b-2 pb-3 text-sm font-medium transition-colors ${
              activeTab === 'matrix'
                ? 'border-primary-500 text-primary-600'
                : 'border-transparent text-secondary-500 hover:border-secondary-300 hover:text-secondary-700'
            }`}
          >
            DoA Matrix
          </button>
          <button
            onClick={() => setActiveTab('delegates')}
            className={`border-b-2 pb-3 text-sm font-medium transition-colors ${
              activeTab === 'delegates'
                ? 'border-primary-500 text-primary-600'
                : 'border-transparent text-secondary-500 hover:border-secondary-300 hover:text-secondary-700'
            }`}
          >
            Delegates
          </button>
        </nav>
      </div>

      {/* Tab Content */}
      {activeTab === 'pending' && (
        <PendingApprovalsList
          onSelectApproval={(approval) => setView({ mode: 'detail', approval })}
        />
      )}
      {activeTab === 'matrix' && <DoaMatrixTable />}
      {activeTab === 'delegates' && <DelegateManagement />}
    </div>
  );
}
