import { useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { Modal } from '@/components/ui';
import { ContractList } from '../components/contract-list';
import { CreateContractForm } from '../components/create-contract-form';
import { ContractDetailPage } from './contract-detail-page';
import type { Contract } from '../types';
import type { CreateContractFormValues } from '../schemas/contract-schema';

interface ContractsPageProps {
  onSelectContract?: (contract: Contract) => void;
  defaultValues?: Partial<CreateContractFormValues> | undefined;
}

export function ContractsPage({ onSelectContract, defaultValues }: ContractsPageProps) {
  const [showCreateModal, setShowCreateModal] = useState(!!defaultValues);
  const navigate = useNavigate();
  const { id } = useParams<{ id: string }>();

  const handleSelectContract = (contract: Contract) => {
    if (onSelectContract) {
      onSelectContract(contract);
    } else {
      navigate(`/contracts/${contract.id}`);
    }
  };

  const handleCreateSuccess = (contractId: string) => {
    setShowCreateModal(false);
    handleSelectContract({ id: contractId } as Contract);
  };

  if (id) {
    return <ContractDetailPage contractId={id} onBack={() => navigate('/contracts')} />;
  }

  return (
    <div className="w-full">
      <ContractList
        onCreateContract={() => setShowCreateModal(true)}
        onSelectContract={handleSelectContract}
      />

      <Modal
        isOpen={showCreateModal}
        onClose={() => setShowCreateModal(false)}
        title="Create Contract"
        size="document"
      >
        <CreateContractForm
          defaultValues={defaultValues}
          onSuccess={handleCreateSuccess}
          onCancel={() => setShowCreateModal(false)}
        />
      </Modal>
    </div>
  );
}
