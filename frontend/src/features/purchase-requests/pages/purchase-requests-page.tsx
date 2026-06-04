import { useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { Modal } from '@/components/ui';
import { PRList } from '../components/pr-list';
import { CreatePRForm } from '../components/create-pr-form';
import { PRDetailPage } from './pr-detail-page';
import type { PurchaseRequest } from '../types';

interface PurchaseRequestsPageProps {
  onSelectPR?: (pr: PurchaseRequest) => void;
}

export function PurchaseRequestsPage({ onSelectPR }: PurchaseRequestsPageProps) {
  const [showCreateModal, setShowCreateModal] = useState(false);
  const navigate = useNavigate();
  const { id } = useParams<{ id: string }>();

  const handleSelectPR = (pr: PurchaseRequest) => {
    if (onSelectPR) {
      onSelectPR(pr);
    } else {
      navigate(`/purchase-requests/${pr.id}`);
    }
  };

  const handleCreateSuccess = (prId: string) => {
    setShowCreateModal(false);
    handleSelectPR({ id: prId } as PurchaseRequest);
  };

  if (id) {
    return <PRDetailPage prId={id} onBack={() => navigate('/purchase-requests')} />;
  }

  return (
    <div className="w-full">
      <PRList
        onCreatePR={() => setShowCreateModal(true)}
        onSelectPR={handleSelectPR}
      />

      <Modal
        isOpen={showCreateModal}
        onClose={() => setShowCreateModal(false)}
        title="Create Purchase Request"
        size="document"
      >
        <CreatePRForm
          onSuccess={handleCreateSuccess}
          onCancel={() => setShowCreateModal(false)}
        />
      </Modal>
    </div>
  );
}
