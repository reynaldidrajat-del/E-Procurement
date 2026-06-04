import { Card, CardHeader, CardTitle, CardContent, Badge } from '@/components/ui';
import { useVendor } from '../hooks/use-vendors';
import { CatalogApproval } from './catalog-approval';
import { VendorReviewWorkflow } from './vendor-review-workflow';
import { VendorStatusManagement } from './vendor-status-management';

interface VendorDetailPanelProps {
  vendorId: string;
}

export function VendorDetailPanel({ vendorId }: VendorDetailPanelProps) {
  const { data: vendor, isLoading } = useVendor(vendorId);

  if (isLoading) {
    return (
      <div className="flex justify-center py-8">
        <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
      </div>
    );
  }

  if (!vendor) {
    return (
      <div className="py-8 text-center text-secondary-500">
        Vendor not found.
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Vendor Profile */}
      <Card>
        <CardHeader>
          <CardTitle>Vendor Profile</CardTitle>
        </CardHeader>
        <CardContent>
          <dl className="grid grid-cols-1 gap-x-6 gap-y-3 sm:grid-cols-2">
            <div>
              <dt className="text-sm font-medium text-secondary-500">Vendor Name</dt>
              <dd className="text-sm text-secondary-900">{vendor.vendorName}</dd>
            </div>
            <div>
              <dt className="text-sm font-medium text-secondary-500">Entity Type</dt>
              <dd className="text-sm text-secondary-900">{vendor.entityType ?? '—'}</dd>
            </div>
            <div>
              <dt className="text-sm font-medium text-secondary-500">Company Email</dt>
              <dd className="text-sm text-secondary-900">{vendor.companyEmail}</dd>
            </div>
            <div>
              <dt className="text-sm font-medium text-secondary-500">Company Phone</dt>
              <dd className="text-sm text-secondary-900">{vendor.companyPhone ?? '—'}</dd>
            </div>
            <div>
              <dt className="text-sm font-medium text-secondary-500">NIB</dt>
              <dd className="text-sm text-secondary-900">{vendor.nib ?? '—'}</dd>
            </div>
            <div>
              <dt className="text-sm font-medium text-secondary-500">NPWP</dt>
              <dd className="text-sm text-secondary-900">{vendor.npwp ?? '—'}</dd>
            </div>
            <div>
              <dt className="text-sm font-medium text-secondary-500">Registered Address</dt>
              <dd className="text-sm text-secondary-900">{vendor.registeredAddress ?? '—'}</dd>
            </div>
            <div>
              <dt className="text-sm font-medium text-secondary-500">Operational Address</dt>
              <dd className="text-sm text-secondary-900">{vendor.operationalAddress ?? '—'}</dd>
            </div>
            <div>
              <dt className="text-sm font-medium text-secondary-500">Website</dt>
              <dd className="text-sm text-secondary-900">{vendor.website ?? '—'}</dd>
            </div>
            <div>
              <dt className="text-sm font-medium text-secondary-500">Year Established</dt>
              <dd className="text-sm text-secondary-900">{vendor.yearEstablished ?? '—'}</dd>
            </div>
            <div>
              <dt className="text-sm font-medium text-secondary-500">Employee Count</dt>
              <dd className="text-sm text-secondary-900">
                {vendor.employeeCount != null ? vendor.employeeCount.toLocaleString() : '—'}
              </dd>
            </div>
            <div>
              <dt className="text-sm font-medium text-secondary-500">Service Coverage</dt>
              <dd className="text-sm text-secondary-900">{vendor.serviceCoverageArea ?? '—'}</dd>
            </div>
            <div>
              <dt className="text-sm font-medium text-secondary-500">Email Verified</dt>
              <dd className="text-sm">
                <Badge variant={vendor.emailVerified ? 'success' : 'warning'}>
                  {vendor.emailVerified ? 'Yes' : 'No'}
                </Badge>
              </dd>
            </div>
            <div>
              <dt className="text-sm font-medium text-secondary-500">Performance Score</dt>
              <dd className="text-sm text-secondary-900">
                {vendor.cumulativePerformanceScore != null
                  ? vendor.cumulativePerformanceScore.toFixed(2)
                  : '—'}
              </dd>
            </div>
          </dl>
        </CardContent>
      </Card>

      {/* Contacts */}
      <Card>
        <CardHeader>
          <CardTitle>Contacts ({vendor.contacts.length})</CardTitle>
        </CardHeader>
        <CardContent>
          {vendor.contacts.length === 0 ? (
            <p className="text-sm text-secondary-500">No contacts added.</p>
          ) : (
            <div className="space-y-2">
              {vendor.contacts.map((contact) => (
                <div
                  key={contact.id}
                  className="flex items-center justify-between rounded-md border border-secondary-200 px-3 py-2"
                >
                  <div>
                    <p className="text-sm font-medium text-secondary-900">{contact.name}</p>
                    <p className="text-xs text-secondary-500">
                      {contact.position && `${contact.position} · `}
                      {contact.email && `${contact.email} · `}
                      {contact.phone}
                    </p>
                  </div>
                  <Badge variant="info" size="sm">
                    {contact.contactType}
                  </Badge>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>

      {/* Vendor Catalog */}
      <Card>
        <CardHeader>
          <CardTitle>Vendor Catalog</CardTitle>
        </CardHeader>
        <CardContent>
          <CatalogApproval
            vendorId={vendor.id}
            pageSize={5}
            showHeader={false}
            showVendorColumn={false}
          />
        </CardContent>
      </Card>

      {/* Status Management */}
      <Card>
        <CardHeader>
          <CardTitle>Status Management</CardTitle>
        </CardHeader>
        <CardContent>
          <VendorStatusManagement vendorId={vendor.id} currentStatus={vendor.status} />
        </CardContent>
      </Card>

      {/* Document & Bank Account Review */}
      <Card>
        <CardHeader>
          <CardTitle>Document & Bank Account Review</CardTitle>
        </CardHeader>
        <CardContent>
          <VendorReviewWorkflow
            vendorId={vendor.id}
            documents={vendor.documents}
            bankAccounts={vendor.bankAccounts}
          />
        </CardContent>
      </Card>
    </div>
  );
}
