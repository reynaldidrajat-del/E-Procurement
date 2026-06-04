import { Badge, Card, CardContent, CardHeader, CardTitle } from '@/components/ui';
import { PageHeader } from '@/components/shared/operational-layout';
import { formatLocaleDate } from '@/lib/utils';
import { BankAccountsManagement } from './bank-accounts-management';
import { ContactsManagement } from './contacts-management';
import { DocumentUpload } from './document-upload';
import { RegistrationWizard } from './registration-wizard';
import { VendorProfileForm } from './vendor-profile-form';
import { useVendorProfile } from '../hooks/use-vendor-profile';
import type { Vendor, VendorStatus } from '../types';

interface VendorProfileSelfServiceProps {
  vendorId: string;
}

const editableProfileStatuses = new Set<VendorStatus>(['draft', 'submitted']);

const statusVariant: Record<VendorStatus, 'default' | 'success' | 'warning' | 'danger' | 'info'> = {
  draft: 'default',
  submitted: 'info',
  under_review: 'warning',
  registered: 'success',
  qualified: 'success',
  preferred: 'success',
  restricted: 'danger',
  suspended: 'danger',
  blacklisted: 'danger',
};

export function VendorProfileSelfService({ vendorId }: VendorProfileSelfServiceProps) {
  const { data: vendor, isLoading } = useVendorProfile(vendorId);

  if (isLoading) {
    return <div className="h-44 animate-pulse rounded-lg bg-secondary-100" />;
  }

  if (!vendor) {
    return (
      <Card>
        <CardContent>
          <p className="text-sm text-secondary-600">Vendor profile was not found for this account.</p>
        </CardContent>
      </Card>
    );
  }

  if (vendor.status === 'draft') {
    return (
      <div className="space-y-5">
        <PageHeader
          eyebrow="Vendor Portal"
          title="Profile & Compliance"
          description="Complete vendor registration data before procurement review."
        />
        <RegistrationWizard />
      </div>
    );
  }

  return (
    <div className="space-y-8">
      <PageHeader
        eyebrow="Vendor Portal"
        title="Profile & Compliance"
        description="Maintain company contacts, bank data, and compliance documents used by procurement."
        meta={<Badge variant={statusVariant[vendor.status]}>{formatStatus(vendor.status)}</Badge>}
      />

      {editableProfileStatuses.has(vendor.status) ? (
        <Card>
          <CardHeader>
            <div className="flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between">
              <div>
                <CardTitle>Company Profile</CardTitle>
                <p className="mt-1 text-sm text-secondary-500">
                  Legal and commercial profile data used during supplier review.
                </p>
              </div>
              <Badge variant={statusVariant[vendor.status]}>{formatStatus(vendor.status)}</Badge>
            </div>
          </CardHeader>
          <CardContent>
            <VendorProfileForm vendorId={vendorId} vendor={vendor} />
          </CardContent>
        </Card>
      ) : (
        <VendorProfileSummary vendor={vendor} />
      )}

      <section className="space-y-4">
        <ContactsManagement vendorId={vendorId} />
      </section>

      <section className="space-y-4">
        <BankAccountsManagement vendorId={vendorId} />
      </section>

      <section className="space-y-4">
        <DocumentUpload vendorId={vendorId} />
      </section>
    </div>
  );
}

function VendorProfileSummary({ vendor }: { vendor: Vendor }) {
  return (
    <Card>
      <CardHeader>
        <div className="flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between">
          <div>
            <CardTitle>Company Profile</CardTitle>
            <p className="mt-1 text-sm text-secondary-500">
              Core legal profile is locked after qualification. Keep contacts, bank data, and documents updated below.
            </p>
          </div>
          <Badge variant={statusVariant[vendor.status]}>{formatStatus(vendor.status)}</Badge>
        </div>
      </CardHeader>
      <CardContent>
        <dl className="grid gap-x-6 gap-y-4 text-sm md:grid-cols-2 xl:grid-cols-3">
          <ReadonlyField label="Company" value={vendor.vendorName} />
          <ReadonlyField label="Entity Type" value={vendor.entityType?.toUpperCase()} />
          <ReadonlyField label="NIB" value={vendor.nib} />
          <ReadonlyField label="NPWP" value={vendor.npwp} />
          <ReadonlyField label="Company Email" value={vendor.companyEmail} />
          <ReadonlyField label="Company Phone" value={vendor.companyPhone} />
          <ReadonlyField label="Website" value={vendor.website} />
          <ReadonlyField label="Year Established" value={vendor.yearEstablished?.toString()} />
          <ReadonlyField label="Employees" value={vendor.employeeCount?.toString()} />
          <ReadonlyField label="Service Coverage" value={vendor.serviceCoverageArea} />
          <ReadonlyField label="Last Updated" value={formatLocaleDate(vendor.updatedAt)} />
          <ReadonlyField label="Email Verified" value={vendor.emailVerified ? 'Yes' : 'No'} />
        </dl>

        <div className="mt-5 grid gap-4 text-sm md:grid-cols-2">
          <ReadonlyBlock label="Registered Address" value={vendor.registeredAddress} />
          <ReadonlyBlock label="Operational Address" value={vendor.operationalAddress} />
        </div>
      </CardContent>
    </Card>
  );
}

function ReadonlyField({ label, value }: { label: string; value: string | undefined }) {
  return (
    <div>
      <dt className="font-medium text-secondary-500">{label}</dt>
      <dd className="mt-1 break-words text-secondary-900">{value || '-'}</dd>
    </div>
  );
}

function ReadonlyBlock({ label, value }: { label: string; value: string | undefined }) {
  return (
    <div className="rounded-md border border-secondary-200 p-4">
      <dt className="font-medium text-secondary-500">{label}</dt>
      <dd className="mt-2 whitespace-pre-wrap text-secondary-900">{value || '-'}</dd>
    </div>
  );
}

function formatStatus(status: VendorStatus): string {
  return status.replace(/_/g, ' ');
}
