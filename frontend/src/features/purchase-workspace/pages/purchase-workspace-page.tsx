import { Link } from 'react-router-dom';
import {
  Badge,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui';
import {
  DocumentSection,
  EmptyState,
  KpiCard,
  KpiGrid,
  PageHeader,
  WorkflowStageBar,
} from '@/components/shared/operational-layout';
import {
  formatLocaleDate,
  getDocumentStatusLabel,
  getDocumentStatusVariant,
} from '@/lib/utils';
import { usePurchaseRequests } from '@/features/purchase-requests/hooks/use-purchase-requests';
import { useRfqs } from '@/features/rfq/hooks/use-rfq';
import { usePurchaseOrders } from '@/features/orders/hooks/use-purchase-orders';
import {
  useExecutiveDashboard,
  useOperationalDashboard,
} from '@/features/reports/hooks/use-dashboards';
import type { PurchaseRequest } from '@/features/purchase-requests/types';
import type { Rfq, RfqStatus } from '@/features/rfq/types';
import type { PurchaseOrder, POStatus } from '@/features/orders/types';

type BadgeVariant = 'default' | 'success' | 'warning' | 'danger' | 'info';

interface WorkbenchItem {
  title: string;
  description: string;
  path: string;
  count: number | string;
  helper: string;
  tone: BadgeVariant;
}

interface RecentDocument {
  id: string;
  type: 'PR' | 'RFQ' | 'PO';
  number: string;
  title: string;
  status: string;
  createdAt: string;
  path: string;
  value?: number | undefined;
  variant: BadgeVariant;
}

const rfqStatusVariant: Record<RfqStatus, BadgeVariant> = {
  draft: 'default',
  published: 'info',
  clarification: 'info',
  closed: 'warning',
  evaluation: 'warning',
  awarded: 'success',
  cancelled: 'danger',
};

const poStatusVariant: Record<POStatus, BadgeVariant> = {
  draft: 'default',
  issued: 'info',
  acknowledged: 'success',
  partially_delivered: 'warning',
  fully_delivered: 'success',
  closed: 'default',
  cancelled: 'danger',
};

const purchaseFlowStages = [
  { label: 'Purchase Request', value: 'pr' },
  { label: 'Request Approval', value: 'approval' },
  { label: 'RFQ / Tender', value: 'rfq' },
  { label: 'RFQ Comparison', value: 'comparison' },
  { label: 'Purchase Order', value: 'po' },
  { label: 'Purchase Analysis', value: 'analysis' },
];

function formatCurrency(value: number): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(value);
}

function countByStatus<T extends string>(items: Array<{ status: T }>): Record<T, number> {
  return items.reduce<Record<T, number>>(
    (counts, item) => ({
      ...counts,
      [item.status]: (counts[item.status] ?? 0) + 1,
    }),
    {} as Record<T, number>,
  );
}

function mapRecentPurchaseRequest(pr: PurchaseRequest): RecentDocument {
  return {
    id: pr.id,
    type: 'PR',
    number: pr.prNumber,
    title: pr.title,
    status: getDocumentStatusLabel(pr.status),
    createdAt: pr.createdAt,
    path: `/purchase-requests/${pr.id}`,
    value: pr.estimatedValue,
    variant: getDocumentStatusVariant(pr.status),
  };
}

function mapRecentRfq(rfq: Rfq): RecentDocument {
  return {
    id: rfq.id,
    type: 'RFQ',
    number: rfq.rfqNumber,
    title: rfq.title,
    status: rfq.status,
    createdAt: rfq.createdAt,
    path: `/rfq/${rfq.id}`,
    variant: rfqStatusVariant[rfq.status],
  };
}

function mapRecentPurchaseOrder(po: PurchaseOrder): RecentDocument {
  return {
    id: po.id,
    type: 'PO',
    number: po.poNumber,
    title: po.vendorName ?? po.awardReference ?? 'Purchase Order',
    status: po.status,
    createdAt: po.createdAt,
    path: `/orders/${po.id}`,
    value: po.grandTotal,
    variant: poStatusVariant[po.status],
  };
}

function ActionLink({
  to,
  children,
  variant = 'outline',
}: {
  to: string;
  children: string;
  variant?: 'primary' | 'outline';
}) {
  const className =
    variant === 'primary'
      ? 'inline-flex items-center justify-center rounded-md bg-primary-600 px-4 py-2 text-sm font-medium text-white transition hover:bg-primary-700'
      : 'inline-flex items-center justify-center rounded-md border border-secondary-300 px-4 py-2 text-sm font-medium text-secondary-700 transition hover:bg-secondary-50';

  return (
    <Link to={to} className={className}>
      {children}
    </Link>
  );
}

