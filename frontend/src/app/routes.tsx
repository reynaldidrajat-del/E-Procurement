import { lazy } from 'react';

/**
 * Route-level code splitting using React.lazy.
 * Each feature page is loaded on demand for better initial bundle size.
 */

// Auth pages (not lazy - needed immediately for login flow)
export { LoginPage } from '@/features/auth/pages/login-page';
export { UnauthorizedPage } from '@/features/auth/pages/unauthorized-page';

// Dashboard
export const DashboardPage = lazy(() =>
  import('@/features/reports/pages/dashboard-page').then((m) => ({ default: m.DashboardPage }))
);

// Projects
export const ProjectsPage = lazy(() =>
  import('@/features/projects/pages/projects-page').then((m) => ({ default: m.ProjectsPage }))
);

// Users & Roles
export const UsersPage = lazy(() =>
  import('@/features/users/pages/users-page').then((m) => ({ default: m.UsersPage }))
);
export const RolesPage = lazy(() =>
  import('@/features/users/pages/roles-page').then((m) => ({ default: m.RolesPage }))
);

// Procurement Plans
export const ProcurementPlansPage = lazy(() =>
  import('@/features/procurement-plan/pages/plans-page').then((m) => ({ default: m.PlansPage }))
);

// Purchase Requests
export const PurchaseRequestsPage = lazy(() =>
  import('@/features/purchase-requests/pages/purchase-requests-page').then((m) => ({ default: m.PurchaseRequestsPage }))
);

// Guided Intake
export const IntakePage = lazy(() =>
  import('@/features/intake/pages/intake-page').then((m) => ({ default: m.IntakePage }))
);

// Purchase Workspace
export const PurchaseWorkspacePage = lazy(() =>
  import('@/features/purchase-workspace/pages/purchase-workspace-page').then((m) => ({ default: m.PurchaseWorkspacePage }))
);

// RFQ
export const RfqListPage = lazy(() =>
  import('@/features/rfq/pages/rfq-page').then((m) => ({ default: m.RfqPage }))
);

// Strategic Sourcing
export const SourcingPage = lazy(() =>
  import('@/features/sourcing/pages/sourcing-page').then((m) => ({ default: m.SourcingPage }))
);

// Evaluation
export const EvaluationPage = lazy(() =>
  import('@/features/evaluation/pages/evaluation-page').then((m) => ({ default: m.EvaluationPage }))
);

// Approvals
export const ApprovalsPage = lazy(() =>
  import('@/features/approval/pages/approval-page').then((m) => ({ default: m.ApprovalPage }))
);

// Purchase Orders
export const OrdersPage = lazy(() =>
  import('@/features/orders/pages/purchase-orders-page').then((m) => ({ default: m.PurchaseOrdersPage }))
);

// Contracts
export const ContractsPage = lazy(() =>
  import('@/features/contracts/pages/contracts-page').then((m) => ({ default: m.ContractsPage }))
);

// Contract Lifecycle
export const ClmPage = lazy(() =>
  import('@/features/clm/pages/clm-page').then((m) => ({ default: m.ClmPage }))
);

// Delivery
export const DeliveryPage = lazy(() =>
  import('@/features/delivery/pages/delivery-page').then((m) => ({ default: m.DeliveryPage }))
);

// Invoices
export const InvoicesPage = lazy(() =>
  import('@/features/invoices/pages/invoices-page').then((m) => ({ default: m.InvoicesPage }))
);

// Finance Integration
export const FinancePage = lazy(() =>
  import('@/features/finance/pages/finance-page').then((m) => ({ default: m.FinancePage }))
);

// Vendors (internal management)
export const VendorsPage = lazy(() =>
  import('@/features/vendors/pages/vendors-page').then((m) => ({ default: m.VendorsPage }))
);
export const CatalogApprovalPage = lazy(() =>
  import('@/features/vendors/pages/catalog-approval-page').then((m) => ({ default: m.CatalogApprovalPage }))
);

// Vendor Performance
export const VendorPerformancePage = lazy(() =>
  import('@/features/vendor-performance/pages/vendor-performance-page').then((m) => ({ default: m.VendorPerformancePage }))
);

// Reports
export const ReportsPage = lazy(() =>
  import('@/features/reports/pages/reports-page').then((m) => ({ default: m.ReportsPage }))
);

// Spend Control Tower
export const ControlTowerPage = lazy(() =>
  import('@/features/analytics/pages/control-tower-page').then((m) => ({ default: m.ControlTowerPage }))
);

// Enterprise Platform Hardening
export const PlatformHardeningPage = lazy(() =>
  import('@/features/platform/pages/platform-hardening-page').then((m) => ({ default: m.PlatformHardeningPage }))
);

// Workflow Automation
export const AutomationPage = lazy(() =>
  import('@/features/automation/pages/automation-page').then((m) => ({ default: m.AutomationPage }))
);

// Data Platform
export const DataPlatformPage = lazy(() =>
  import('@/features/data-platform/pages/data-platform-page').then((m) => ({ default: m.DataPlatformPage }))
);

// Master Materials
export const MasterMaterialsPage = lazy(() =>
  import('@/features/master-materials/pages/master-materials-page').then((m) => ({ default: m.MasterMaterialsPage }))
);

// Integrations
export const IntegrationsPage = lazy(() =>
  import('@/features/integrations/pages/integrations-page').then((m) => ({ default: m.IntegrationsPage }))
);

// Audit
export const AuditPage = lazy(() =>
  import('@/features/audit/pages/audit-log-page').then((m) => ({ default: m.AuditLogPage }))
);

// Notifications
export const NotificationsPage = lazy(() =>
  import('@/features/notifications/pages/notifications-page').then((m) => ({ default: m.NotificationsPage }))
);
