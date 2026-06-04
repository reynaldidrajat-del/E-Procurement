import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Select, Badge, Card, CardContent, CardHeader, CardTitle } from '@/components/ui';
import { bankAccountSchema, type BankAccountFormValues, MAX_BANK_ACCOUNTS } from '../schemas/vendor-schema';
import {
  useVendorBankAccounts,
  useCreateBankAccount,
  useUpdateBankAccount,
  useDeleteBankAccount,
} from '../hooks/use-vendor-profile';
import type { VendorBankAccount } from '../types';

const CURRENCY_OPTIONS = [
  { value: 'IDR', label: 'IDR - Indonesian Rupiah' },
  { value: 'USD', label: 'USD - US Dollar' },
  { value: 'EUR', label: 'EUR - Euro' },
  { value: 'SGD', label: 'SGD - Singapore Dollar' },
  { value: 'MYR', label: 'MYR - Malaysian Ringgit' },
];

interface BankAccountsManagementProps {
  vendorId: string;
}

export function BankAccountsManagement({ vendorId }: BankAccountsManagementProps) {
  const { data: accounts, isLoading } = useVendorBankAccounts(vendorId);
  const { mutate: createAccount, isPending: isCreating } = useCreateBankAccount(vendorId);
  const { mutate: updateAccount, isPending: isUpdating } = useUpdateBankAccount(vendorId);
  const { mutate: deleteAccount } = useDeleteBankAccount(vendorId);

  const [editingAccount, setEditingAccount] = useState<VendorBankAccount | null>(null);
  const [showForm, setShowForm] = useState(false);

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<BankAccountFormValues>({
    resolver: zodResolver(bankAccountSchema),
    defaultValues: {
      bankName: '',
      accountNumber: '',
      holderName: '',
      currency: 'IDR',
      branch: '',
    },
  });

  const accountCount = accounts?.length ?? 0;
  const canAddMore = accountCount < MAX_BANK_ACCOUNTS;

  const openCreateForm = () => {
    setEditingAccount(null);
    reset({ bankName: '', accountNumber: '', holderName: '', currency: 'IDR', branch: '' });
    setShowForm(true);
  };

  const openEditForm = (account: VendorBankAccount) => {
    setEditingAccount(account);
    reset({
      bankName: account.bankName,
      accountNumber: '',
      holderName: account.holderName,
      currency: account.currency,
      branch: account.branch ?? '',
    });
    setShowForm(true);
  };

  const onSubmit = (data: BankAccountFormValues) => {
    const payload = {
      bankName: data.bankName,
      accountNumber: data.accountNumber,
      holderName: data.holderName,
      currency: data.currency,
      branch: data.branch || undefined,
    };

    if (editingAccount) {
      updateAccount(
        { accountId: editingAccount.id, data: payload },
        {
          onSuccess: () => {
            setShowForm(false);
            setEditingAccount(null);
            reset();
          },
        },
      );
    } else {
      createAccount(payload, {
        onSuccess: () => {
          setShowForm(false);
          reset();
        },
      });
    }
  };

  const handleDelete = (accountId: string) => {
    if (window.confirm('Are you sure you want to remove this bank account?')) {
      deleteAccount(accountId);
    }
  };

  const getVerificationBadgeVariant = (status: string) => {
    switch (status) {
      case 'verified': return 'success' as const;
      case 'rejected': return 'danger' as const;
      default: return 'default' as const;
    }
  };

  if (isLoading) {
    return <div className="animate-pulse rounded-md bg-secondary-100 p-4 h-32" />;
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h3 className="text-lg font-medium text-secondary-900">Bank Accounts</h3>
          <p className="text-sm text-secondary-500">
            {accountCount}/{MAX_BANK_ACCOUNTS} accounts added. At least 1 required.
          </p>
        </div>
        {canAddMore && (
          <Button size="sm" variant="outline" onClick={openCreateForm}>
            Add Bank Account
          </Button>
        )}
      </div>

      {showForm && (
        <Card>
          <CardHeader>
            <CardTitle>{editingAccount ? 'Edit Bank Account' : 'Add Bank Account'}</CardTitle>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
              <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                <Input
                  label="Bank Name *"
                  placeholder="e.g. Bank Mandiri"
                  error={errors.bankName?.message}
                  {...register('bankName')}
                />
                <Input
                  label="Account Number *"
                  placeholder={editingAccount ? 'Enter full account number again' : 'Enter account number'}
                  error={errors.accountNumber?.message}
                  {...register('accountNumber')}
                />
                <Input
                  label="Account Holder Name *"
                  placeholder="Name as on account"
                  error={errors.holderName?.message}
                  {...register('holderName')}
                />
                <Select
                  label="Currency *"
                  options={CURRENCY_OPTIONS}
                  error={errors.currency?.message}
                  {...register('currency')}
                />
                <Input
                  label="Branch"
                  placeholder="Branch name"
                  error={errors.branch?.message}
                  {...register('branch')}
                />
              </div>
              <div className="flex gap-2">
                <Button type="submit" size="sm" isLoading={isCreating || isUpdating}>
                  {editingAccount ? 'Update' : 'Add'}
                </Button>
                <Button
                  type="button"
                  size="sm"
                  variant="ghost"
                  onClick={() => { setShowForm(false); setEditingAccount(null); }}
                >
                  Cancel
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      )}

      {accounts && accounts.length > 0 && (
        <div className="space-y-2">
          {accounts.map((account) => (
            <div
              key={account.id}
              className="flex items-center justify-between rounded-md border border-secondary-200 p-3"
            >
              <div className="flex-1">
                <div className="flex items-center gap-2">
                  <span className="font-medium text-secondary-900">{account.bankName}</span>
                  <Badge variant={getVerificationBadgeVariant(account.verificationStatus)}>
                    {account.verificationStatus}
                  </Badge>
                </div>
                <div className="mt-1 text-sm text-secondary-500">
                  <span>{account.holderName}</span>
                  <span className="ml-3">{account.accountNumberMask ?? account.accountNumber}</span>
                  <span className="ml-3">{account.currency}</span>
                  {account.branch && <span className="ml-3">{account.branch}</span>}
                </div>
                {account.rejectionReason && (
                  <p className="mt-1 text-sm text-red-600">Rejection: {account.rejectionReason}</p>
                )}
              </div>
              <div className="flex gap-1">
                <Button size="sm" variant="ghost" onClick={() => openEditForm(account)}>
                  Edit
                </Button>
                <Button size="sm" variant="ghost" onClick={() => handleDelete(account.id)}>
                  Remove
                </Button>
              </div>
            </div>
          ))}
        </div>
      )}

      {accounts && accounts.length === 0 && !showForm && (
        <div className="rounded-md border border-dashed border-secondary-300 p-6 text-center">
          <p className="text-sm text-secondary-500">No bank accounts added yet. Add at least one to proceed.</p>
        </div>
      )}
    </div>
  );
}