export function PurchaseWorkspacePage() {
  const purchaseRequestsQuery = usePurchaseRequests({ page: 1, pageSize: 20 });
  const rfqsQuery = useRfqs({ page: 1, pageSize: 20 });
  const purchaseOrdersQuery = usePurchaseOrders({ page: 1, pageSize: 20 });
  const operationalQuery = useOperationalDashboard();
  const executiveQuery = useExecutiveDashboard();

  const purchaseRequests = purchaseRequestsQuery.data?.data ?? [];
  const rfqs = rfqsQuery.data?.data ?? [];
  const purchaseOrders = purchaseOrdersQuery.data?.data ?? [];
  const operational = operationalQuery.data;
  const executive = executiveQuery.data;

  const prCounts = countByStatus(purchaseRequests);
  const rfqCounts = countByStatus(rfqs);
  const poCounts = countByStatus(purchaseOrders);
  const pendingPrCount = (prCounts.submitted ?? 0) + (prCounts.partially_approved ?? 0);
  const pagePrValue = purchaseRequests.reduce((sum, pr) => sum + pr.estimatedValue, 0);
  const pagePoValue = purchaseOrders.reduce((sum, po) => sum + po.grandTotal, 0);
  const vendorResponseRate = operational?.vendor_response_rate ?? 0;

  const workbenchItems: WorkbenchItem[] = [
    {
      title: 'Purchase Requests',
      description: 'Create PR header, add product lines, and request approval.',
      path: '/purchase-requests',
      count: purchaseRequests.length,
      helper: `${pendingPrCount} pending approval`,
      tone: 'info',
    },
    {
      title: 'RFQ & Tenders',
      description: 'Create RFQ, choose suppliers, publish to the vendor portal.',
      path: '/rfq',
      count: rfqs.length,
      helper: `${rfqCounts.published ?? 0} published`,
      tone: 'info',
    },
    {
      title: 'RFQ Comparison',
      description: 'Compare vendor offers, normalize price, and prepare award.',
      path: '/evaluation',
      count: rfqCounts.evaluation ?? 0,
      helper: 'Evaluation workspace',
      tone: 'warning',
    },
    {
      title: 'Purchase Orders',
      description: 'Issue awarded purchase orders and monitor vendor acknowledgement.',
      path: '/orders',
      count: purchaseOrders.length,
      helper: `${poCounts.issued ?? 0} issued`,
      tone: 'success',
    },
    {
      title: 'Purchase Analysis',
      description: 'Review procurement value, vendor concentration, and export reports.',
      path: '/reports',
      count: executive?.top_vendors.length ?? 0,
      helper: 'Top vendor rows',
      tone: 'default',
    },
  ];

  const recentDocuments = [
    ...purchaseRequests.map(mapRecentPurchaseRequest),
    ...rfqs.map(mapRecentRfq),
    ...purchaseOrders.map(mapRecentPurchaseOrder),
  ]
    .sort((left, right) => new Date(right.createdAt).getTime() - new Date(left.createdAt).getTime())
    .slice(0, 8);

  return (
    <div className="space-y-6">
      <PageHeader
        eyebrow="Purchase / Goods Order"
        title="Purchase Workspace"
        description="A single workbench for PR creation, RFQ publishing, quotation comparison, purchase order issuance, and purchase analysis."
        actions={
          <>
            <ActionLink to="/purchase-requests" variant="primary">
              Create PR
            </ActionLink>
            <ActionLink to="/rfq/create">New RFQ</ActionLink>
          </>
        }
      />

      <WorkflowStageBar current="pr" stages={purchaseFlowStages} />

      <KpiGrid columns="five">
        <KpiCard
          label="Pending PR"
          value={operational?.pr_pending_count ?? pendingPrCount}
          helper="Submitted or partially approved"
          tone="info"
        />
        <KpiCard
          label="Active RFQ"
          value={operational?.rfq_active_count ?? rfqCounts.published ?? 0}
          helper="Published or clarification"
          tone="info"
        />
        <KpiCard
          label="Vendor Response"
          value={`${Math.round(vendorResponseRate)}%`}
          helper="Operational dashboard"
          tone={vendorResponseRate >= 70 ? 'success' : 'warning'}
        />
        <KpiCard
          label="PR Page Value"
          value={formatCurrency(pagePrValue)}
          helper="Visible request estimate"
          tone="default"
        />
        <KpiCard
          label="PO Page Value"
          value={formatCurrency(pagePoValue)}
          helper="Visible order total"
          tone="success"
        />
      </KpiGrid>

      <DocumentSection
        title="Goods Order Workbench"
        description="Menu PR, RFQ, Comparison, PO, and Purchase Analysis are combined here to match the reference workflow."
      >
        <div className="grid grid-cols-1 gap-3 lg:grid-cols-5">
          {workbenchItems.map((item) => (
            <Link
              key={item.path}
              to={item.path}
              className="rounded-md border border-secondary-200 bg-white p-4 shadow-sm transition hover:border-primary-300 hover:shadow-md"
            >
              <div className="flex items-start justify-between gap-3">
                <div className="min-w-0">
                  <h3 className="text-sm font-semibold text-secondary-950">{item.title}</h3>
                  <p className="mt-2 min-h-12 text-xs leading-5 text-secondary-600">
                    {item.description}
                  </p>
                </div>
                <Badge variant={item.tone}>{item.count}</Badge>
              </div>
              <p className="mt-4 border-t border-secondary-100 pt-3 text-xs font-medium text-secondary-500">
                {item.helper}
              </p>
            </Link>
          ))}
        </div>
      </DocumentSection>

      <div className="grid grid-cols-1 gap-5 xl:grid-cols-[minmax(0,1.4fr)_minmax(22rem,0.8fr)]">
        <DocumentSection
          title="Recent Purchase Documents"
          description="Latest PR, RFQ, and PO documents from the live backend."
        >
          {recentDocuments.length === 0 ? (
            <EmptyState
              title="No purchase documents found"
              description="Create a PR to start the Goods Order workflow."
              action={<ActionLink to="/purchase-requests">Create PR</ActionLink>}
            />
          ) : (
            <div className="overflow-hidden rounded-md border border-secondary-200">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Type</TableHead>
                    <TableHead>Document</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead className="text-right">Value</TableHead>
                    <TableHead>Created</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {recentDocuments.map((document) => (
                    <TableRow key={`${document.type}-${document.id}`}>
                      <TableCell>
                        <Badge variant="default">{document.type}</Badge>
                      </TableCell>
                      <TableCell>
                        <Link
                          to={document.path}
                          className="font-medium text-secondary-950 hover:text-primary-700"
                        >
                          <span className="font-mono text-xs">{document.number}</span>
                          <span className="block max-w-[22rem] truncate text-sm">
                            {document.title}
                          </span>
                        </Link>
                      </TableCell>
                      <TableCell>
                        <Badge variant={document.variant}>{document.status}</Badge>
                      </TableCell>
                      <TableCell className="text-right text-sm">
                        {document.value === undefined ? '-' : formatCurrency(document.value)}
                      </TableCell>
                      <TableCell className="text-sm text-secondary-600">
                        {formatLocaleDate(document.createdAt)}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </div>
          )}
        </DocumentSection>

        <DocumentSection
          title="Purchase Analysis Snapshot"
          description="Spend and supplier indicators from the executive report API."
        >
          <div className="space-y-4">
            <div className="grid grid-cols-2 gap-3">
              <div className="rounded-md border border-secondary-200 bg-secondary-50 p-3">
                <p className="text-xs font-medium text-secondary-500">Cycle Time</p>
                <p className="mt-1 text-xl font-semibold text-secondary-950">
                  {Math.round(executive?.procurement_cycle_time_days ?? 0)} days
                </p>
              </div>
              <div className="rounded-md border border-secondary-200 bg-secondary-50 p-3">
                <p className="text-xs font-medium text-secondary-500">Cost Savings</p>
                <p className="mt-1 text-xl font-semibold text-secondary-950">
                  {formatCurrency(executive?.cost_savings ?? 0)}
                </p>
              </div>
            </div>

            <div>
              <div className="mb-2 flex items-center justify-between text-xs font-medium text-secondary-500">
                <span>Top Vendors</span>
                <Link to="/reports" className="text-primary-700 hover:text-primary-800">
                  Open report
                </Link>
              </div>
              <div className="space-y-2">
                {(executive?.top_vendors ?? []).slice(0, 5).map((vendor, index) => {
                  const maxSpend = Math.max(
                    ...(executive?.top_vendors ?? []).map((item) => item.awarded_value),
                    1,
                  );
                  const width = Math.max(8, Math.round((vendor.awarded_value / maxSpend) * 100));

                  return (
                    <div key={`${vendor.vendor_id}-${index}`}>
                      <div className="flex items-center justify-between gap-3 text-xs">
                        <span className="truncate font-medium text-secondary-800">
                          {vendor.vendor_name}
                        </span>
                        <span className="text-secondary-500">
                          {formatCurrency(vendor.awarded_value)}
                        </span>
                      </div>
                      <div className="mt-1 h-2 rounded-full bg-secondary-100">
                        <div
                          className="h-2 rounded-full bg-primary-600"
                          style={{ width: `${width}%` }}
                        />
                      </div>
                    </div>
                  );
                })}
                {(executive?.top_vendors ?? []).length === 0 && (
                  <p className="rounded-md border border-dashed border-secondary-300 bg-secondary-50 p-4 text-sm text-secondary-500">
                    No vendor spend rows are available yet.
                  </p>
                )}
              </div>
            </div>
          </div>
        </DocumentSection>
      </div>
    </div>
  );
}
