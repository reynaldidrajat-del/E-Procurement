import { useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { Modal } from '@/components/ui';
import { PlanList } from '../components/plan-list';
import { CreatePlanForm } from '../components/create-plan-form';
import { PlanDetailPage } from './plan-detail-page';
import type { ProcurementPlan } from '../types';

interface PlansPageProps {
  onSelectPlan?: (plan: ProcurementPlan) => void;
}

export function PlansPage({ onSelectPlan }: PlansPageProps) {
  const [showCreateModal, setShowCreateModal] = useState(false);
  const navigate = useNavigate();
  const { id } = useParams<{ id: string }>();

  const handleSelectPlan = (plan: ProcurementPlan) => {
    if (onSelectPlan) {
      onSelectPlan(plan);
    } else {
      navigate(`/procurement-plan/${plan.id}`);
    }
  };

  if (id) {
    return <PlanDetailPage planId={id} onBack={() => navigate('/procurement-plan')} />;
  }

  return (
    <div className="w-full">
      <PlanList
        onCreatePlan={() => setShowCreateModal(true)}
        onSelectPlan={handleSelectPlan}
      />

      <Modal
        isOpen={showCreateModal}
        onClose={() => setShowCreateModal(false)}
        title="Create Procurement Plan"
        size="document"
      >
        <CreatePlanForm
          onSuccess={() => setShowCreateModal(false)}
          onCancel={() => setShowCreateModal(false)}
        />
      </Modal>
    </div>
  );
}
