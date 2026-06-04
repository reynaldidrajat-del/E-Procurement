import { useState, type ReactNode } from 'react';
import { Link, useLocation } from 'react-router-dom';
import { useAuth } from '@/providers/auth-provider';
import { SidebarNavigation } from './sidebar-navigation';
import { Breadcrumbs } from './breadcrumbs';

interface DashboardLayoutProps {
  children: ReactNode;
}

/**
 * Main dashboard layout with sidebar navigation, header, and breadcrumbs.
 * Used as the wrapper for all authenticated internal dashboard and vendor portal pages.
 */
export function DashboardLayout({ children }: DashboardLayoutProps) {
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const location = useLocation();
  const { user } = useAuth();
  const moduleTitle = getModuleTitle(location.pathname);
  const isVendorUser = user?.userType === 'vendor';

  return (
    <div className="flex h-screen overflow-hidden bg-secondary-50">
      {/* Sidebar */}
      <SidebarNavigation isOpen={sidebarOpen} onClose={() => setSidebarOpen(false)} />

      {/* Main content area */}
      <div className="flex min-w-0 flex-1 flex-col overflow-hidden">
        {/* Top header bar */}
        <header className="flex h-16 items-center gap-4 border-b border-secondary-200 bg-white px-4 lg:px-6">
          {/* Mobile menu button */}
          <button
            type="button"
            onClick={() => setSidebarOpen(true)}
            className="rounded-md p-2 text-gray-600 hover:bg-gray-100 hover:text-gray-900 lg:hidden"
            aria-label="Open sidebar"
          >
            <svg className="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M3.75 6.75h16.5M3.75 12h16.5m-16.5 5.25h16.5" />
            </svg>
          </button>

          <div className="min-w-0">
            <p className="text-xs font-medium text-secondary-500">Current module</p>
            <p className="truncate text-sm font-semibold text-secondary-950">{moduleTitle}</p>
          </div>

          <div className="hidden max-w-md flex-1 lg:block">
            <label className="sr-only" htmlFor="global-search">
              Search documents
            </label>
            <input
              id="global-search"
              type="search"
              placeholder={isVendorUser ? 'Search catalog, PO, invoice...' : 'Search PR, RFQ, PO, vendor...'}
              className="h-9 w-full rounded-md border border-secondary-300 bg-secondary-50 px-3 text-sm outline-none transition focus:border-primary-500 focus:bg-white focus:ring-1 focus:ring-primary-500"
            />
          </div>

          <div className="flex items-center gap-2">
            {isVendorUser ? (
              <>
                <Link
                  to="/vendor-portal/catalog"
                  className="hidden rounded-md border border-secondary-300 px-3 py-1.5 text-sm font-medium text-secondary-700 transition hover:bg-secondary-50 md:inline-flex"
                >
                  Update Catalog
                </Link>
                <Link
                  to="/vendor-portal/invoices"
                  className="hidden rounded-md bg-amber-500 px-3 py-1.5 text-sm font-semibold text-slate-950 transition hover:bg-amber-400 md:inline-flex"
                >
                  Submit Invoice
                </Link>
              </>
            ) : (
              <>
                <Link
                  to="/purchase-requests"
                  className="hidden rounded-md border border-secondary-300 px-3 py-1.5 text-sm font-medium text-secondary-700 transition hover:bg-secondary-50 md:inline-flex"
                >
                  Create PR
                </Link>
                <Link
                  to="/rfq/create"
                  className="hidden rounded-md bg-amber-500 px-3 py-1.5 text-sm font-semibold text-slate-950 transition hover:bg-amber-400 md:inline-flex"
                >
                  Create RFQ
                </Link>
              </>
            )}
            <Link
              to={isVendorUser ? '/vendor-portal/notifications' : '/notifications'}
              className="rounded-md p-2 text-secondary-600 transition hover:bg-secondary-100 hover:text-secondary-950"
              aria-label="Open notifications"
            >
              <svg className="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M14.857 17.082a23.848 23.848 0 0 0 5.454-1.31A8.967 8.967 0 0 1 18 9.75V9A6 6 0 0 0 6 9v.75a8.967 8.967 0 0 1-2.312 6.022 23.848 23.848 0 0 0 5.454 1.31m5.715 0a3 3 0 0 1-5.714 0" />
              </svg>
            </Link>
          </div>
        </header>

        {/* Page content */}
        <main className="min-w-0 flex-1 overflow-y-auto p-4 lg:p-6">
          <Breadcrumbs />
          {children}
        </main>
      </div>
    </div>
  );
}

