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
import { formatLocaleDate } from '@/lib/utils';
import {
  useRfqVendors,
  useInviteVendors,
  useSearchVendors,
  useFewerVendorsOverride,
} from '../hooks/use-rfq';
import type { Rfq, VendorSearchResult } from '../types';
import { PROCUREMENT_ROUTE_OPTIONS } from '../types';

interface VendorInvitationProps {
  rfq: Rfq;
}

const vendorStatusVariant: Record<string, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
  invited: 'info',
  acknowledged: 'success',
  declined: 'danger',
  submitted: 'success',
};

export function VendorInvitation({ rfq }: VendorInvitationProps) {
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedVendorIds, setSelectedVendorIds] = useState<string[]>([]);
  const [showOverrideForm, setShowOverrideForm] = useState(false);
  const [overrideJustification, setOverrideJustification] = useState('');

  const { data: invitedVendors, isLoading: vendorsLoading } = useRfqVendors(rfq.id);
  const { data: searchResults } = useSearchVendors(searchQuery);
  const inviteVendors = useInviteVendors(rfq.id);
  const fewerVendorsOverride = useFewerVendorsOverride(rfq.id);

  const routeConfig = PROCUREMENT_ROUTE_OPTIONS.find((r) => r.value === rfq.procurementRoute);
  const minVendorsRequired = routeConfig?.minVendors ?? rfq.minVendorsRequired;
  const invitedCount = invitedVendors?.length ?? 0;
  const meetsMinimum = invitedCount >= minVendorsRequired;

  const handleToggleVendor = (vendorId: string) => {
    setSelectedVendorIds((prev) =>
      prev.includes(vendorId)
        ? prev.filter((id) => id !== vendorId)
        : [...prev, vendorId],
    );
  };

  const handleInvite = () => {
    if (selectedVendorIds.length === 0) return;
    inviteVendors.mutate(
      { vendorIds: selectedVendorIds },
      {
        onSuccess: () => {
          setSelectedVendorIds([]);
          setSearchQuery('');
        },
      },
    );
  };

  const handleOverrideSubmit = () => {
    if (overrideJustification.length < 10) return;
    fewerVendorsOverride.mutate(
      { justification: overrideJustification },
      {
        onSuccess: () => {
          setShowOverrideForm(false);
          setOverrideJustification('');
        },
      },
    );
  };

  // Filter out already-invited vendors from search results
  const invitedVendorIds = new Set((invitedVendors ?? []).map((v) => v.vendorId));
  const availableVendors = (searchResults ?? []).filter(
    (v) => !invitedVendorIds.has(v.id) && !['suspended', 'blacklisted'].includes(v.status),
  );

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h3 className="text-lg font-semibold text-secondary-900">Vendor Invitations</h3>
        <div className="flex items-center gap-2">
          <span
            className={`text-sm font-medium ${meetsMinimum ? 'text-green-600' : 'text-amber-600'}`}
          >
            {invitedCount} / {minVendorsRequired} vendors (min required)
          </span>
          {!meetsMinimum && (
            <Badge variant="warning">Below minimum</Badge>
          )}
        </div>
      </div>

      {/* Vendor Search & Selection */}
      {rfq.status === 'draft' && (
        <div className="rounded-md border border-secondary-200 p-4 space-y-3">
          <h4 className="text-sm font-medium text-secondary-700">Search & Invite Vendors</h4>
          <Input
            placeholder="Search vendors by name or category..."
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
          />

          {availableVendors.length > 0 && (
            <div className="max-h-48 overflow-y-auto rounded border border-secondary-100">
              {availableVendors.map((vendor) => (
                <VendorSearchRow
                  key={vendor.id}
                  vendor={vendor}
                  isSelected={selectedVendorIds.includes(vendor.id)}
                  onToggle={() => handleToggleVendor(vendor.id)}
                />
              ))}
            </div>
          )}

          {selectedVendorIds.length > 0 && (
            <div className="flex items-center justify-between">
              <span className="text-sm text-secondary-600">
                {selectedVendorIds.length} vendor(s) selected
              </span>
              <Button
                size="sm"
                onClick={handleInvite}
                isLoading={inviteVendors.isPending}
              >
                Invite Selected
              </Button>
            </div>
          )}
        </div>
      )}

      {/* Fewer Vendors Override */}
      {!meetsMinimum && rfq.status === 'draft' && (
        <div className="rounded-md border border-amber-200 bg-amber-50 p-4 space-y-3">
          <p className="text-sm text-amber-800">
            Fewer vendors than required for {routeConfig?.label ?? rfq.procurementRoute}.
            You need approval to proceed with fewer vendors.
          </p>
          {!showOverrideForm ? (
            <Button
              variant="outline"
              size="sm"
              onClick={() => setShowOverrideForm(true)}
            >
              Request Override
            </Button>
          ) : (
            <div className="space-y-2">
              <textarea
                className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm"
                rows={3}
                placeholder="Provide justification (min 10 characters)..."
                value={overrideJustification}
                onChange={(e) => setOverrideJustification(e.target.value)}
              />
              <div className="flex gap-2">
                <Button
                  size="sm"
                  onClick={handleOverrideSubmit}
                  isLoading={fewerVendorsOverride.isPending}
                  disabled={overrideJustification.length < 10}
                >
                  Submit Override Request
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => setShowOverrideForm(false)}
                >
                  Cancel
                </Button>
              </div>
            </div>
          )}
        </div>
      )}

      {/* Invited Vendors Table */}
      {vendorsLoading ? (
        <div className="flex justify-center py-4">
          <div className="h-5 w-5 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
        </div>
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Vendor Name</TableHead>
              <TableHead>Performance Score</TableHead>
              <TableHead>Status</TableHead>
              <TableHead>Invited At</TableHead>
              <TableHead>Acknowledged</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(invitedVendors ?? []).map((vendor) => (
              <TableRow key={vendor.id}>
                <TableCell className="font-medium">{vendor.vendorName}</TableCell>
                <TableCell>
                  <PerformanceScoreBadge score={vendor.performanceScore} />
                </TableCell>
                <TableCell>
                  <Badge variant={vendorStatusVariant[vendor.status] ?? 'default'}>
                    {vendor.status.charAt(0).toUpperCase() + vendor.status.slice(1)}
                  </Badge>
                </TableCell>
                <TableCell className="text-sm text-secondary-600">
                  {formatLocaleDate(vendor.invitedAt)}
                </TableCell>
                <TableCell className="text-sm text-secondary-600">
                  {formatLocaleDate(vendor.acknowledgedAt)}
                </TableCell>
              </TableRow>
            ))}
            {(invitedVendors ?? []).length === 0 && (
              <TableRow>
                <TableCell colSpan={5} className="text-center text-secondary-500">
                  No vendors invited yet.
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      )}
    </div>
  );
}

