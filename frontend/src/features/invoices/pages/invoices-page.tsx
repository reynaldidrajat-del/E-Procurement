import { useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { hasAnyPermission } from '@/lib/auth/rbac';
import { useAuth } from '@/providers/auth-provider';
import { InvoiceList } from '../components/invoice-list';
import { InvoiceSubmitForm } from '../components/invoice-submit-form';
import { InvoiceDetailPage } from './invoice-detail-page';
import type { Invoice } from '../types';

interface InvoicesPageProps {
  onNavigateToDetail?: ((invoiceId: string) => void) | undefined;
  showSubmitButton?: boolean | undefined;
}

export function InvoicesPage({ onNavigateToDetail, showSubmitButton = true }: InvoicesPageProps) {
  const [view, setView] = useState<'list' | 'create'>('list');
  const navigate = useNavigate();
  const { id } = useParams<{ id: string }>();
  const { user } = useAuth();

  const handleSelectInvoice = (invoice: Invoice) => {
    if (onNavigateToDetail) {
      onNavigateToDetail(invoice.id);
    } else {
      navigate(`/invoices/${invoice.id}`);
    }
  };

  const handleCreateSuccess = (invoiceId: string) => {
    setView('list');
    if (onNavigateToDetail) {
      onNavigateToDetail(invoiceId);
    } else {
      navigate(`/invoices/${invoiceId}`);
    }
  };

  if (id) {
    return (
      <InvoiceDetailPage
        invoiceId={id}
        onBack={() => navigate('/invoices')}
        canVerify={hasAnyPermission(user, ['invoices:verify', 'invoices:update'])}
        canUpdatePayment={hasAnyPermission(user, ['invoices:update', 'payments:update'])}
        canTriggerMatch={hasAnyPermission(user, ['invoices:update', 'invoices:verify'])}
      />
    );
  }

  if (view === 'create') {
    return (
      <div className="space-y-4">
        <h1 className="text-xl font-semibold text-secondary-900">Submit Invoice</h1>
        <InvoiceSubmitForm
          onSuccess={handleCreateSuccess}
          onCancel={() => setView('list')}
        />
      </div>
    );
  }

  return (
    <InvoiceList
      onCreateInvoice={() => setView('create')}
      onSelectInvoice={handleSelectInvoice}
      showCreateButton={showSubmitButton}
    />
  );
}
