import {
  Button,
  Badge,
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from '@/components/ui';
import { formatLocaleDate } from '@/lib/utils';
import { usePlanPackages } from '../hooks/use-procurement-plans';
import type { ProcurementPackage } from '../types';
import { procurementRouteOptions, riskLevelOptions } from '../schemas/procurement-plan-schema';

interface PackageListProps {
  planId: string;
  onAddPackage: () => void;
  onEditPackage: (pkg: ProcurementPackage) => void;
}

const riskVariant: Record<string, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
  low: 'success',
  medium: 'warning',
  high: 'danger',
  restricted: 'danger',
};

function getRouteLabel(value: string): string {
  return procurementRouteOptions.find((o) => o.value === value)?.label ?? value;
}

function getRiskLabel(value: string): string {
  return riskLevelOptions.find((o) => o.value === value)?.label ?? value;
}

function formatCurrency(value: number): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(value);
}

function formatPlannedDate(dateStr: string): string {
  return formatLocaleDate(dateStr, 'id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  });
}

export function PackageList({ planId, onAddPackage, onEditPackage }: PackageListProps) {
  const { data: packages, isLoading } = usePlanPackages(planId);

  if (isLoading) {
    return (
      <div className="flex justify-center py-8">
        <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
      </div>
    );
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h2 className="text-lg font-semibold text-secondary-900">Packages</h2>
        <Button size="sm" onClick={onAddPackage}>
          Add Package
        </Button>
      </div>

      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Code</TableHead>
            <TableHead>Name</TableHead>
            <TableHead>Budget</TableHead>
            <TableHead>Route</TableHead>
            <TableHead>Risk</TableHead>
            <TableHead>RFQ Date</TableHead>
            <TableHead>PO Date</TableHead>
            <TableHead>Delivery</TableHead>
            <TableHead>Long Lead</TableHead>
            <TableHead>Actions</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {(packages ?? []).map((pkg) => (
            <TableRow key={pkg.id} className={pkg.isLongLead ? 'bg-amber-50' : ''}>
              <TableCell className="font-mono text-sm">{pkg.packageCode}</TableCell>
              <TableCell>{pkg.packageName}</TableCell>
              <TableCell>{formatCurrency(pkg.estimatedBudget)}</TableCell>
              <TableCell className="text-sm">{getRouteLabel(pkg.procurementRoute)}</TableCell>
              <TableCell>
                <Badge variant={riskVariant[pkg.riskLevel] ?? 'default'}>
                  {getRiskLabel(pkg.riskLevel)}
                </Badge>
              </TableCell>
              <TableCell className="text-sm">{formatPlannedDate(pkg.plannedRfqDate)}</TableCell>
              <TableCell className="text-sm">{formatPlannedDate(pkg.plannedPoDate)}</TableCell>
              <TableCell className="text-sm">{formatPlannedDate(pkg.plannedDeliveryDate)}</TableCell>
              <TableCell>
                {pkg.isLongLead ? (
                  <Badge variant="warning">Long Lead</Badge>
                ) : (
                  <span className="text-sm text-secondary-400">—</span>
                )}
              </TableCell>
              <TableCell>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => onEditPackage(pkg)}
                >
                  Edit
                </Button>
              </TableCell>
            </TableRow>
          ))}
          {(packages ?? []).length === 0 && (
            <TableRow>
              <TableCell colSpan={10} className="text-center text-secondary-500">
                No packages added yet.
              </TableCell>
            </TableRow>
          )}
        </TableBody>
      </Table>
    </div>
  );
}