function VendorSearchRow({
  vendor,
  isSelected,
  onToggle,
}: {
  vendor: VendorSearchResult;
  isSelected: boolean;
  onToggle: () => void;
}) {
  return (
    <div
      className={`flex items-center justify-between px-3 py-2 border-b border-secondary-100 last:border-b-0 cursor-pointer hover:bg-secondary-50 ${
        isSelected ? 'bg-primary-50' : ''
      }`}
      onClick={onToggle}
      role="button"
      tabIndex={0}
      onKeyDown={(e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault();
          onToggle();
        }
      }}
    >
      <div className="flex items-center gap-3">
        <input
          type="checkbox"
          checked={isSelected}
          onChange={onToggle}
          className="h-4 w-4 rounded border-secondary-300 text-primary-600"
          onClick={(e) => e.stopPropagation()}
        />
        <div>
          <p className="text-sm font-medium text-secondary-900">{vendor.vendorName}</p>
          {vendor.catalogCategories.length > 0 && (
            <p className="text-xs text-secondary-500">
              {vendor.catalogCategories.slice(0, 3).join(', ')}
            </p>
          )}
        </div>
      </div>
      <PerformanceScoreBadge score={vendor.performanceScore} />
    </div>
  );
}

function PerformanceScoreBadge({ score }: { score: number | undefined }) {
  if (score === undefined) {
    return <span className="text-xs text-secondary-400">No score</span>;
  }

  let variant: 'success' | 'warning' | 'danger' | 'default' = 'default';
  if (score >= 80) variant = 'success';
  else if (score >= 60) variant = 'warning';
  else variant = 'danger';

  return (
    <Badge variant={variant}>
      {score.toFixed(1)}
    </Badge>
  );
}
