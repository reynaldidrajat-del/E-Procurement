import { Link, useLocation } from 'react-router-dom';
import { useMemo } from 'react';

interface BreadcrumbItem {
  label: string;
  path?: string;
}

interface BreadcrumbRoute {
  prefix: string;
  items: BreadcrumbItem[];
}

const ROUTE_BREADCRUMBS: BreadcrumbRoute[] = [
  {
    prefix: '/notifications',
    items: [{ label: 'Notifications', path: '/notifications' }],
  },
  {
    prefix: '/projects',
    items: [{ label: 'Project Control' }, { label: 'Projects', path: '/projects' }],
  },
  {
    prefix: '/procurement-plan',
    items: [
      { label: 'Project Control' },
      { label: 'Procurement Plans', path: '/procurement-plan' },
    ],
  },
  {
    prefix: '/intake',
    items: [{ label: 'Project Control' }, { label: 'Guided Intake', path: '/intake' }],
  },
  {
    prefix: '/purchase',
    items: [
      { label: 'Purchase' },
      { label: 'Goods Order', path: '/purchase' },
      { label: 'Workspace', path: '/purchase' },
    ],
  },
  {
    prefix: '/purchase-requests',
    items: [
      { label: 'Purchase' },
      { label: 'Goods Order', path: '/purchase' },
      { label: 'Purchase Requests', path: '/purchase-requests' },
    ],
  },
  {
    prefix: '/rfq',
    items: [
      { label: 'Purchase' },
      { label: 'Goods Order', path: '/purchase' },
      { label: 'RFQ & Tenders', path: '/rfq' },
    ],
  },
  {
    prefix: '/sourcing',
    items: [
      { label: 'Purchase' },
      { label: 'Goods Order', path: '/purchase' },
      { label: 'Strategic Sourcing', path: '/sourcing' },
    ],
  },
  {
    prefix: '/evaluation',
    items: [
      { label: 'Purchase' },
      { label: 'Goods Order', path: '/purchase' },
      { label: 'Evaluation', path: '/evaluation' },
    ],
  },
  {
    prefix: '/approval',
    items: [
      { label: 'Purchase' },
      { label: 'Goods Order', path: '/purchase' },
      { label: 'Approvals', path: '/approval' },
    ],
  },
  {
    prefix: '/orders',
    items: [
      { label: 'Purchase' },
      { label: 'Goods Order', path: '/purchase' },
      { label: 'Purchase Orders', path: '/orders' },
    ],
  },
  {
    prefix: '/contracts',
    items: [
      { label: 'Contract and Delivery' },
      { label: 'Contracts', path: '/contracts' },
    ],
  },
  {
    prefix: '/clm',
    items: [
      { label: 'Contract and Delivery' },
      { label: 'Contract Lifecycle', path: '/clm' },
    ],
  },
  {
    prefix: '/delivery',
    items: [
      { label: 'Contract and Delivery' },
      { label: 'Delivery & GRN', path: '/delivery' },
    ],
  },
  {
    prefix: '/invoices',
    items: [{ label: 'Finance' }, { label: 'Invoices', path: '/invoices' }],
  },
  {
    prefix: '/finance',
    items: [{ label: 'Finance' }, { label: 'Finance Integration', path: '/finance' }],
  },
  {
    prefix: '/vendor-performance',
    items: [
      { label: 'Supplier' },
      { label: 'Vendor Performance', path: '/vendor-performance' },
    ],
  },
  {
    prefix: '/vendors',
    items: [{ label: 'Supplier' }, { label: 'Vendors', path: '/vendors' }],
  },
  {
    prefix: '/catalog-approval',
    items: [
      { label: 'Supplier' },
      { label: 'Catalog Approval', path: '/catalog-approval' },
    ],
  },
  {
    prefix: '/reports',
    items: [
      { label: 'Reporting and Governance' },
      { label: 'Reports', path: '/reports' },
    ],
  },
  {
    prefix: '/control-tower',
    items: [
      { label: 'Reporting and Governance' },
      { label: 'Spend Control Tower', path: '/control-tower' },
    ],
  },
  {
    prefix: '/audit',
    items: [
      { label: 'Reporting and Governance' },
      { label: 'Audit Log', path: '/audit' },
    ],
  },
  {
    prefix: '/automation',
    items: [{ label: 'Administration' }, { label: 'Workflow Automation', path: '/automation' }],
  },
  {
    prefix: '/data-platform',
    items: [{ label: 'Administration' }, { label: 'Data Platform', path: '/data-platform' }],
  },
  {
    prefix: '/master/materials',
    items: [{ label: 'Administration' }, { label: 'Master Materials', path: '/master/materials' }],
  },
  {
    prefix: '/integrations',
    items: [{ label: 'Administration' }, { label: 'Integrations', path: '/integrations' }],
  },
  {
    prefix: '/platform',
    items: [
      { label: 'Administration' },
      { label: 'Enterprise Hardening', path: '/platform' },
    ],
  },
  {
    prefix: '/users',
    items: [{ label: 'Administration' }, { label: 'Users', path: '/users' }],
  },
  {
    prefix: '/roles',
    items: [{ label: 'Administration' }, { label: 'Roles', path: '/roles' }],
  },
].sort((left, right) => right.prefix.length - left.prefix.length);

