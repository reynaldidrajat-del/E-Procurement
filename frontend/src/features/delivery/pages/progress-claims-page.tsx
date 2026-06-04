import { useMemo, useState } from 'react';
import { Button, Card, CardContent, CardHeader, CardTitle, Badge, Modal, Select } from '@/components/ui';
import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui';
import { formatLocaleDate } from '@/lib/utils';
import { useContracts } from '@/features/contracts/hooks/use-contracts';
import { useProgressClaims } from '../hooks/use-delivery';
import { ProgressClaimForm } from '../components/progress-claim-form';
import { PROGRESS_CLAIM_STATUS_LABELS, PROGRESS_CLAIM_STATUS_VARIANTS } from '../types';

export function ProgressClaimsPage() {
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [selectedContractId, setSelectedContractId] = useState('');
  const { data, isLoading, refetch } = useProgressClaims();
  const { data: contractsData, isLoading: contractsLoading } = useContracts({
    page: 1,
    pageSize: 100,
    status: 'active',
  });
  const claims = data?.data ?? [];
  const contracts = contractsData?.data?.contracts ?? [];
  const selectedContract = contracts.find((contract) => contract.id === selectedContractId);

  const previousCumulativeProgress = useMemo(() => {
    if (!selectedContractId) return 0;

    return claims
      .filter((claim) => claim.contractId === selectedContractId)
      .reduce((highest, claim) => Math.max(highest, claim.cumulativeProgress), 0);
  }, [claims, selectedContractId]);

  const handleCreateSuccess = () => {
    setShowCreateModal(false);
    setSelectedContractId('');
    void refetch();
  };

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-secondary-900">Progress Claims</h1>
          <p className="text-sm text-secondary-500">
            Manage work progress claims and approvals
          </p>
        </div>
        <Button onClick={() => setShowCreateModal(true)}>+ New Progress Claim</Button>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Progress Claims</CardTitle>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="flex items-center justify-center py-8">
              <p className="text-sm text-secondary-500">Loading claims...</p>
            </div>
          ) : claims.length === 0 ? (
            <div className="flex items-center justify-center py-8">
              <p className="text-sm text-secondary-500">No progress claims found.</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Claim Number</TableHead>
                  <TableHead>Contract</TableHead>
                  <TableHead>Vendor</TableHead>
                  <TableHead>Period</TableHead>
                  <TableHead className="text-right">Current (%)</TableHead>
                  <TableHead className="text-right">Cumulative (%)</TableHead>
                  <TableHead className="text-right">Net Value</TableHead>
                  <TableHead>Status</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {claims.map((claim) => (
                  <TableRow key={claim.id} className="cursor-pointer hover:bg-secondary-50">
                    <TableCell className="font-medium">{claim.claimNumber}</TableCell>
                    <TableCell>{claim.contractNumber ?? claim.contractId}</TableCell>
                    <TableCell>{claim.vendorName ?? claim.vendorId}</TableCell>
                    <TableCell className="text-xs">
                      {formatLocaleDate(claim.periodStart)} - {formatLocaleDate(claim.periodEnd)}
                    </TableCell>
                    <TableCell className="text-right">
                      {claim.currentProgress.toFixed(2)}%
                    </TableCell>
                    <TableCell className="text-right">
                      {claim.cumulativeProgress.toFixed(2)}%
                    </TableCell>
                    <TableCell className="text-right font-medium">
                      {claim.netClaimValue.toLocaleString('id-ID', { style: 'currency', currency: 'IDR' })}
                    </TableCell>
                    <TableCell>
                      <Badge variant={PROGRESS_CLAIM_STATUS_VARIANTS[claim.status]}>
                        {PROGRESS_CLAIM_STATUS_LABELS[claim.status]}
                      </Badge>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      <Modal
        isOpen={showCreateModal}
        onClose={() => setShowCreateModal(false)}
        title="New Progress Claim"
        size="document"
      >
        <div className="space-y-4">
          <Select
            label="Active Contract"
            options={[
              { value: '', label: contractsLoading ? 'Loading contracts...' : 'Select a contract' },
              ...contracts.map((contract) => ({
                value: contract.id,
                label: `${contract.contractNumber} - ${contract.title}`,
              })),
            ]}
            value={selectedContractId}
            onChange={(event) => setSelectedContractId(event.target.value)}
          />

          {selectedContract ? (
            <ProgressClaimForm
              contractId={selectedContract.id}
              contractValue={selectedContract.currentValue}
              retentionPercentage={selectedContract.retentionPercentage ?? 0}
              previousCumulativeProgress={previousCumulativeProgress}
              onSuccess={handleCreateSuccess}
              onCancel={() => setShowCreateModal(false)}
            />
          ) : (
            <p className="rounded-md border border-secondary-200 bg-secondary-50 p-3 text-sm text-secondary-600">
              Select an active contract to create a progress claim.
            </p>
          )}
        </div>
      </Modal>
    </div>
  );
}
