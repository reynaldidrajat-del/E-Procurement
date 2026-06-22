import { useMemo, useState } from 'react';
import {
  Badge,
  Button,
  Input,
  Modal,
  Select,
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
  FilterBar,
  KpiCard,
  KpiGrid,
  PageHeader,
} from '@/components/shared/operational-layout';
import {
  useMasterMaterials,
  useMasterMaterialStats,
} from '../hooks/use-master-materials';
import { MasterMaterialForm } from '../components/master-material-form';
import { priceBasisOptions } from '../schemas/master-material-schema';
import type { MasterMaterial, MasterMaterialListParams } from '../types';

const criticalityVariant: Record<string, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
  low: 'default',
  normal: 'info',
  high: 'warning',
  critical: 'danger',
};

const routeLabel: Record<string, string> = {
  simple_rfq: 'Simple RFQ',
  competitive_rfq: 'Competitive RFQ',
  formal_tender: 'Formal Tender',
};

const priceBasisLabel = Object.fromEntries(
  priceBasisOptions.map((option) => [option.value, option.label]),
) as Record<string, string>;

function formatMoney(value: number | null | undefined, currency = 'IDR'): string {
  if (!Number.isFinite(value) || Number(value) <= 0) {
    return '-';
  }

  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency,
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(Number(value));
}