/** Map route segments to human-readable labels */
const ROUTE_LABELS: Record<string, string> = {
  dashboard: 'Dashboard',
  users: 'Users',
  roles: 'Roles',
  projects: 'Projects',
  vendors: 'Vendors',
  'procurement-plan': 'Procurement Plans',
  intake: 'Guided Intake',
  'purchase-requests': 'Purchase Requests',
  rfq: 'RFQ',
  bids: 'Bids',
  evaluation: 'Evaluation',
  approval: 'Approvals',
  orders: 'Purchase Orders',
  contracts: 'Contracts',
  delivery: 'Delivery',
  invoices: 'Invoices',
  'vendor-performance': 'Vendor Performance',
  reports: 'Reports',
  audit: 'Audit Log',
  notifications: 'Notifications',
  catalog: 'Catalog',
  'catalog-approval': 'Catalog Approval',
  master: 'Master Data',
  materials: 'Materials',
  settings: 'Settings',
  'vendor-portal': 'Vendor Portal',
  profile: 'Profile & Compliance',
  register: 'Register',
  create: 'Create',
  edit: 'Edit',
};

function getLabel(segment: string): string {
  return ROUTE_LABELS[segment] ?? segment.replace(/-/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase());
}

function isUuid(segment: string): boolean {
  return /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(segment);
}

function findRouteBreadcrumb(pathname: string): BreadcrumbRoute | undefined {
  return ROUTE_BREADCRUMBS.find(
    (route) => pathname === route.prefix || pathname.startsWith(`${route.prefix}/`),
  );
}

/**
 * Breadcrumb navigation component.
 * Generates module-aware breadcrumbs from the current URL path.
 */
export function Breadcrumbs() {
  const location = useLocation();

  const breadcrumbs = useMemo((): BreadcrumbItem[] => {
    if (location.pathname === '/') {
      return [];
    }

    const route = findRouteBreadcrumb(location.pathname);
    if (route) {
      const remainder = location.pathname
        .slice(route.prefix.length)
        .replace(/^\/+/, '');
      const extraItems = remainder
        .split('/')
        .filter(Boolean)
        .map((segment, index, segments): BreadcrumbItem => {
          const path = `${route.prefix}/${segments.slice(0, index + 1).join('/')}`;

          return {
            label: isUuid(segment) ? 'Detail' : getLabel(segment),
            path,
          };
        });

      return [...route.items, ...extraItems];
    }

    const segments = location.pathname.split('/').filter(Boolean);
    const items: BreadcrumbItem[] = [];

    let currentPath = '';
    for (const segment of segments) {
      currentPath += `/${segment}`;
      items.push({
        label: isUuid(segment) ? 'Detail' : getLabel(segment),
        path: currentPath,
      });
    }

    return items;
  }, [location.pathname]);

  if (breadcrumbs.length === 0) {
    return null;
  }

  return (
    <nav aria-label="Breadcrumb" className="mb-4">
      <ol className="flex items-center gap-1 text-sm text-gray-600">
        <li>
          <Link to="/" className="hover:text-primary-600 transition-colors">
            Home
          </Link>
        </li>
        {breadcrumbs.map((item, index) => {
          const isLast = index === breadcrumbs.length - 1;
          const key = `${item.path ?? item.label}-${index}`;

          return (
            <li key={key} className="flex items-center gap-1">
              <svg className="h-4 w-4 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 5l7 7-7 7" />
              </svg>
              {isLast ? (
                <span className="font-medium text-gray-900" aria-current="page">
                  {item.label}
                </span>
              ) : !item.path ? (
                <span>{item.label}</span>
              ) : (
                <Link to={item.path} className="hover:text-primary-600 transition-colors">
                  {item.label}
                </Link>
              )}
            </li>
          );
        })}
      </ol>
    </nav>
  );
}
