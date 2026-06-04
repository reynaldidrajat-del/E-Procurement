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
          label="Inactive"
          value={stats?.inactive ?? 0}
          helper="Retired or temporarily blocked"
          tone="warning"
        />
        <KpiCard
          label="Categories"
          value={stats?.categories.length ?? 0}
          helper="Master category coverage"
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
                        <Button
                          size="sm"
                          variant="outline"
                          onClick={() => setEditingMaterial(material)}
                        >
                          Edit
                        </Button>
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
    </div>
  );
}
