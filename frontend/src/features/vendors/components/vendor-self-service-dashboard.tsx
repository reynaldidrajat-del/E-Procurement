import { Link } from 'react-router-dom';
import { Badge } from '@/components/ui';
import {
  DocumentSection,
  KpiCard,
  KpiGrid,
  PageHeader,
} from '@/components/shared/operational-layout';
import { formatLocaleDate } from '@/lib/utils';
import { useInvoices } from '@/features/invoices/hooks/use-invoices';
import { useNotifications } from '@/features/notifications/hooks/use-notifications';
import { usePurchaseOrders } from '@/features/orders/hooks/use-purchase-orders';
import { useVendorMaterials, useVendorServices } from '../hooks/use-vendor-catalog';
import { useVendorCompleteness, useVendorProfile } from '../hooks/use-vendor-profile';
import type { VendorStatus } from '../types';

interface VendorSelfServiceDashboardProps {
  vendorId: string;
}

const activeOrderStatuses = new Set(['issued', 'acknowledged', 'partially_delivered']);
const openInvoiceStatuses = new Set(['submitted', 'pending_verification', 'verified', 'approved_for_payment', 'on_hold']);

const vendorStatusVariant: Record<VendorStatus, 'default' | 'success' | 'warning' | 'danger' | 'info'> = {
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

export function VendorSelfServiceDashboard({ vendorId }: VendorSelfServiceDashboardProps) {
  const { data: vendor, isLoading: isVendorLoading } = useVendorProfile(vendorId);
  const { data: completeness } = useVendorCompleteness(vendorId);
  const { data: materialsData } = useVendorMaterials(vendorId, { pageSize: 100 });
  const { data: servicesData } = useVendorServices(vendorId, { pageSize: 100 });
  const { data: purchaseOrdersData } = usePurchaseOrders({ vendorId, pageSize: 100 });
  const { data: invoicesData } = useInvoices({ vendorId, pageSize: 100 });
  const { data: notifications } = useNotifications();

  const materials = materialsData?.data ?? [];
  const services = servicesData?.data ?? [];
  const purchaseOrders = purchaseOrdersData?.data ?? [];
  const invoices = invoicesData?.data ?? [];
  const unreadNotifications = (notifications ?? []).filter((notification) => !notification.isRead);
  const activeOrders = purchaseOrders.filter((order) => activeOrderStatuses.has(order.status));
  const openInvoices = invoices.filter((invoice) => openInvoiceStatuses.has(invoice.status));

  if (isVendorLoading) {
    return <div className="h-44 animate-pulse rounded-lg bg-secondary-100" />;
  }

  return (
    <div className="space-y-6">
      <PageHeader
        eyebrow="Vendor Portal"
        title="Dashboard"
        description="Status, readiness, catalog coverage, and active procurement transactions."
        meta={vendor && <Badge variant={vendorStatusVariant[vendor.status]}>{vendor.status.replace(/_/g, ' ')}</Badge>}
      />

      <div className="grid gap-4 xl:grid-cols-[minmax(0,1.5fr)_minmax(18rem,0.9fr)]">
        <DocumentSection
          title={vendor?.vendorName ?? 'Vendor Profile'}
          description="Portal operasional untuk profil, katalog, PO, invoice, dan notifikasi vendor."
        >
            <dl className="grid gap-4 text-sm sm:grid-cols-3">
              <div>
                <dt className="font-medium text-secondary-500">Notification Email</dt>
                <dd className="mt-1 break-words text-secondary-900">{vendor?.companyEmail ?? '-'}</dd>
              </div>
              <div>
                <dt className="font-medium text-secondary-500">Business Entity</dt>
                <dd className="mt-1 text-secondary-900">{vendor?.entityType?.toUpperCase() ?? '-'}</dd>
              </div>
              <div>
                <dt className="font-medium text-secondary-500">Last Updated</dt>
                <dd className="mt-1 text-secondary-900">
                  {vendor?.updatedAt ? formatLocaleDate(vendor.updatedAt) : '-'}
                </dd>
              </div>
            </dl>
        </DocumentSection>

        <DocumentSection title="Readiness">
            <div className="space-y-3">
              <ReadinessItem label="Company profile" complete={!!completeness?.profileComplete} />
              <ReadinessItem label="Contacts" complete={!!completeness?.hasContacts} />
              <ReadinessItem label="Bank accounts" complete={!!completeness?.hasBankAccounts} />
              <ReadinessItem label="Required documents" complete={!!completeness?.hasDocuments} />
            </div>
            {completeness && !completeness.isReady && (
              <p className="mt-4 text-sm text-secondary-500">
                {completeness.missingFields.slice(0, 3).join(', ')}
                {completeness.missingFields.length > 3 ? ` and ${completeness.missingFields.length - 3} more` : ''}
              </p>
            )}
        </DocumentSection>
      </div>

      <KpiGrid columns="four">
        <KpiCard label="Catalog Items" value={materials.length + services.length} helper={`${materials.length} materials, ${services.length} services`} />
        <KpiCard label="Active Orders" value={activeOrders.length} tone="info" helper="Issued or in delivery flow" />
        <KpiCard label="Open Invoices" value={openInvoices.length} tone="warning" helper="Submitted until paid" />
        <KpiCard label="Unread Notifications" value={unreadNotifications.length} tone="info" helper="Action and status updates" />
      </KpiGrid>

      <div className="grid gap-4 lg:grid-cols-3">
        <ActionCard
          title="Maintain Catalog"
          description="Tambah material, service, harga indikatif, dan upload massal katalog."
          href="/vendor-portal/catalog"
        />
        <ActionCard
          title="Update Compliance"
          description="Perbarui kontak, rekening bank, dan dokumen compliance sebelum kedaluwarsa."
          href="/vendor-portal/profile"
        />
        <ActionCard
          title="Review Transactions"
          description="Pantau PO, invoice, pembayaran, dan notifikasi dari procurement."
          href="/vendor-portal/orders"
        />
      </div>
    </div>
  );
}

function ReadinessItem({ label, complete }: { label: string; complete: boolean }) {
  return (
    <div className="flex items-center justify-between gap-3 text-sm">
      <span className="text-secondary-700">{label}</span>
      <Badge variant={complete ? 'success' : 'warning'} size="sm">
        {complete ? 'Ready' : 'Open'}
      </Badge>
    </div>
  );
}

function ActionCard({ title, description, href }: { title: string; description: string; href: string }) {
  return (
    <Link
      to={href}
      className="block rounded-lg border border-secondary-200 bg-white p-5 shadow-sm transition-colors hover:border-primary-300 hover:bg-primary-50/40 focus:outline-none focus:ring-2 focus:ring-primary-500"
    >
      <h3 className="text-sm font-semibold text-secondary-900">{title}</h3>
      <p className="mt-2 text-sm text-secondary-600">{description}</p>
    </Link>
  );
}
