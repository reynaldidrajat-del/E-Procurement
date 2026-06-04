import { Badge, Button, Card, CardHeader, CardTitle, CardContent } from '@/components/ui';
import { formatLocaleDateTime } from '@/lib/utils';
import { useThreeWayMatch } from '../hooks/use-invoices';
import type { MatchResult, MatchDiscrepancy } from '../types';

interface ThreeWayMatchDisplayProps {
  invoiceId: string;
  matchResult: MatchResult | undefined;
  canTriggerMatch?: boolean | undefined;
}

function MatchStatusIndicator({ status }: { status: MatchResult['status'] }) {
  const config = {
    passed: { variant: 'success' as const, label: 'Match Passed', icon: '✓' },
    failed: { variant: 'danger' as const, label: 'Match Failed', icon: '✗' },
    pending: { variant: 'warning' as const, label: 'Pending Match', icon: '⏳' },
  };

  const { variant, label, icon } = config[status];

  return (
    <Badge variant={variant}>
      <span className="mr-1">{icon}</span>
      {label}
    </Badge>
  );
}

function DiscrepancyRow({ discrepancy }: { discrepancy: MatchDiscrepancy }) {
  return (
    <tr className="border-b border-secondary-100 last:border-0">
      <td className="px-3 py-2 text-sm font-medium text-secondary-900">
        {discrepancy.field}
      </td>
      <td className="px-3 py-2 text-sm text-secondary-600">
        {discrepancy.description}
      </td>
      <td className="px-3 py-2 text-sm text-secondary-700">
        {discrepancy.expectedValue}
      </td>
      <td className="px-3 py-2 text-sm font-medium text-red-600">
        {discrepancy.invoicedValue}
      </td>
    </tr>
  );
}

export function ThreeWayMatchDisplay({
  invoiceId,
  matchResult,
  canTriggerMatch = false,
}: ThreeWayMatchDisplayProps) {
  const triggerMatch = useThreeWayMatch(invoiceId);

  const handleTriggerMatch = () => {
    triggerMatch.mutate();
  };

  return (
    <Card>
      <CardHeader>
        <div className="flex items-center justify-between">
          <CardTitle>Three-Way Match</CardTitle>
          <div className="flex items-center gap-3">
            {matchResult && <MatchStatusIndicator status={matchResult.status} />}
            {canTriggerMatch && (
              <Button
                size="sm"
                variant="outline"
                onClick={handleTriggerMatch}
                isLoading={triggerMatch.isPending}
              >
                {matchResult ? 'Re-run Match' : 'Run Match'}
              </Button>
            )}
          </div>
        </div>
      </CardHeader>
      <CardContent>
        {!matchResult && !triggerMatch.isPending && (
          <p className="text-sm text-secondary-500">
            Three-way matching has not been performed yet.
          </p>
        )}

        {matchResult?.status === 'passed' && (
          <div className="rounded-md bg-green-50 p-4">
            <p className="text-sm text-green-800">
              All invoice values match the PO/GRN records within the configured tolerance.
              Invoice is ready for finance verification.
            </p>
            {matchResult.matchedAt && (
              <p className="mt-1 text-xs text-green-600">
                Matched on: {formatLocaleDateTime(matchResult.matchedAt)}
              </p>
            )}
          </div>
        )}

        {matchResult?.status === 'failed' && (
          <div className="space-y-3">
            <div className="rounded-md bg-red-50 p-4">
              <p className="text-sm text-red-800">
                Discrepancies found between invoice and PO/GRN records.
                Payment processing is blocked until discrepancies are resolved.
              </p>
              {matchResult.matchedAt && (
                <p className="mt-1 text-xs text-red-600">
                  Checked on: {formatLocaleDateTime(matchResult.matchedAt)}
                </p>
              )}
            </div>

            {matchResult.discrepancies.length > 0 && (
              <div className="overflow-x-auto rounded-md border border-secondary-200">
                <table className="w-full">
                  <thead className="bg-secondary-50">
                    <tr>
                      <th className="px-3 py-2 text-left text-xs font-medium uppercase text-secondary-600">
                        Field
                      </th>
                      <th className="px-3 py-2 text-left text-xs font-medium uppercase text-secondary-600">
                        Description
                      </th>
                      <th className="px-3 py-2 text-left text-xs font-medium uppercase text-secondary-600">
                        Expected
                      </th>
                      <th className="px-3 py-2 text-left text-xs font-medium uppercase text-secondary-600">
                        Invoiced
                      </th>
                    </tr>
                  </thead>
                  <tbody>
                    {matchResult.discrepancies.map((discrepancy, index) => (
                      <DiscrepancyRow
                        key={`${discrepancy.field}-${index}`}
                        discrepancy={discrepancy}
                      />
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        )}

        {triggerMatch.isError && (
          <p className="mt-2 text-sm text-red-600">
            Failed to run three-way match. Please try again.
          </p>
        )}
      </CardContent>
    </Card>
  );
}
