import {
  Badge,
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from '@/components/ui';
import { formatLocaleDateTime, parseValidDate } from '@/lib/utils';
import { useRfqBids } from '../hooks/use-rfq';
import type { Rfq, BidStatus } from '../types';

interface BidListProps {
  rfq: Rfq;
}

const bidStatusVariant: Record<BidStatus, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
  draft: 'default',
  submitted: 'info',
  withdrawn: 'danger',
  locked: 'success',
};

const bidStatusLabel: Record<BidStatus, string> = {
  draft: 'Draft',
  submitted: 'Submitted',
  withdrawn: 'Withdrawn',
  locked: 'Locked',
};

export function BidList({ rfq }: BidListProps) {
  const { data: bids, isLoading } = useRfqBids(rfq.id);

  const isSealedBidding = rfq.sealedBidding;
  const bidOpeningTime = parseValidDate(rfq.bidOpeningTime);
  const now = new Date();
  const isBidRevealed = !isSealedBidding || (bidOpeningTime !== null && now >= bidOpeningTime);

  const formatCurrency = (value: number | undefined) => {
    if (value === undefined) return '—';
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0,
    }).format(value);
  };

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
        <h3 className="text-lg font-semibold text-secondary-900">Bids</h3>
        <div className="flex items-center gap-2">
          <Badge variant="default">{(bids ?? []).length} received</Badge>
          {isSealedBidding && (
            <Badge variant={isBidRevealed ? 'success' : 'warning'}>
              {isBidRevealed ? 'Prices Revealed' : 'Sealed'}
            </Badge>
          )}
        </div>
      </div>

      {/* Sealed bidding info banner */}
      {isSealedBidding && !isBidRevealed && (
        <div className="rounded-md border border-amber-200 bg-amber-50 p-3">
          <div className="flex items-center gap-2">
            <svg
              className="h-5 w-5 text-amber-600"
              fill="none"
              viewBox="0 0 24 24"
              strokeWidth={1.5}
              stroke="currentColor"
              aria-hidden="true"
            >
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                d="M16.5 10.5V6.75a4.5 4.5 0 10-9 0v3.75m-.75 11.25h10.5a2.25 2.25 0 002.25-2.25v-6.75a2.25 2.25 0 00-2.25-2.25H6.75a2.25 2.25 0 00-2.25 2.25v6.75a2.25 2.25 0 002.25 2.25z"
              />
            </svg>
            <div>
              <p className="text-sm font-medium text-amber-800">Sealed Bidding Active</p>
              <p className="text-xs text-amber-700">
                Bid prices are hidden until the bid opening time.
                {bidOpeningTime && (
                  <>
                    {' '}Opening scheduled:{' '}
                    {formatLocaleDateTime(bidOpeningTime)}
                  </>
                )}
              </p>
            </div>
          </div>
        </div>
      )}

      {/* Bid Table */}
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Vendor</TableHead>
            <TableHead>Reference</TableHead>
            <TableHead>Revision</TableHead>
            <TableHead>Status</TableHead>
            <TableHead>Submitted</TableHead>
            {isBidRevealed && (
              <>
                <TableHead>Total Price</TableHead>
                <TableHead>Delivery (days)</TableHead>
              </>
            )}
            {!isBidRevealed && <TableHead>Price</TableHead>}
          </TableRow>
        </TableHeader>
        <TableBody>
          {(bids ?? []).map((bid) => (
            <TableRow key={bid.id}>
              <TableCell className="font-medium">{bid.vendorName}</TableCell>
              <TableCell className="font-mono text-sm">{bid.submissionReference}</TableCell>
              <TableCell className="text-sm">Rev. {bid.revisionNumber}</TableCell>
              <TableCell>
                <Badge variant={bidStatusVariant[bid.status]}>
                  {bidStatusLabel[bid.status]}
                </Badge>
              </TableCell>
              <TableCell className="text-sm text-secondary-600">
                {formatLocaleDateTime(bid.submittedAt)}
              </TableCell>
              {isBidRevealed && (
                <>
                  <TableCell className="font-medium">
                    {formatCurrency(bid.totalPrice)}
                  </TableCell>
                  <TableCell className="text-sm">
                    {bid.deliveryDays !== undefined ? `${bid.deliveryDays} days` : '—'}
                  </TableCell>
                </>
              )}
              {!isBidRevealed && (
                <TableCell>
                  <SealedPricePlaceholder />
                </TableCell>
              )}
            </TableRow>
          ))}
          {(bids ?? []).length === 0 && (
            <TableRow>
              <TableCell
                colSpan={isBidRevealed ? 7 : 6}
                className="text-center text-secondary-500"
              >
                No bids received yet.
              </TableCell>
            </TableRow>
          )}
        </TableBody>
      </Table>
    </div>
  );
}

function SealedPricePlaceholder() {
  return (
    <div className="flex items-center gap-1.5">
      <svg
        className="h-4 w-4 text-secondary-400"
        fill="none"
        viewBox="0 0 24 24"
        strokeWidth={1.5}
        stroke="currentColor"
        aria-hidden="true"
      >
        <path
          strokeLinecap="round"
          strokeLinejoin="round"
          d="M16.5 10.5V6.75a4.5 4.5 0 10-9 0v3.75m-.75 11.25h10.5a2.25 2.25 0 002.25-2.25v-6.75a2.25 2.25 0 00-2.25-2.25H6.75a2.25 2.25 0 00-2.25 2.25v6.75a2.25 2.25 0 002.25 2.25z"
        />
      </svg>
      <span className="text-sm text-secondary-400 italic">Sealed</span>
    </div>
  );
}
