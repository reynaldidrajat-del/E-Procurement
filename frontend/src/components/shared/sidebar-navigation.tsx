import { Link, useLocation } from 'react-router-dom';
import { useAuth } from '@/providers/auth-provider';
import { hasAnyPermission, hasAnyRole } from '@/lib/auth/rbac';
import { cn } from '@/lib/utils';
import { useCallback, useEffect, useMemo, useState } from 'react';

interface NavItem {
  label: string;
  path: string;
  icon: string;
  /** Permissions required (user needs at least one) */
  permissions?: string[];
  /** Roles required (user needs at least one) */
  roles?: string[];
  /** Sub-items for nested navigation */
  children?: NavItem[];
}

interface NavGroup {
  label: string;
  items: NavItem[];
}

/** Internal dashboard navigation items */
const DASHBOARD_NAV_ITEMS: NavItem[] = [
  {
    label: 'Dashboard',
    path: '/',
    icon: 'home',
  },
  {
    label: 'Projects',
    path: '/projects',
    icon: 'folder',
    permissions: ['projects:read'],
  },
  {
    label: 'Procurement Plans',
    path: '/procurement-plan',
    icon: 'clipboard-list',
    permissions: ['procurement_plans:read'],
  },
  {
    label: 'Guided Intake',
    path: '/intake',
    icon: 'clipboard-list',
    permissions: ['purchase_requests:create'],
  },
  {
    label: 'Purchase Workspace',
    path: '/purchase',
    icon: 'shopping-cart',
    permissions: ['purchase_requests:read', 'rfqs:read', 'purchase_orders:read'],
  },
  {
    label: 'Purchase Requests',
    path: '/purchase-requests',
    icon: 'document-text',
    permissions: ['purchase_requests:read'],
  },
  {
    label: 'RFQ & Tenders',
    path: '/rfq',
    icon: 'megaphone',
    permissions: ['rfqs:read'],
  },
  {
    label: 'Strategic Sourcing',
    path: '/sourcing',
    icon: 'chart-bar',
    permissions: ['rfqs:read'],
  },
  {
    label: 'Evaluation',
    path: '/evaluation',
    icon: 'chart-bar',
    permissions: ['evaluations:read'],
  },
  {
    label: 'Approvals',
    path: '/approval',
    icon: 'check-circle',
    permissions: ['approvals:read'],
  },
  {
    label: 'Purchase Orders',
    path: '/orders',
    icon: 'shopping-cart',
    permissions: ['purchase_orders:read'],
  },
  {
    label: 'Contracts',
    path: '/contracts',
    icon: 'document-duplicate',
    permissions: ['contracts:read'],
  },
  {
    label: 'Contract Lifecycle',
    path: '/clm',
    icon: 'document-duplicate',
    permissions: ['contracts:read'],
  },
  {
    label: 'Delivery & GRN',
    path: '/delivery',
    icon: 'truck',
    permissions: ['delivery:read'],
  },
  {
    label: 'Invoices',
    path: '/invoices',
    icon: 'currency-dollar',
    permissions: ['invoices:read'],
  },
  {
    label: 'Finance Integration',
    path: '/finance',
    icon: 'currency-dollar',
    permissions: ['invoices:read'],
  },
  {
    label: 'Vendors',
    path: '/vendors',
    icon: 'building-office',
    permissions: ['vendors:read'],
  },
  {
    label: 'Catalog Approval',
    path: '/catalog-approval',
    icon: 'squares-2x2',
    permissions: ['catalog:read'],
  },
  {
    label: 'Vendor Performance',
    path: '/vendor-performance',
    icon: 'star',
    permissions: ['performance:read'],
  },
  {
    label: 'Reports',
    path: '/reports',
    icon: 'presentation-chart-bar',
    permissions: ['reports:read'],
  },
  {
    label: 'Spend Control Tower',
    path: '/control-tower',
    icon: 'presentation-chart-bar',
    permissions: ['reports:read'],
  },
  {
    label: 'Enterprise Hardening',
    path: '/platform',
    icon: 'shield-check',
    permissions: ['users:read'],
  },
  {
    label: 'Workflow Automation',
    path: '/automation',
    icon: 'chart-bar',
    permissions: ['users:read'],
  },
  {
    label: 'Data Platform',
    path: '/data-platform',
    icon: 'presentation-chart-bar',
    permissions: ['reports:read'],
  },
  {
    label: 'Master Materials',
    path: '/master/materials',
    icon: 'clipboard-list',
    permissions: ['catalog:read'],
  },
  {
    label: 'Integrations',
    path: '/integrations',
    icon: 'squares-2x2',
    permissions: ['users:read'],
  },
  {
    label: 'Audit Log',
    path: '/audit',
    icon: 'shield-check',
    permissions: ['audit:read'],
  },
  {
    label: 'Users & Roles',
    path: '/users',
    icon: 'users',
    permissions: ['users:read'],
  },
  {
    label: 'Notifications',
    path: '/notifications',
    icon: 'bell',
  },
];

