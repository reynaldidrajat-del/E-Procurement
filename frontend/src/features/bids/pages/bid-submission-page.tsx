import { useParams } from 'react-router-dom';
import { useRfqDetail, useVendorBids } from '../hooks/use-bids';
import { BidSubmissionForm } from '../components/bid-submission-form';

export function BidSubmissionPage() {
  const { rfqId } = useParams<{ rfqId: string }>();
  const { data: rfq, isLoading: rfqLoading, error: rfqError } = useRfqDetail(rfqId ?? '');
  const { data: bids, isLoading: bidsLoading } = useVendorBids(rfqId ?? '');

  if (rfqLoading || bidsLoading) {
    return (
      <div className="flex items-center justify-center py-12">
        <div className="text-center">
          <svg
            className="mx-auto h-8 w-8 animate-spin text-primary-600"
            xmlns="http://www.w3.org/2000/svg"
            fill="none"
            viewBox="0 0 24 24"
            aria-hidden="true"
          >
            <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" />
            <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
          </svg>
          <p className="mt-2 text-sm text-secondary-600">Loading RFQ details...</p>
        </div>
      </div>
    );
  }

  if (rfqError || !rfq) {
    return (
      <div className="rounded-md bg-red-50 p-4 text-sm text-red-700" role="alert">
        <p className="font-medium">Error loading RFQ</p>
        <p>Unable to load the RFQ details. Please try again later.</p>
      </div>
    );
  }

  // Find the vendor's latest bid (most recent by revision)
  const existingBid = bids && bids.length > 0
    ? bids.reduce<(typeof bids)[number]>((latest, bid) => (bid.revisionNumber > latest.revisionNumber ? bid : latest), bids[0]!)
    : undefined;

  return (
    <div className="mx-auto max-w-4xl space-y-6 p-6">
      {/* Page Header */}
      <div>
        <h1 className="text-2xl font-bold text-secondary-900">Submit Bid</h1>
        <p className="mt-1 text-sm text-secondary-600">
          {rfq.rfqNumber} — {rfq.title}
        </p>
      </div>

      {/* Bid Form */}
      <BidSubmissionForm rfq={rfq} existingBid={existingBid} />
    </div>
  );
}
