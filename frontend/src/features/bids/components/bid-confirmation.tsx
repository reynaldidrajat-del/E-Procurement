import { Button, Card, CardContent, CardHeader, CardTitle } from '@/components/ui';
import { formatDateTime } from '@/lib/utils';

interface BidConfirmationProps {
  referenceNumber: string;
  submittedAt: string;
  rfqTitle: string;
  onClose: () => void;
}

export function BidConfirmation({
  referenceNumber,
  submittedAt,
  rfqTitle,
  onClose,
}: BidConfirmationProps) {
  return (
    <Card className="mx-auto max-w-md">
      <CardHeader>
        <div className="flex flex-col items-center text-center">
          <div className="mb-3 flex h-12 w-12 items-center justify-center rounded-full bg-green-100">
            <svg
              className="h-6 w-6 text-green-600"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              aria-hidden="true"
            >
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
            </svg>
          </div>
          <CardTitle>Bid Submitted Successfully</CardTitle>
        </div>
      </CardHeader>
      <CardContent>
        <div className="space-y-4">
          <p className="text-center text-sm text-secondary-600">
            Your bid for <span className="font-medium text-secondary-900">{rfqTitle}</span> has been submitted.
          </p>

          <div className="rounded-md bg-secondary-50 p-4">
            <dl className="space-y-2 text-sm">
              <div className="flex justify-between">
                <dt className="text-secondary-600">Reference Number:</dt>
                <dd className="font-mono font-semibold text-secondary-900">{referenceNumber}</dd>
              </div>
              <div className="flex justify-between">
                <dt className="text-secondary-600">Submitted At:</dt>
                <dd className="font-medium text-secondary-900">
                  {formatDateTime(submittedAt, 'dd MMM yyyy, HH:mm:ss')}
                </dd>
              </div>
            </dl>
          </div>

          <p className="text-center text-xs text-secondary-500">
            Please save your reference number for future correspondence.
          </p>

          <div className="flex justify-center pt-2">
            <Button onClick={onClose}>Done</Button>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}
