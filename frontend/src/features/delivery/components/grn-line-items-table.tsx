import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui';
import { QualityStatusBadge } from './quality-status-badge';
import type { GRNLineItem } from '../types';

interface GRNLineItemsTableProps {
  lineItems: GRNLineItem[];
}

export function GRNLineItemsTable({ lineItems }: GRNLineItemsTableProps) {
  if (lineItems.length === 0) {
    return (
      <p className="py-4 text-center text-sm text-secondary-500">No line items.</p>
    );
  }

  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>#</TableHead>
          <TableHead>Item Code</TableHead>
          <TableHead>Description</TableHead>
          <TableHead>Unit</TableHead>
          <TableHead className="text-right">Ordered</TableHead>
          <TableHead className="text-right">Received</TableHead>
          <TableHead className="text-right">Accepted</TableHead>
          <TableHead className="text-right">Rejected</TableHead>
          <TableHead>Quality Status</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {lineItems.map((item, index) => (
          <TableRow key={item.id}>
            <TableCell>{index + 1}</TableCell>
            <TableCell className="font-mono text-xs">{item.itemCode ?? '-'}</TableCell>
            <TableCell>{item.description}</TableCell>
            <TableCell>{item.unit}</TableCell>
            <TableCell className="text-right">{item.orderedQuantity.toLocaleString()}</TableCell>
            <TableCell className="text-right">{item.receivedQuantity.toLocaleString()}</TableCell>
            <TableCell className="text-right text-green-700">{item.acceptedQuantity.toLocaleString()}</TableCell>
            <TableCell className="text-right text-red-700">
              {item.rejectedQuantity > 0 ? item.rejectedQuantity.toLocaleString() : '-'}
            </TableCell>
            <TableCell>
              <QualityStatusBadge status={item.qualityStatus} />
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}