const findDashboardItem = (path: string) => {
  const item = DASHBOARD_NAV_ITEMS.find((navItem) => navItem.path === path);
  if (!item) {
    throw new Error(`Missing dashboard navigation item: ${path}`);
  }
  return item;
};

const DASHBOARD_NAV_GROUPS: NavGroup[] = [
  {
    label: 'Home',
    items: [
      findDashboardItem('/'),
      findDashboardItem('/notifications'),
    ],
  },
  {
    label: 'Project Control',
    items: [
      findDashboardItem('/projects'),
      findDashboardItem('/procurement-plan'),
      findDashboardItem('/intake'),
    ],
  },
  {
    label: 'Purchase / Goods Order',
    items: [
      findDashboardItem('/purchase'),
      findDashboardItem('/purchase-requests'),
      findDashboardItem('/rfq'),
      findDashboardItem('/sourcing'),
      findDashboardItem('/evaluation'),
      findDashboardItem('/approval'),
      findDashboardItem('/orders'),
    ],
  },
  {
    label: 'Contract and Delivery',
    items: [
      findDashboardItem('/contracts'),
      findDashboardItem('/clm'),
      findDashboardItem('/delivery'),
    ],
  },
  {
    label: 'Finance',
    items: [
      findDashboardItem('/invoices'),
      findDashboardItem('/finance'),
    ],
  },
  {
    label: 'Supplier',
    items: [
      findDashboardItem('/vendors'),
      findDashboardItem('/catalog-approval'),
      findDashboardItem('/vendor-performance'),
    ],
  },
  {
    label: 'Reporting and Governance',
    items: [
      findDashboardItem('/reports'),
      findDashboardItem('/control-tower'),
      findDashboardItem('/audit'),
    ],
  },
  {
    label: 'Administration',
    items: [
      findDashboardItem('/automation'),
      findDashboardItem('/data-platform'),
      findDashboardItem('/master/materials'),
      findDashboardItem('/integrations'),
      findDashboardItem('/platform'),
      findDashboardItem('/users'),
    ],
  },
];

/** Vendor portal navigation items */
const VENDOR_NAV_ITEMS: NavItem[] = [
  {
    label: 'Dashboard',
    path: '/vendor-portal/dashboard',
    icon: 'home',
  },
  {
    label: 'Profile & Compliance',
    path: '/vendor-portal/profile',
    icon: 'building-office',
  },
  {
    label: 'Catalog',
    path: '/vendor-portal/catalog',
    icon: 'squares-2x2',
  },
  {
    label: 'RFQ Invitations',
    path: '/vendor-portal/rfq',
    icon: 'megaphone',
  },
  {
    label: 'My Bids',
    path: '/vendor-portal/bids',
    icon: 'document-text',
  },
  {
    label: 'Orders',
    path: '/vendor-portal/orders',
    icon: 'shopping-cart',
  },
  {
    label: 'Invoices',
    path: '/vendor-portal/invoices',
    icon: 'currency-dollar',
  },
  {
    label: 'Notifications',
    path: '/vendor-portal/notifications',
    icon: 'bell',
  },
];

const VENDOR_NAV_GROUPS: NavGroup[] = [
  {
    label: 'Vendor Portal',
    items: VENDOR_NAV_ITEMS,
  },
];