function getModuleTitle(pathname: string): string {
  if (pathname === '/') return 'Home / Dashboard';
  if (pathname === '/vendor-portal' || pathname.startsWith('/vendor-portal/dashboard')) return 'Vendor Portal / Dashboard';
  if (pathname.startsWith('/vendor-portal/profile')) return 'Vendor Portal / Profile and Compliance';
  if (pathname.startsWith('/vendor-portal/catalog')) return 'Vendor Portal / Catalog';
  if (pathname.startsWith('/vendor-portal/rfq') || pathname.startsWith('/vendor-portal/bids')) return 'Vendor Portal / RFQ and Bids';
  if (pathname.startsWith('/vendor-portal/orders')) return 'Vendor Portal / Orders';
  if (pathname.startsWith('/vendor-portal/invoices')) return 'Vendor Portal / Invoices';
  if (pathname.startsWith('/vendor-portal/notifications')) return 'Vendor Portal / Notifications';
  if (pathname.startsWith('/projects')) return 'Project Control / Projects';
  if (pathname.startsWith('/procurement-plan')) return 'Project Control / Procurement Plans';
  if (pathname.startsWith('/intake')) return 'Project Control / Guided Intake';
  if (pathname === '/purchase' || pathname.startsWith('/purchase/')) return 'Purchase / Goods Order / Workspace';
  if (pathname.startsWith('/purchase-requests')) return 'Purchase / Goods Order / Purchase Requests';
  if (pathname.startsWith('/rfq')) return 'Purchase / Goods Order / RFQ';
  if (pathname.startsWith('/sourcing')) return 'Purchase / Goods Order / Strategic Sourcing';
  if (pathname.startsWith('/evaluation')) return 'Purchase / Goods Order / Evaluation';
  if (pathname.startsWith('/approval')) return 'Purchase / Goods Order / Approvals';
  if (pathname.startsWith('/orders')) return 'Purchase / Goods Order / Purchase Orders';
  if (pathname.startsWith('/contracts')) return 'Contract and Delivery / Contracts';
  if (pathname.startsWith('/clm')) return 'Contract and Delivery / Contract Lifecycle';
  if (pathname.startsWith('/delivery')) return 'Contract and Delivery / Delivery and GRN';
  if (pathname.startsWith('/invoices')) return 'Finance / Invoices';
  if (pathname.startsWith('/finance')) return 'Finance / Integration';
  if (pathname.startsWith('/vendors')) return 'Supplier / Vendors';
  if (pathname.startsWith('/vendor-performance')) return 'Supplier / Vendor Performance';
  if (pathname.startsWith('/reports')) return 'Reporting and Governance / Reports';
  if (pathname.startsWith('/control-tower')) return 'Reporting and Governance / Spend Control Tower';
  if (pathname.startsWith('/audit')) return 'Reporting and Governance / Audit Log';
  if (pathname.startsWith('/automation')) return 'Administration / Workflow Automation';
  if (pathname.startsWith('/data-platform')) return 'Administration / Data Platform';
  if (pathname.startsWith('/master/materials')) return 'Administration / Master Materials';
  if (pathname.startsWith('/integrations')) return 'Administration / Integrations';
  if (pathname.startsWith('/platform')) return 'Administration / Enterprise Hardening';
  if (pathname.startsWith('/users')) return 'Administration / Users';
  if (pathname.startsWith('/roles')) return 'Administration / Roles';
  if (pathname.startsWith('/notifications')) return 'Home / Notifications';
  return 'E-Procurement';
}
