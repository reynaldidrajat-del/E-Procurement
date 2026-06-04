import { useState } from 'react';
import {
  Button,
  Badge,
  Input,
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from '@/components/ui';
import { useProcurementPlans } from '../hooks/use-procurement-plans';
import type { ProcurementPlan } from '../types';
import type { ListQueryParams } from '@/types';

interface PlanListProps {
  onCreatePlan: () => void;
  onSelectPlan: (plan: ProcurementPlan) => void;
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

export function PlanList({ onCreatePlan, onSelectPlan }: PlanListProps) {
  const [params, setParams] = useState<ListQueryParams>({
    page: 1,
    pageSize: 10,
    search: '',
  });

  const { data, isLoading } = useProcurementPlans(params);

  const handleSearch = (value: string) => {
    setParams((prev) => ({ ...prev, search: value, page: 1 }));
  };

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0,
    }).format(value);
  };

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-xl font-semibold text-secondary-900">Procurement Plans</h1>
        <Button onClick={onCreatePlan}>Create Plan</Button>
      </div>

      <div className="max-w-sm">
        <Input
          placeholder="Search plans..."
          value={params.search ?? ''}
          onChange={(e) => handleSearch(e.target.value)}
        />
      </div>

      {isLoading ? (
        <div className="flex justify-center py-8">
          <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
        </div>
      ) : (
        <>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Plan</TableHead>
                <TableHead>Project</TableHead>
                <TableHead>WBS</TableHead>
                <TableHead>Cost Code</TableHead>
                <TableHead>Packages</TableHead>
                <TableHead>Total Budget</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {data?.data.map((plan) => (
                <TableRow key={plan.id}>
                  <TableCell>
                    <div className="text-sm font-medium text-secondary-900">{plan.planName}</div>
                    <div className="text-xs text-secondary-500">FY {plan.fiscalYear}</div>
                  </TableCell>
                  <TableCell className="font-mono text-sm">
                    {plan.projectCode ?? plan.projectId.slice(0, 8)}
                  </TableCell>
                  <TableCell className="font-mono text-sm">
                    {plan.wbsCode ?? (plan.wbsId ? plan.wbsId.slice(0, 8) : '-')}
                  </TableCell>
                  <TableCell className="font-mono text-sm">
                    {plan.costCodeCode ?? (plan.costCodeId ? plan.costCodeId.slice(0, 8) : '-')}
                  </TableCell>
                  <TableCell>{plan.packageCount}</TableCell>
                  <TableCell>{formatCurrency(plan.totalEstimatedBudget)}</TableCell>
                  <TableCell>
                    <Badge variant={statusVariant[plan.status] ?? 'default'}>
                      {statusLabel[plan.status] ?? plan.status}
                    </Badge>
                  </TableCell>
                  <TableCell>
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => onSelectPlan(plan)}
                    >
                      View
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
              {data?.data.length === 0 && (
                <TableRow>
                  <TableCell colSpan={8} className="text-center text-secondary-500">
                    No procurement plans found.
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>

          {data?.pagination && (
            <div className="flex items-center justify-between">
              <p className="text-sm text-secondary-600">
                Showing {data.data.length} of {data.pagination.totalItems} plans
              </p>
              <div className="flex gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  disabled={!data.pagination.hasPrevious}
                  onClick={() => setParams((prev) => ({ ...prev, page: (prev.page ?? 1) - 1 }))}
                >
                  Previous
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={!data.pagination.hasNext}
                  onClick={() => setParams((prev) => ({ ...prev, page: (prev.page ?? 1) + 1 }))}
                >
                  Next
                </Button>
              </div>
            </div>
          )}
        </>
      )}
    </div>
  );
}
