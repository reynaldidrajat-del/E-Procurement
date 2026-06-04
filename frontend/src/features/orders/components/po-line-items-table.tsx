import {
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from '@/components/ui';
import { formatLocaleDate } from '@/lib/utils';
import type { POLineItem } from '../types';

interface POLineItemsTableProps {
  lineItems: POLineItem[];
  currency?: string | undefined;
}

export function POLineItemsTable({ lineItems, currency = 'IDR' }: POLineItemsTableProps) {
  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency,
      minimumFractionDigits: 0,
      maximumFractionDigits: 2,
    }).format(value);
  };

  const totalAmount = lineItems.reduce((sum, item) => sum + item.totalAmount, 0);
  const totalTax = lineItems.reduce((sum, item) => sum + item.taxAmount, 0);

  return (
    <div className="space-y-3">
      <h3 className="text-base font-semibold text-secondary-900">Line Items</h3>

      <div className="overflow-x-auto">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-12">#</TableHead>
              <TableHead>Description</TableHead>
              <TableHead>Qty</TableHead>
              <TableHead>Unit</TableHead>
              <TableHead className="text-right">Unit Price</TableHead>
              <TableHead className="text-right">Tax</TableHead>
              <TableHead className="text-right">Total</TableHead>
              <TableHead>Delivery</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {lineItems.map((item, index) => (
              <TableRow key={item.id}>
                <TableCell className="text-sm text-secondary-500">
                  {index + 1}
                </TableCell>
                <TableCell>
                  <div>
                    <p className="text-sm font-medium text-secondary-900">
                      {item.description}
                    </p>
                    {item.itemCode && (
                      <p className="text-xs text-secondary-500">
                        Code: {item.itemCode}
                      </p>
                    )}
                    {item.specification && (
                      <p className="mt-0.5 text-xs text-secondary-500 line-clamp-2">
                        {item.specification}
                      </p>
                    )}
                  </div>
                </TableCell>
                <TableCell className="text-sm">
                  {item.quantity.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-sm">{item.unit}</TableCell>
                <TableCell className="text-right text-sm">
                  {formatCurrency(item.unitPrice)}
                </TableCell>
                <TableCell className="text-right text-sm">
                  {formatCurrency(item.taxAmount)}
                </TableCell>
                <TableCell className="text-right text-sm font-medium">
                  {formatCurrency(item.totalAmount)}
                </TableCell>
                <TableCell className="text-sm text-secondary-600">
                  {item.deliveryDate && (
                    <span>
                      {formatLocaleDate(item.deliveryDate)}
                    </span>
                  )}
                  {item.deliveryLocation && (
                    <p className="text-xs text-secondary-500">{item.deliveryLocation}</p>
                  )}
                </TableCell>
              </TableRow>
            ))}
            {lineItems.length === 0 && (
              <TableRow>
                <TableCell colSpan={8} className="text-center text-secondary-500">
                  No line items.
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </div>

      {/* Totals */}
      {lineItems.length > 0 && (
        <div className="flex justify-end">
          <div className="w-64 space-y-1 border-t border-secondary-200 pt-2">
            <div className="flex justify-between text-sm">
              <span className="text-secondary-600">Subtotal</span>
              <span>{formatCurrency(totalAmount - totalTax)}</span>
            </div>
            <div className="flex justify-between text-sm">
              <span className="text-secondary-600">Tax</span>
              <span>{formatCurrency(totalTax)}</span>
            </div>
            <div className="flex justify-between border-t border-secondary-200 pt-1 text-sm font-semibold">
              <span>Grand Total</span>
              <span>{formatCurrency(totalAmount)}</span>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
