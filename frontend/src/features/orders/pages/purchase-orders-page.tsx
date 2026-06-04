import { useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { Modal } from '@/components/ui';
import { POList } from '../components/po-list';
import { CreatePOForm } from '../components/create-po-form';
import { PODetailPage } from './po-detail-page';
import type { PurchaseOrder } from '../types';
import type { CreatePOFormValues } from '../schemas/purchase-order-schema';

interface PurchaseOrdersPageProps {
  onSelectPO?: (po: PurchaseOrder) => void;
  /** Pre-filled data when generating PO from an award */
  awardData?: Partial<CreatePOFormValues> | undefined;
}

export function PurchaseOrdersPage({ onSelectPO, awardData }: PurchaseOrdersPageProps) {
  const [showCreateModal, setShowCreateModal] = useState(!!awardData);
  const navigate = useNavigate();
  const { id } = useParams<{ id: string }>();

  const handleSelectPO = (po: PurchaseOrder) => {
    if (onSelectPO) {
      onSelectPO(po);
    } else {
      navigate(`/orders/${po.id}`);
    }
  };

  const handleCreateSuccess = (poId: string) => {
    setShowCreateModal(false);
    handleSelectPO({ id: poId } as PurchaseOrder);
  };

  if (id) {
    return <PODetailPage poId={id} onBack={() => navigate('/orders')} />;
  }

  return (
    <div className="w-full">
      <POList
        onCreatePO={() => setShowCreateModal(true)}
        onSelectPO={handleSelectPO}
      />

      <Modal
        isOpen={showCreateModal}
        onClose={() => setShowCreateModal(false)}
        title="Create Purchase Order"
        size="document"
      >
        <CreatePOForm
          defaultValues={awardData}
          onSuccess={handleCreateSuccess}
          onCancel={() => setShowCreateModal(false)}
        />
      </Modal>
    </div>
  );
}
