import {
  Badge,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui';
import { formatLocaleDate } from '@/lib/utils';
import { useBudgetVersions } from '../hooks/use-budget-versions';

interface BudgetVersionHistoryProps {
  projectId: string;
}

const currencyFormatter = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
});

function formatCurrency(value: number): string {
  return currencyFormatter.format(value);
}

export function BudgetVersionHistory({ projectId }: BudgetVersionHistoryProps) {
  const { data: versions = [], isLoading } = useBudgetVersions(projectId);

  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between">
        <div>
          <CardTitle>Budget Version History</CardTitle>
          <p className="mt-1 text-sm text-secondary-500">
            Complete history of budget changes and approvals.
          </p>
        </div>
        <Badge variant="info">{versions.length} versions</Badge>
      </CardHeader>
      <CardContent>
        {isLoading ? (
          <div className="flex justify-center py-8">
            <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
          </div>
        ) : versions.length === 0 ? (
          <div className="rounded-md border border-dashed border-secondary-300 p-6 text-center text-sm text-secondary-500">
            No budget versions recorded yet.
          </div>
        ) : (
          <div className="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Version</TableHead>
                  <TableHead className="text-right">Previous Total</TableHead>
                  <TableHead className="text-right">New Total</TableHead>
                  <TableHead className="text-right">Increase</TableHead>
                  <TableHead className="text-right">Committed/Spent</TableHead>
                  <TableHead className="text-right">Remaining</TableHead>
                  <TableHead>Reason</TableHead>
                  <TableHead>Approved By</TableHead>
                  <TableHead>Date</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {versions.map((version) => (
                  <TableRow key={version.id}>
                    <TableCell>
                      <Badge variant="default">v{version.versionNumber}</Badge>
                    </TableCell>
                    <TableCell className="text-right text-sm">
                      {formatCurrency(version.previousTotal)}
                    </TableCell>
                    <TableCell className="text-right text-sm font-medium">
                      {formatCurrency(version.newTotal)}
                    </TableCell>
                    <TableCell className="text-right text-sm text-green-600">
                      +{formatCurrency(version.increaseAmount)}
                    </TableCell>
                    <TableCell className="text-right text-xs">
                      <div className="text-secondary-700">
                        C: {formatCurrency(version.committedAtChange)}
                      </div>
                      <div className="text-secondary-500">
                        S: {formatCurrency(version.spentAtChange)}
                      </div>
                    </TableCell>
                    <TableCell className="text-right text-sm font-medium">
                      {formatCurrency(version.remainingAtChange)}
                    </TableCell>
                    <TableCell>
                      <div className="max-w-xs truncate text-sm text-secondary-700">
                        {version.changeReason}
                      </div>
                    </TableCell>
                    <TableCell className="text-sm text-secondary-600">
                      {version.approvedBy ?? '-'}
                    </TableCell>
                    <TableCell className="whitespace-nowrap text-sm text-secondary-600">
                      {formatLocaleDate(version.effectiveDate)}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>
        )}
      </CardContent>
    </Card>
  );
}
