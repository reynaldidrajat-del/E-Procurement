import { Suspense } from 'react';
import { Routes, Route } from 'react-router-dom';
import { ProtectedRoute } from '@/lib/auth/protected-route';
import { ErrorBoundary } from '@/components/shared/error-boundary';
import { PageLoadingFallback } from '@/components/shared/loading-spinner';
import { DashboardLayout } from '@/components/shared/dashboard-layout';
import { VendorPortalRoutes } from '@/app/vendor-portal';
import {
  LoginPage,
  UnauthorizedPage,
  DashboardPage,
  ProjectsPage,
  UsersPage,
  RolesPage,
  ProcurementPlansPage,
  IntakePage,
  PurchaseWorkspacePage,
  PurchaseRequestsPage,
  RfqListPage,
  SourcingPage,
  EvaluationPage,
  ApprovalsPage,
  OrdersPage,
  ContractsPage,
  ClmPage,
  DeliveryPage,
  InvoicesPage,
  FinancePage,
  VendorsPage,
  CatalogApprovalPage,
  VendorPerformancePage,
  ReportsPage,
  ControlTowerPage,
  PlatformHardeningPage,
  AutomationPage,
  DataPlatformPage,
  MasterMaterialsPage,
  IntegrationsPage,
  AuditPage,
  NotificationsPage,
} from '@/app/routes';

/**
 * Root application component.
 * Configures React Router v6 with:
 * - Public routes (login, unauthorized)
 * - Vendor Portal route group (separate layout)
 * - Internal Dashboard route group (with sidebar layout)
 * - Route-level code splitting via React.lazy
 * - Global error boundary
 * - Suspense loading states
 */
function App() {
  return (
    <ErrorBoundary>
      <Routes>
        {/* Public routes - no layout wrapper */}
        <Route path="/login" element={<LoginPage />} />
        <Route path="/unauthorized" element={<UnauthorizedPage />} />

        {/* Vendor Portal routes - separate route group with own layout */}
        <Route path="/vendor-portal/*" element={<VendorPortalRoutes />} />

        {/* Internal Dashboard routes - protected with sidebar layout */}
        <Route
          path="/*"
          element={
            <ProtectedRoute access={{ userTypes: ['internal'] }}>
              <DashboardLayout>
                <Suspense fallback={<PageLoadingFallback />}>
                  <DashboardRoutes />
                </Suspense>
              </DashboardLayout>
            </ProtectedRoute>
          }
        />
      </Routes>
    </ErrorBoundary>
  );
}

/**
 * Internal dashboard route definitions.
 * All routes here are protected and rendered within the DashboardLayout.
 * Each route uses React.lazy for code splitting.
 */
function DashboardRoutes() {
  return (
    <Routes>
      {/* Dashboard home */}
      <Route index element={<DashboardPage />} />

      {/* Projects */}
      <Route path="projects" element={<ProjectsPage />} />
      <Route path="projects/:id" element={<ProjectsPage />} />

      {/* Procurement Plans */}
      <Route path="procurement-plan" element={<ProcurementPlansPage />} />
      <Route path="procurement-plan/:id" element={<ProcurementPlansPage />} />

      {/* Purchase Requests */}
      <Route path="intake" element={<IntakePage />} />
      <Route path="purchase" element={<PurchaseWorkspacePage />} />
      <Route path="purchase-requests" element={<PurchaseRequestsPage />} />
      <Route path="purchase-requests/:id" element={<PurchaseRequestsPage />} />

      {/* RFQ & Tenders */}
      <Route path="rfq/*" element={<RfqListPage />} />
      <Route path="sourcing/*" element={<SourcingPage />} />

      {/* Evaluation */}
      <Route path="evaluation/*" element={<EvaluationPage />} />

      {/* Approvals */}
      <Route path="approval/*" element={<ApprovalsPage />} />

      {/* Purchase Orders */}
      <Route path="orders" element={<OrdersPage />} />
      <Route path="orders/:id" element={<OrdersPage />} />

      {/* Contracts */}
      <Route path="contracts" element={<ContractsPage />} />
      <Route path="contracts/:id" element={<ContractsPage />} />
      <Route path="clm/*" element={<ClmPage />} />

      {/* Delivery & GRN */}
      <Route path="delivery/*" element={<DeliveryPage />} />

      {/* Invoices */}
      <Route path="invoices" element={<InvoicesPage />} />
      <Route path="invoices/:id" element={<InvoicesPage />} />
      <Route path="finance/*" element={<FinancePage />} />

      {/* Vendors (internal management) */}
      <Route path="vendors" element={<VendorsPage />} />
      <Route path="vendors/:id" element={<VendorsPage />} />
      <Route path="catalog-approval" element={<CatalogApprovalPage />} />

      {/* Vendor Performance */}
      <Route path="vendor-performance/*" element={<VendorPerformancePage />} />

      {/* Reports */}
      <Route path="reports/*" element={<ReportsPage />} />
      <Route path="control-tower/*" element={<ControlTowerPage />} />
      <Route path="platform/*" element={<PlatformHardeningPage />} />
      <Route path="automation/*" element={<AutomationPage />} />
      <Route path="data-platform/*" element={<DataPlatformPage />} />
      <Route path="master/materials" element={<MasterMaterialsPage />} />
      <Route path="integrations/*" element={<IntegrationsPage />} />

      {/* Audit Log */}
      <Route path="audit/*" element={<AuditPage />} />

      {/* Users & Roles */}
      <Route path="users/*" element={<UsersPage />} />
      <Route path="roles/*" element={<RolesPage />} />

      {/* Notifications */}
      <Route path="notifications/*" element={<NotificationsPage />} />

      {/* Catch-all - redirect to dashboard */}
      <Route path="*" element={<DashboardPage />} />
    </Routes>
  );
}

export default App;
