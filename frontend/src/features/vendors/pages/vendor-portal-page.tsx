import { Card, CardContent } from '@/components/ui';
import { useAuth } from '@/providers/auth-provider';
import { VendorProfileSelfService } from '../components/vendor-profile-self-service';
import { VendorSelfServiceDashboard } from '../components/vendor-self-service-dashboard';
import {
  VendorCatalogWorkspace,
  VendorInvoicesWorkspace,
  VendorNotificationsWorkspace,
  VendorOrdersWorkspace,
  VendorSourcingWorkspace,
} from '../components/vendor-transaction-workspaces';

export type VendorPortalSection =
  | 'dashboard'
  | 'profile'
  | 'catalog'
  | 'sourcing'
  | 'orders'
  | 'invoices'
  | 'notifications';

interface VendorPortalPageProps {
  section?: VendorPortalSection;
}

export function VendorPortalPage({ section = 'dashboard' }: VendorPortalPageProps) {
  const { user } = useAuth();

  return (
    <div className="min-w-0">
      {user?.vendorId ? (
        <VendorPortalSectionContent section={section} vendorId={user.vendorId} />
      ) : (
        <Card>
          <CardContent>
            <p className="text-sm text-secondary-600">
              This vendor account is not linked to a vendor profile. Please contact procurement administration.
            </p>
          </CardContent>
        </Card>
      )}
    </div>
  );
}

function VendorPortalSectionContent({ section, vendorId }: { section: VendorPortalSection; vendorId: string }) {
  switch (section) {
    case 'profile':
      return <VendorProfileSelfService vendorId={vendorId} />;
    case 'catalog':
      return <VendorCatalogWorkspace vendorId={vendorId} />;
    case 'sourcing':
      return <VendorSourcingWorkspace />;
    case 'orders':
      return <VendorOrdersWorkspace vendorId={vendorId} />;
    case 'invoices':
      return <VendorInvoicesWorkspace vendorId={vendorId} />;
    case 'notifications':
      return <VendorNotificationsWorkspace />;
    case 'dashboard':
    default:
      return <VendorSelfServiceDashboard vendorId={vendorId} />;
  }
}
