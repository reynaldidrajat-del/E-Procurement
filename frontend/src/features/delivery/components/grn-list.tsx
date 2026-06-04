import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell, Badge } from '@/components/ui';
import { formatLocaleDate } from '@/lib/utils';
import { GRN_STATUS_LABELS } from '../types';
import type { GRN } from '../types';

interface GRNListProps {
  grns: GRN[];
  isLoading: boolean;
  onSelect: (grn: GRN) => void;
}

export function GRNList({ grns, isLoading, onSelect }: GRNListProps) {
  if (isLoading) {
    return (
      <div className="flex items-center justify-center py-8">
        <p className="text-sm text-secondary-500">Loading GRNs...</p>
      </div>
    );
  }

  if (grns.length === 0) {
    return (
      <div className="flex items-center justify-center py-8">
        <p className="text-sm text-secondary-500">No GRNs found.</p>
      </div>
    );
  }

  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>GRN Number</TableHead>
          <TableHead>PO Number</TableHead>
          <TableHead>Vendor</TableHead>
          <TableHead>Project</TableHead>
          <TableHead>Received Date</TableHead>
          <TableHead>Status</TableHead>
          <TableHead>Items</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {grns.map((grn) => (
          <TableRow
            key={grn.id}
            className="cursor-pointer hover:bg-secondary-50"
            onClick={() => onSelect(grn)}
          >
            <TableCell className="font-medium">{grn.grnNumber}</TableCell>
            <TableCell>{grn.poNumber ?? grn.poId}</TableCell>
            <TableCell>{grn.vendorName ?? grn.vendorId}</TableCell>
            <TableCell>{grn.projectCode ?? grn.projectId}</TableCell>
            <TableCell>{formatLocaleDate(grn.receivedDate)}</TableCell>
            <TableCell>
              <Badge variant={grn.status === 'approved' ? 'success' : grn.status === 'submitted' ? 'info' : 'default'}>
                {GRN_STATUS_LABELS[grn.status]}
              </Badge>
            </TableCell>
            <TableCell>{grn.lineItems.length}</TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}