function formatDateTime(value: string | null | undefined): string {
  if (!value) {
    return '-';
  }

  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return '-';
  }

  return new Intl.DateTimeFormat('id-ID', {
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(date);
}

export function MasterMaterialsPage() {
  const [params, setParams] = useState<MasterMaterialListParams>({
    page: 1,
    pageSize: 25,
    search: '',
    category: '',
    active: 'active',
  });
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [editingMaterial, setEditingMaterial] = useState<MasterMaterial | undefined>(undefined);
  const [viewingMaterial, setViewingMaterial] = useState<MasterMaterial | undefined>(undefined);

  const { data, isLoading } = useMasterMaterials(params);
  const { data: stats } = useMasterMaterialStats();
  const materials = data?.data ?? [];
  const pagination = data?.pagination;

  const categoryOptions = useMemo(
    () => [
      { value: '', label: 'All categories' },
      ...(stats?.categories ?? []).map((category) => ({
        value: category.category,
        label: `${category.category} (${category.count})`,
      })),
    ],
    [stats?.categories],
  );

  const handleSearch = (value: string) => {
    setParams((current) => ({ ...current, search: value, page: 1 }));
  };

  const handleCategoryFilter = (value: string) => {
    setParams((current) => ({ ...current, category: value, page: 1 }));
  };

  const handleActiveFilter = (value: string) => {
    setParams((current) => ({
      ...current,
      active: value as MasterMaterialListParams['active'],
      page: 1,
    }));
  };

  const closeModal = () => {
    setShowCreateModal(false);
    setEditingMaterial(undefined);
  };

  return (
    <div className="space-y-5">
      <PageHeader
        eyebrow="Administration / Master Data"
        title="Master Materials"
        description="Internal property material master for PR lines, RFQ preparation, category control, and procurement planning."
        actions={
          <>
            <Button variant="outline">Export</Button>
            <Button onClick={() => setShowCreateModal(true)}>Create Material</Button>
          </>
        }
      />

      <KpiGrid columns="four">
        <KpiCard
          label="Total Materials"
          value={stats?.total ?? 0}
          helper="Property material master"
          tone="info"
        />
        <KpiCard
          label="Active"
          value={stats?.active ?? 0}
          helper="Available for procurement use"
          tone="success"
        />
        <KpiCard
          label="Priced"
          value={stats?.priced ?? 0}
          helper="Active materials with reference price"
          tone="warning"
        />
        <KpiCard
          label="Missing Price"
          value={stats?.missingPrice ?? 0}
          helper="Active materials needing price review"
          tone="default"
        />
      </KpiGrid>

      <FilterBar>
        <div className="min-w-[18rem] flex-1">
          <Input
            label="Search"
            placeholder="Search code, category, material, specification..."
            value={params.search ?? ''}
            onChange={(event) => handleSearch(event.target.value)}
          />
        </div>
        <div className="w-full lg:w-64">
          <Select
            label="Category"
            value={params.category ?? ''}
            options={categoryOptions}
            onChange={(event) => handleCategoryFilter(event.target.value)}
          />
        </div>
        <div className="w-full lg:w-48">
          <Select
            label="Status"
            value={params.active ?? ''}
            options={[
              { value: '', label: 'All statuses' },
              { value: 'active', label: 'Active' },
              { value: 'inactive', label: 'Inactive' },
            ]}
            onChange={(event) => handleActiveFilter(event.target.value)}
          />
        </div>
      </FilterBar>

      <div className="grid grid-cols-1 gap-5 xl:grid-cols-[minmax(0,1fr)_22rem]">
        <DocumentSection
          title="Material Register"
          description="Standardized material names and controls for property procurement."
        >
          {isLoading ? (
            <div className="flex justify-center py-8">
              <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
            </div>
          ) : materials.length === 0 ? (
            <EmptyState
              title="No master materials found"
              description="Create a material or adjust the filters."
              action={<Button onClick={() => setShowCreateModal(true)}>Create Material</Button>}
            />
          ) : (
            <div className="overflow-hidden rounded-md border border-secondary-200">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Code</TableHead>
                    <TableHead>Material</TableHead>
                    <TableHead>Category</TableHead>
                    <TableHead>Unit</TableHead>
                    <TableHead>Reference Price</TableHead>
                    <TableHead>Route</TableHead>
                    <TableHead>Lead Time</TableHead>
                    <TableHead>Criticality</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead className="text-right">Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {materials.map((material) => (
                    <TableRow key={material.id}>
                      <TableCell className="font-mono text-xs">{material.materialCode}</TableCell>
                      <TableCell className="min-w-[18rem]">
                        <p className="font-medium text-secondary-950">{material.materialName}</p>
                        <p className="line-clamp-2 text-xs text-secondary-500">
                          {material.specification || '-'}
                        </p>
                      </TableCell>
                      <TableCell>
                        <p className="text-sm text-secondary-900">{material.category}</p>
                        <p className="text-xs text-secondary-500">{material.subcategory || '-'}</p>
                      </TableCell>
                      <TableCell>{material.unit}</TableCell>
                      <TableCell>
                        <p className="font-medium text-secondary-900">
                          {formatMoney(material.referencePrice, material.currency)}
                        </p>
                        <p className="text-xs text-secondary-500">
                          {priceBasisLabel[material.priceBasis] ?? material.priceBasis}
                        </p>
                      </TableCell>
                      <TableCell>{routeLabel[material.defaultProcurementRoute] ?? material.defaultProcurementRoute}</TableCell>
                      <TableCell>{material.leadTimeDays} days</TableCell>
                      <TableCell>
                        <Badge variant={criticalityVariant[material.criticality] ?? 'default'}>
                          {material.criticality}
                        </Badge>
                      </TableCell>
                      <TableCell>
                        <Badge variant={material.isActive ? 'success' : 'default'}>
                          {material.isActive ? 'Active' : 'Inactive'}
                        </Badge>
                      </TableCell>
                      <TableCell className="text-right">
                        <div className="flex justify-end gap-2">
                          <Button
                            size="sm"
                            variant="ghost"
                            onClick={() => setViewingMaterial(material)}
                          >
                            View
                          </Button>
                          <Button
                            size="sm"
                            variant="outline"
                            onClick={() => setEditingMaterial(material)}
                          >
                            Edit
                          </Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </div>
          )}

          {pagination && (
            <div className="mt-3 flex items-center justify-between text-sm text-secondary-500">
              <span>
                Page {pagination.page} of {pagination.totalPages || 1}
              </span>
              <span>{pagination.totalItems} materials</span>
            </div>
          )}
        </DocumentSection>

        <DocumentSection
          title="Category Coverage"
          description="Active master material distribution by property workstream."
        >
          <div className="space-y-3">
            {(stats?.categories ?? []).slice(0, 12).map((category) => {
              const maxCount = Math.max(...(stats?.categories ?? []).map((item) => item.count), 1);
              const width = Math.max(8, Math.round((category.count / maxCount) * 100));

              return (
                <div key={category.category}>
                  <div className="flex items-center justify-between gap-3 text-xs">
                    <span className="truncate font-medium text-secondary-800">
                      {category.category}
                    </span>
                    <span className="text-secondary-500">{category.count}</span>
                  </div>
                  <div className="mt-1 h-2 rounded-full bg-secondary-100">
                    <div className="h-2 rounded-full bg-primary-600" style={{ width: `${width}%` }} />
                  </div>
                </div>
              );
            })}
            {(stats?.categories ?? []).length === 0 && (
              <p className="rounded-md border border-dashed border-secondary-300 bg-secondary-50 p-4 text-sm text-secondary-500">
                Category data will appear after master materials are loaded.
              </p>
            )}
          </div>
        </DocumentSection>
      </div>

      <Modal
        isOpen={showCreateModal || editingMaterial !== undefined}
        onClose={closeModal}
        title={editingMaterial ? 'Edit Master Material' : 'Create Master Material'}
        size="document"
      >
        <MasterMaterialForm
          material={editingMaterial}
          onSuccess={closeModal}
          onCancel={closeModal}
        />
      </Modal>

      <Modal
        isOpen={viewingMaterial !== undefined}
        onClose={() => setViewingMaterial(undefined)}
        title="Master Material Detail"
        size="lg"
      >
        {viewingMaterial && (
          <MasterMaterialDetail
            material={viewingMaterial}
            onEdit={() => {
              setEditingMaterial(viewingMaterial);
              setViewingMaterial(undefined);
            }}
          />
        )}
      </Modal>
    </div>
  );
}

interface MasterMaterialDetailProps {
  material: MasterMaterial;
  onEdit: () => void;
}

function MasterMaterialDetail({ material, onEdit }: MasterMaterialDetailProps) {
  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-start justify-between gap-3 border-b border-secondary-200 pb-4">
        <div>
          <p className="font-mono text-xs text-secondary-500">{material.materialCode}</p>
          <h3 className="mt-1 text-lg font-semibold text-secondary-950">
            {material.materialName}
          </h3>
        </div>
        <div className="flex items-center gap-2">
          <Badge variant={material.isActive ? 'success' : 'default'}>
            {material.isActive ? 'Active' : 'Inactive'}
          </Badge>
          <Badge variant={criticalityVariant[material.criticality] ?? 'default'}>
            {material.criticality}
          </Badge>
        </div>
      </div>

      <dl className="grid grid-cols-1 gap-4 text-sm md:grid-cols-2">
        <DetailItem label="Category" value={material.category} />
        <DetailItem label="Subcategory" value={material.subcategory || '-'} />
        <DetailItem label="Unit" value={material.unit} />
        <DetailItem
          label="Default Route"
          value={routeLabel[material.defaultProcurementRoute] ?? material.defaultProcurementRoute}
        />
        <DetailItem label="Lead Time" value={`${material.leadTimeDays} days`} />
        <DetailItem
          label="Reference Price"
          value={formatMoney(material.referencePrice, material.currency)}
        />
        <DetailItem
          label="Price Basis"
          value={priceBasisLabel[material.priceBasis] ?? material.priceBasis}
        />
        <DetailItem label="Price Updated" value={formatDateTime(material.priceUpdatedAt)} />
      </dl>

      <div>
        <h4 className="text-sm font-semibold text-secondary-900">Specification</h4>
        <p className="mt-1 whitespace-pre-wrap rounded-md border border-secondary-200 bg-secondary-50 p-3 text-sm text-secondary-700">
          {material.specification || '-'}
        </p>
      </div>

      <div>
        <h4 className="text-sm font-semibold text-secondary-900">Notes</h4>
        <p className="mt-1 whitespace-pre-wrap rounded-md border border-secondary-200 bg-secondary-50 p-3 text-sm text-secondary-700">
          {material.notes || '-'}
        </p>
      </div>

      <div className="flex justify-end gap-2 border-t border-secondary-200 pt-4">
        <Button variant="outline" onClick={onEdit}>
          Edit Material
        </Button>
      </div>
    </div>
  );
}

interface DetailItemProps {
  label: string;
  value: string;
}

function DetailItem({ label, value }: DetailItemProps) {
  return (
    <div>
      <dt className="text-xs font-medium uppercase text-secondary-500">{label}</dt>
      <dd className="mt-1 text-secondary-900">{value}</dd>
    </div>
  );
}
