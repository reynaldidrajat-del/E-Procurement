import { Navigate, Routes, Route } from 'react-router-dom';
import { ProtectedRoute } from '@/lib/auth/protected-route';
import { DashboardLayout } from '@/components/shared/dashboard-layout';
import { RegisterPage } from '@/features/vendors/pages/register-page';
import { VerifyEmailPage } from '@/features/vendors/pages/verify-email-page';
import { VendorPortalPage, type VendorPortalSection } from '@/features/vendors/pages/vendor-portal-page';

const VENDOR_PORTAL_ROLES = ['vendor_admin', 'vendor_sales', 'vendor_finance', 'vendor_technical'];

function protectedVendorPortalPage(section: VendorPortalSection) {
  return (
    <ProtectedRoute access={{ userTypes: ['vendor'], roles: VENDOR_PORTAL_ROLES }}>
      <DashboardLayout>
        <VendorPortalPage section={section} />
      </DashboardLayout>
    </ProtectedRoute>
  );
}

/**
 * Vendor Portal route group.
 * Public routes: register, verify-email
 * Protected routes: vendor self-service workspace (requires vendor user type)
 */
export function VendorPortalRoutes() {
  return (
    <Routes>
      {/* Public vendor routes */}
      <Route path="register" element={<RegisterPage />} />
      <Route path="verify-email" element={<VerifyEmailPage />} />

      {/* Protected vendor routes - requires authenticated vendor user */}
      <Route index element={<Navigate to="dashboard" replace />} />
      <Route path="dashboard" element={protectedVendorPortalPage('dashboard')} />
      <Route path="profile" element={protectedVendorPortalPage('profile')} />
      <Route path="catalog" element={protectedVendorPortalPage('catalog')} />
      <Route path="rfq" element={protectedVendorPortalPage('sourcing')} />
      <Route path="bids" element={protectedVendorPortalPage('sourcing')} />
      <Route path="orders" element={protectedVendorPortalPage('orders')} />
      <Route path="invoices" element={protectedVendorPortalPage('invoices')} />
      <Route path="notifications" element={protectedVendorPortalPage('notifications')} />
      <Route path="*" element={<Navigate to="dashboard" replace />} />
    </Routes>
  );
}
