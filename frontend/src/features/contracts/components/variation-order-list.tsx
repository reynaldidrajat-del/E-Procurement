import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import {
  Badge,
  Button,
  Modal,
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from '@/components/ui';
import { useApproveVO, useRejectVO } from '../hooks/use-contracts';
import { VO_STATUS_LABELS, VO_STATUS_VARIANTS } from '../types';
import { rejectVOSchema, type RejectVOFormValues } from '../schemas/contract-schema';
import type { VariationOrder } from '../types';

interface VariationOrderListProps {
  variationOrders: VariationOrder[];
  onCreateVO: () => void;
  canApprove?: boolean | undefined;
}

export function VariationOrderList({ variationOrders, onCreateVO, canApprove }: VariationOrderListProps) {
  const [selectedVO, setSelectedVO] = useState<VariationOrder | null>(null);
  const [showRejectModal, setShowRejectModal] = useState(false);

  const approveVO = useApproveVO(selectedVO?.id ?? '');
  const rejectVO = useRejectVO(selectedVO?.id ?? '');

  const {
    register,
    handleSubmit: handleRejectSubmit,
    formState: { errors: rejectErrors },
    reset: resetRejectForm,
  } = useForm<RejectVOFormValues>({
    resolver: zodResolver(rejectVOSchema),
    defaultValues: { reason: '' },
  });

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0,
    }).format(value);
  };

  const handleApprove = (vo: VariationOrder) => {
    setSelectedVO(vo);
    approveVO.mutate(undefined);
  };

  const handleRejectClick = (vo: VariationOrder) => {
    setSelectedVO(vo);
    setShowRejectModal(true);
  };

  const onRejectSubmit = (data: RejectVOFormValues) => {
    rejectVO.mutate(
      { reason: data.reason },
      {
        onSuccess: () => {
          setShowRejectModal(false);
          resetRejectForm();
          setSelectedVO(null);
        },
      },
    );
  };

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h4 className="text-sm font-medium text-secondary-700">Variation Orders</h4>
        <Button variant="outline" size="sm" onClick={onCreateVO}>
          + Create VO
        </Button>
      </div>

      {variationOrders.length === 0 ? (
        <p className="py-4 text-center text-sm text-secondary-500">
          No variation orders for this contract.
        </p>
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>VO Number</TableHead>
              <TableHead>Reason</TableHead>
              <TableHead className="text-right">Price Change</TableHead>
              <TableHead>Schedule Impact</TableHead>
              <TableHead>Status</TableHead>
              <TableHead>Flags</TableHead>
              {canApprove && <TableHead>Actions</TableHead>}
            </TableRow>
          </TableHeader>
          <TableBody>
            {variationOrders.map((vo) => (
              <TableRow key={vo.id}>
                <TableCell className="font-mono text-sm">{vo.voNumber}</TableCell>
                <TableCell className="max-w-[200px] truncate text-sm">
                  {vo.reason}
                </TableCell>
                <TableCell className="text-right text-sm">
                  <span className={vo.priceChange >= 0 ? 'text-red-600' : 'text-green-600'}>
                    {vo.priceChange >= 0 ? '+' : ''}
                    {formatCurrency(vo.priceChange)}
                  </span>
                </TableCell>
                <TableCell className="text-sm">
                  {vo.scheduleImpactDays > 0
                    ? `+${vo.scheduleImpactDays} days`
                    : '—'}
                </TableCell>
                <TableCell>
                  <Badge variant={VO_STATUS_VARIANTS[vo.status] ?? 'default'}>
                    {VO_STATUS_LABELS[vo.status] ?? vo.status}
                  </Badge>
                </TableCell>
                <TableCell>
                  {vo.fraudFlag && (
                    <Badge variant="danger">⚠ Threshold</Badge>
                  )}
                </TableCell>
                {canApprove && (
                  <TableCell>
                    {vo.status === 'submitted' && (
                      <div className="flex gap-1">
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => handleApprove(vo)}
                          isLoading={approveVO.isPending && selectedVO?.id === vo.id}
                        >
                          Approve
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => handleRejectClick(vo)}
                        >
                          Reject
                        </Button>
                      </div>
                    )}
                    {vo.status === 'rejected' && vo.rejectionReason && (
                      <span className="text-xs text-red-600" title={vo.rejectionReason}>
                        Rejected
                      </span>
                    )}
                  </TableCell>
                )}
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}

      {/* Reject Modal */}
      <Modal
        isOpen={showRejectModal}
        onClose={() => setShowRejectModal(false)}
        title="Reject Variation Order"
        size="md"
      >
        <form onSubmit={handleRejectSubmit(onRejectSubmit)} className="space-y-4" noValidate>
          <p className="text-sm text-secondary-600">
            Please provide a reason for rejecting this variation order (10–2000 characters).
            The contract value will remain unchanged.
          </p>

          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Rejection Reason
            </label>
            <textarea
              className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
              rows={4}
              placeholder="Enter rejection reason..."
              {...register('reason')}
            />
            {rejectErrors.reason && (
              <p className="mt-1 text-sm text-red-600">{rejectErrors.reason.message}</p>
            )}
          </div>

          <div className="flex justify-end gap-3">
            <Button
              type="button"
              variant="outline"
              onClick={() => setShowRejectModal(false)}
            >
              Cancel
            </Button>
            <Button type="submit" isLoading={rejectVO.isPending}>
              Reject VO
            </Button>
          </div>
        </form>
      </Modal>
    </div>
  );
}