/** Simple icon component using SVG paths */
function NavIcon({ name, className }: { name: string; className?: string }) {
  const icons: Record<string, string> = {
    home: 'M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6',
    folder: 'M3 7v10a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2h-6l-2-2H5a2 2 0 00-2 2z',
    'clipboard-list': 'M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-3 7h3m-3 4h3m-6-4h.01M9 16h.01',
    'document-text': 'M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z',
    megaphone: 'M11 5.882V19.24a1.76 1.76 0 01-3.417.592l-2.147-6.15M18 13a3 3 0 100-6M5.436 13.683A4.001 4.001 0 017 6h1.832c4.1 0 7.625-1.234 9.168-3v14c-1.543-1.766-5.067-3-9.168-3H7a3.988 3.988 0 01-1.564-.317z',
    'chart-bar': 'M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z',
    'check-circle': 'M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z',
    'shopping-cart': 'M3 3h2l.4 2M7 13h10l4-8H5.4M7 13L5.4 5M7 13l-2.293 2.293c-.63.63-.184 1.707.707 1.707H17m0 0a2 2 0 100 4 2 2 0 000-4zm-8 2a2 2 0 100 4 2 2 0 000-4z',
    'document-duplicate': 'M8 7v8a2 2 0 002 2h6M8 7V5a2 2 0 012-2h4.586a1 1 0 01.707.293l4.414 4.414a1 1 0 01.293.707V15a2 2 0 01-2 2h-2M8 7H6a2 2 0 00-2 2v10a2 2 0 002 2h8a2 2 0 002-2v-2',
    truck: 'M13 16V6a1 1 0 00-1-1H4a1 1 0 00-1 1v10a1 1 0 001 1h1m8-1a1 1 0 01-1 1H9m4-1V8a1 1 0 011-1h2.586a1 1 0 01.707.293l3.414 3.414a1 1 0 01.293.707V16a1 1 0 01-1 1h-1m-6-1a1 1 0 001 1h1M5 17a2 2 0 104 0m-4 0a2 2 0 114 0m6 0a2 2 0 104 0m-4 0a2 2 0 114 0',
    'currency-dollar': 'M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1M21 12a9 9 0 11-18 0 9 9 0 0118 0z',
    'building-office': 'M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4',
    star: 'M11.049 2.927c.3-.921 1.603-.921 1.902 0l1.519 4.674a1 1 0 00.95.69h4.915c.969 0 1.371 1.24.588 1.81l-3.976 2.888a1 1 0 00-.363 1.118l1.518 4.674c.3.922-.755 1.688-1.538 1.118l-3.976-2.888a1 1 0 00-1.176 0l-3.976 2.888c-.783.57-1.838-.197-1.538-1.118l1.518-4.674a1 1 0 00-.363-1.118l-3.976-2.888c-.784-.57-.38-1.81.588-1.81h4.914a1 1 0 00.951-.69l1.519-4.674z',
    'presentation-chart-bar': 'M8 13v-1m4 1v-3m4 3V8M8 21l4-4 4 4M3 4h18M4 4h16v12a1 1 0 01-1 1H5a1 1 0 01-1-1V4z',
    'shield-check': 'M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z',
    users: 'M12 4.354a4 4 0 110 5.292M15 21H3v-1a6 6 0 0112 0v1zm0 0h6v-1a6 6 0 00-9-5.197M13 7a4 4 0 11-8 0 4 4 0 018 0z',
    bell: 'M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9',
    'squares-2x2': 'M4 5a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1H5a1 1 0 01-1-1V5zm10 0a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1h-4a1 1 0 01-1-1V5zM4 15a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1H5a1 1 0 01-1-1v-4zm10 0a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1h-4a1 1 0 01-1-1v-4z',
  };

  const path = icons[name] ?? icons.home;

  return (
    <svg className={cn('h-5 w-5 shrink-0', className)} fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}>
      <path strokeLinecap="round" strokeLinejoin="round" d={path} />
    </svg>
  );
}

interface SidebarNavigationProps {
  /** Whether the sidebar is collapsed on mobile */
  isOpen: boolean;
  /** Callback to close the sidebar on mobile */
  onClose: () => void;
}

/**
 * Navigation sidebar with role-based menu visibility.
 * Shows different navigation items based on user type (internal vs vendor).
 */
export function SidebarNavigation({ isOpen, onClose }: SidebarNavigationProps) {
  const { user, logout } = useAuth();
  const location = useLocation();
  const [openGroups, setOpenGroups] = useState<Record<string, boolean>>({});

  const navGroups = useMemo(() => {
    if (!user) return [];

    const groups = user.userType === 'vendor' ? VENDOR_NAV_GROUPS : DASHBOARD_NAV_GROUPS;

    return groups
      .map((group) => ({
        ...group,
        items: group.items.filter((item) => {
          if (!item.permissions && !item.roles) return true;
          if (item.permissions && hasAnyPermission(user, item.permissions)) return true;
          if (item.roles && hasAnyRole(user, item.roles)) return true;
          return false;
        }),
      }))
      .filter((group) => group.items.length > 0);
  }, [user]);

  const isActive = useCallback((path: string): boolean => {
    if (path === '/' || path === '/vendor-portal') {
      return location.pathname === path;
    }
    return location.pathname === path || location.pathname.startsWith(`${path}/`);
  }, [location.pathname]);

  useEffect(() => {
    setOpenGroups((current) => {
      let changed = false;
      const next = { ...current };

      for (const group of navGroups) {
        const groupHasActiveItem = group.items.some((item) => isActive(item.path));
        const shouldDefaultOpen =
          groupHasActiveItem || group.label === 'Home' || group.label === 'Vendor Portal';

        if (groupHasActiveItem || next[group.label] === undefined) {
          if (next[group.label] !== shouldDefaultOpen) {
            next[group.label] = shouldDefaultOpen;
            changed = true;
          }
        }
      }

      return changed ? next : current;
    });
  }, [isActive, navGroups]);

  const toggleGroup = (label: string) => {
    setOpenGroups((current) => ({
      ...current,
      [label]: !(current[label] ?? true),
    }));
  };

  return (
    <>
      {/* Mobile overlay */}
      {isOpen && (
        <div
          className="fixed inset-0 z-40 bg-black/50 lg:hidden"
          onClick={onClose}
          aria-hidden="true"
        />
      )}

      {/* Sidebar */}
      <aside
        className={cn(
          'fixed inset-y-0 left-0 z-50 flex w-72 flex-col bg-slate-950 text-slate-100 shadow-xl transition-transform duration-200 lg:static lg:translate-x-0',
          isOpen ? 'translate-x-0' : '-translate-x-full',
        )}
      >
        {/* Logo / Brand */}
        <div className="flex h-16 items-center gap-3 border-b border-slate-800 px-4">
          <div className="flex h-9 w-9 items-center justify-center rounded-md bg-amber-500">
            <span className="text-sm font-bold text-slate-950">EP</span>
          </div>
          <div>
            <span className="block text-base font-semibold text-white">E-Procurement</span>
            <span className="text-xs text-slate-400">Purchase Control System</span>
          </div>
        </div>

        {/* Navigation items */}
        <nav className="flex-1 overflow-y-auto px-3 py-4" aria-label="Main navigation">
          <div className="space-y-5">
            {navGroups.map((group) => (
              <div key={group.label}>
                {(() => {
                  const groupHasActiveItem = group.items.some((item) => isActive(item.path));
                  const defaultOpen =
                    groupHasActiveItem || group.label === 'Home' || group.label === 'Vendor Portal';
                  const isGroupOpen = openGroups[group.label] ?? defaultOpen;

                  return (
                    <>
                      <button
                        type="button"
                        className={cn(
                          'flex w-full items-center justify-between rounded-md px-3 py-1.5 text-left text-[11px] font-semibold uppercase tracking-normal transition-colors',
                          groupHasActiveItem
                            ? 'text-amber-300'
                            : 'text-slate-500 hover:bg-slate-900 hover:text-slate-300',
                        )}
                        aria-expanded={isGroupOpen}
                        onClick={() => toggleGroup(group.label)}
                      >
                        <span className="truncate">{group.label}</span>
                        <svg
                          className={cn(
                            'h-4 w-4 shrink-0 transition-transform',
                            isGroupOpen ? 'rotate-90' : 'rotate-0',
                          )}
                          fill="none"
                          viewBox="0 0 24 24"
                          stroke="currentColor"
                          strokeWidth={1.5}
                        >
                          <path strokeLinecap="round" strokeLinejoin="round" d="M9 5l7 7-7 7" />
                        </svg>
                      </button>

                      {isGroupOpen && (
                        <ul className="mt-2 space-y-1">
                          {group.items.map((item) => {
                            const active = isActive(item.path);

                            return (
                              <li key={item.path}>
                                <Link
                                  to={item.path}
                                  onClick={onClose}
                                  className={cn(
                                    'flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition-colors',
                                    active
                                      ? 'bg-amber-500 text-slate-950 shadow-sm'
                                      : 'text-slate-300 hover:bg-slate-900 hover:text-white',
                                  )}
                                  aria-current={active ? 'page' : undefined}
                                >
                                  <NavIcon
                                    name={item.icon}
                                    className={active ? 'text-slate-950' : 'text-slate-500'}
                                  />
                                  <span className="truncate">{item.label}</span>
                                </Link>
                              </li>
                            );
                          })}
                        </ul>
                      )}
                    </>
                  );
                })()}
              </div>
            ))}
          </div>
        </nav>

        {/* User info & logout */}
        <div className="border-t border-slate-800 p-4">
          {user && (
            <div className="mb-3">
              <p className="truncate text-sm font-medium text-white">
                {user.firstName} {user.lastName}
              </p>
              <p className="truncate text-xs text-slate-400">{user.email}</p>
            </div>
          )}
          <button
            onClick={() => void logout()}
            className="flex w-full items-center gap-2 rounded-md px-3 py-2 text-sm font-medium text-slate-300 transition-colors hover:bg-slate-900 hover:text-white"
          >
            <svg className="h-5 w-5 text-slate-500" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1" />
            </svg>
            Logout
          </button>
        </div>
      </aside>
    </>
  );
}
