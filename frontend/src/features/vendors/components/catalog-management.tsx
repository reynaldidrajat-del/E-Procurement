import { useState, useRef } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Select, Badge, Card, CardContent, CardHeader, CardTitle } from '@/components/ui';
import {
  catalogMaterialSchema,
  catalogServiceSchema,
  type CatalogMaterialFormValues,
  type CatalogServiceFormValues,
  BULK_UPLOAD_MAX_SIZE_BYTES,
  BULK_UPLOAD_MAX_ROWS,
  BULK_UPLOAD_ACCEPTED_TYPES,
} from '../schemas/vendor-schema';
import {
  useVendorMaterials,
  useCreateMaterial,
  useBulkUploadMaterials,
  useDeleteMaterial,
  useVendorServices,
  useCreateService,
  useDeleteService,
} from '../hooks/use-vendor-catalog';
import type { BulkUploadResult } from '../types';

const MATERIAL_CATEGORY_OPTIONS = [
  { value: 'structural', label: 'Structural' },
  { value: 'architectural', label: 'Architectural' },
  { value: 'mep', label: 'MEP (Mechanical, Electrical, Plumbing)' },
  { value: 'finishing', label: 'Finishing' },
  { value: 'landscaping', label: 'Landscaping' },
  { value: 'safety', label: 'Safety Equipment' },
  { value: 'tools', label: 'Tools & Equipment' },
  { value: 'other', label: 'Other' },
];

const SERVICE_CATEGORY_OPTIONS = [
  { value: 'construction', label: 'Construction' },
  { value: 'consulting', label: 'Consulting' },
  { value: 'maintenance', label: 'Maintenance' },
  { value: 'installation', label: 'Installation' },
  { value: 'testing', label: 'Testing & Inspection' },
  { value: 'logistics', label: 'Logistics' },
  { value: 'other', label: 'Other' },
];

interface CatalogManagementProps {
  vendorId: string;
}

export function CatalogManagement({ vendorId }: CatalogManagementProps) {
  const [activeTab, setActiveTab] = useState<'materials' | 'services'>('materials');

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h3 className="text-lg font-medium text-secondary-900">Catalog Management</h3>
      </div>

      <div className="border-b border-secondary-200">
        <nav className="-mb-px flex gap-4" aria-label="Catalog tabs">
          <button
            type="button"
            onClick={() => setActiveTab('materials')}
            className={`border-b-2 px-1 py-2 text-sm font-medium ${
              activeTab === 'materials'
                ? 'border-primary-500 text-primary-600'
                : 'border-transparent text-secondary-500 hover:border-secondary-300 hover:text-secondary-700'
            }`}
          >
            Materials
          </button>
          <button
            type="button"
            onClick={() => setActiveTab('services')}
            className={`border-b-2 px-1 py-2 text-sm font-medium ${
              activeTab === 'services'
                ? 'border-primary-500 text-primary-600'
                : 'border-transparent text-secondary-500 hover:border-secondary-300 hover:text-secondary-700'
            }`}
          >
            Services
          </button>
        </nav>
      </div>

      {activeTab === 'materials' && <MaterialsTab vendorId={vendorId} />}
      {activeTab === 'services' && <ServicesTab vendorId={vendorId} />}
    </div>
  );
}

function MaterialsTab({ vendorId }: { vendorId: string }) {
  const { data: materialsData, isLoading } = useVendorMaterials(vendorId);
  const { mutate: createMaterial, isPending: isCreating } = useCreateMaterial(vendorId);
  const { mutate: bulkUpload, isPending: isBulkUploading } = useBulkUploadMaterials(vendorId);
  const { mutate: deleteMaterial } = useDeleteMaterial(vendorId);

  const [showForm, setShowForm] = useState(false);
  const [showBulkUpload, setShowBulkUpload] = useState(false);
  const [bulkFile, setBulkFile] = useState<File | null>(null);
  const [bulkError, setBulkError] = useState<string | null>(null);
  const [bulkResult, setBulkResult] = useState<BulkUploadResult | null>(null);
  const bulkFileRef = useRef<HTMLInputElement>(null);

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<CatalogMaterialFormValues>({
    resolver: zodResolver(catalogMaterialSchema),
    defaultValues: {
      category: '',
      subcategory: '',
      name: '',
      brand: '',
      specification: '',
      unit: '',
      currency: 'IDR',
    },
  });

  const onSubmit = (data: CatalogMaterialFormValues) => {
    createMaterial(
      {
        category: data.category,
        subcategory: data.subcategory || undefined,
        name: data.name,
        brand: data.brand || undefined,
        specification: data.specification || undefined,
        unit: data.unit || undefined,
        indicativePrice: data.indicativePrice,
        currency: data.currency || undefined,
        priceValidityDays: data.priceValidityDays,
      },
      {
        onSuccess: () => {
          setShowForm(false);
          reset();
        },
      },
    );
  };

  const handleBulkFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    setBulkError(null);
    setBulkResult(null);

    if (!file) {
      setBulkFile(null);
      return;
    }

    if (file.size > BULK_UPLOAD_MAX_SIZE_BYTES) {
      setBulkError(`File size exceeds 5MB limit.`);
      setBulkFile(null);
      return;
    }

    if (!BULK_UPLOAD_ACCEPTED_TYPES.includes(file.type)) {
      setBulkError('Invalid file type. Only CSV and Excel files are accepted.');
      setBulkFile(null);
      return;
    }

    setBulkFile(file);
  };

  const handleBulkUpload = () => {
    if (!bulkFile) {
      setBulkError('Please select a file.');
      return;
    }

    bulkUpload(bulkFile, {
      onSuccess: (result) => {
        setBulkResult(result);
        setBulkFile(null);
        if (bulkFileRef.current) {
          bulkFileRef.current.value = '';
        }
      },
      onError: (err) => {
        setBulkError(err instanceof Error ? err.message : 'Bulk upload failed.');
      },
    });
  };

  const handleDelete = (materialId: string) => {
    if (window.confirm('Are you sure you want to remove this material?')) {
      deleteMaterial(materialId);
    }
  };

  const getStatusBadgeVariant = (status: string) => {
    switch (status) {
      case 'approved': return 'success' as const;
      case 'rejected': return 'danger' as const;
      case 'submitted': return 'info' as const;
      default: return 'default' as const;
    }
  };

  if (isLoading) {
    return <div className="animate-pulse rounded-md bg-secondary-100 p-4 h-32" />;
  }

  const materials = materialsData?.data ?? [];

  return (
    <div className="space-y-4">
      <div className="flex gap-2">
        <Button size="sm" variant="outline" onClick={() => { setShowForm(true); setShowBulkUpload(false); }}>
          Add Material
        </Button>
        <Button size="sm" variant="outline" onClick={() => { setShowBulkUpload(true); setShowForm(false); }}>
          Bulk Upload
        </Button>
      </div>

      {showBulkUpload && (
        <Card>
          <CardHeader>
            <CardTitle>Bulk Upload Materials</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              <p className="text-sm text-secondary-500">
                Upload a CSV or Excel file with up to {BULK_UPLOAD_MAX_ROWS} rows (max 5MB).
              </p>
              <input
                ref={bulkFileRef}
                type="file"
                accept=".csv,.xls,.xlsx"
                onChange={handleBulkFileChange}
                className="block w-full text-sm text-secondary-500 file:mr-4 file:rounded-md file:border-0 file:bg-primary-50 file:px-4 file:py-2 file:text-sm file:font-medium file:text-primary-700 hover:file:bg-primary-100"
              />
              {bulkError && <p className="text-sm text-red-600">{bulkError}</p>}
              {bulkResult && (
                <div className="rounded-md bg-green-50 p-3 text-sm">
                  <p className="font-medium text-green-800">
                    Upload complete: {bulkResult.successCount}/{bulkResult.totalRows} rows imported.
                  </p>
                  {bulkResult.errors && bulkResult.errors.length > 0 && (
                    <ul className="mt-2 list-disc pl-4 text-red-700">
                      {bulkResult.errors.slice(0, 5).map((err, i) => (
                        <li key={i}>Row {err.row}: {err.field} - {err.message}</li>
                      ))}
                      {bulkResult.errors.length > 5 && (
                        <li>...and {bulkResult.errors.length - 5} more errors</li>
                      )}
                    </ul>
                  )}
                </div>
              )}
              <div className="flex gap-2">
                <Button size="sm" onClick={handleBulkUpload} isLoading={isBulkUploading} disabled={!bulkFile}>
                  Upload
                </Button>
                <Button size="sm" variant="ghost" onClick={() => { setShowBulkUpload(false); setBulkResult(null); }}>
                  Cancel
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>
      )}

      {showForm && (
        <Card>
          <CardHeader>
            <CardTitle>Add Material</CardTitle>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
              <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                <Select
                  label="Category *"
                  options={MATERIAL_CATEGORY_OPTIONS}
                  placeholder="Select category"
                  error={errors.category?.message}
                  {...register('category')}
                />
                <Input
                  label="Subcategory"
                  placeholder="e.g. Reinforcement"
                  error={errors.subcategory?.message}
                  {...register('subcategory')}
                />
                <Input
                  label="Material Name *"
                  placeholder="e.g. Deformed Steel Bar"
                  error={errors.name?.message}
                  {...register('name')}
                />
                <Input
                  label="Brand"
                  placeholder="e.g. Krakatau Steel"
                  error={errors.brand?.message}
                  {...register('brand')}
                />
                <Input
                  label="Unit"
                  placeholder="e.g. kg, m, pcs"
                  error={errors.unit?.message}
                  {...register('unit')}
                />
                <Input
                  label="Indicative Price"
                  type="number"
                  placeholder="0"
                  error={errors.indicativePrice?.message}
                  {...register('indicativePrice', { valueAsNumber: true })}
                />
                <Input
                  label="Currency"
                  placeholder="IDR"
                  error={errors.currency?.message}
                  {...register('currency')}
                />
                <Input
                  label="Price Validity (days)"
                  type="number"
                  placeholder="30"
                  error={errors.priceValidityDays?.message}
                  {...register('priceValidityDays', { valueAsNumber: true })}
                />
              </div>
              <div>
                <label htmlFor="specification" className="mb-1 block text-sm font-medium text-secondary-700">
                  Specification
                </label>
                <textarea
                  id="specification"
                  rows={3}
                  className="block w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm placeholder:text-secondary-400 focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500"
                  placeholder="Technical specifications..."
                  {...register('specification')}
                />
                {errors.specification && (
                  <p className="mt-1 text-sm text-red-600">{errors.specification.message}</p>
                )}
              </div>
              <div className="flex gap-2">
                <Button type="submit" size="sm" isLoading={isCreating}>
                  Add Material
                </Button>
                <Button type="button" size="sm" variant="ghost" onClick={() => setShowForm(false)}>
                  Cancel
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      )}

      {materials.length > 0 && (
        <div className="space-y-2">
          {materials.map((material) => (
            <div
              key={material.id}
              className="flex items-center justify-between rounded-md border border-secondary-200 p-3"
            >
              <div className="flex-1">
                <div className="flex items-center gap-2">
                  <span className="font-medium text-secondary-900">{material.name}</span>
                  <Badge variant={getStatusBadgeVariant(material.status)}>
                    {material.status}
                  </Badge>
                </div>
                <div className="mt-1 text-sm text-secondary-500">
                  <span>{material.category}</span>
                  {material.brand && <span className="ml-3">{material.brand}</span>}
                  {material.unit && <span className="ml-3">{material.unit}</span>}
                  {material.indicativePrice != null && (
                    <span className="ml-3">
                      {material.currency ?? 'IDR'} {material.indicativePrice.toLocaleString()}
                    </span>
                  )}
                </div>
                {material.rejectionReason && (
                  <p className="mt-1 text-sm text-red-600">Rejection: {material.rejectionReason}</p>
                )}
              </div>
              <Button size="sm" variant="ghost" onClick={() => handleDelete(material.id)}>
                Remove
              </Button>
            </div>
          ))}
        </div>
      )}

      {materials.length === 0 && !showForm && !showBulkUpload && (
        <div className="rounded-md border border-dashed border-secondary-300 p-6 text-center">
          <p className="text-sm text-secondary-500">No materials in catalog. Add materials individually or via bulk upload.</p>
        </div>
      )}
    </div>
  );
}

function ServicesTab({ vendorId }: { vendorId: string }) {
  const { data: servicesData, isLoading } = useVendorServices(vendorId);
  const { mutate: createService, isPending: isCreating } = useCreateService(vendorId);
  const { mutate: deleteService } = useDeleteService(vendorId);

  const [showForm, setShowForm] = useState(false);

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<CatalogServiceFormValues>({
    resolver: zodResolver(catalogServiceSchema),
    defaultValues: {
      category: '',
      serviceName: '',
      scopeDescription: '',
      certifications: '',
      serviceCoverageArea: '',
    },
  });

  const onSubmit = (data: CatalogServiceFormValues) => {
    createService(
      {
        category: data.category,
        serviceName: data.serviceName,
        scopeDescription: data.scopeDescription || undefined,
        experienceYears: data.experienceYears,
        manpowerCapacity: data.manpowerCapacity,
        serviceCoverageArea: data.serviceCoverageArea || undefined,
        certifications: data.certifications || undefined,
      },
      {
        onSuccess: () => {
          setShowForm(false);
          reset();
        },
      },
    );
  };

  const handleDelete = (serviceId: string) => {
    if (window.confirm('Are you sure you want to remove this service?')) {
      deleteService(serviceId);
    }
  };

  const getStatusBadgeVariant = (status: string) => {
    switch (status) {
      case 'approved': return 'success' as const;
      case 'rejected': return 'danger' as const;
      case 'submitted': return 'info' as const;
      default: return 'default' as const;
    }
  };

  if (isLoading) {
    return <div className="animate-pulse rounded-md bg-secondary-100 p-4 h-32" />;
  }

  const services = servicesData?.data ?? [];

  return (
    <div className="space-y-4">
      <Button size="sm" variant="outline" onClick={() => setShowForm(true)}>
        Add Service
      </Button>

      {showForm && (
        <Card>
          <CardHeader>
            <CardTitle>Add Service</CardTitle>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
              <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                <Select
                  label="Category *"
                  options={SERVICE_CATEGORY_OPTIONS}
                  placeholder="Select category"
                  error={errors.category?.message}
                  {...register('category')}
                />
                <Input
                  label="Service Name *"
                  placeholder="e.g. Structural Steel Installation"
                  error={errors.serviceName?.message}
                  {...register('serviceName')}
                />
                <Input
                  label="Experience (years)"
                  type="number"
                  placeholder="0"
                  error={errors.experienceYears?.message}
                  {...register('experienceYears', { valueAsNumber: true })}
                />
                <Input
                  label="Manpower Capacity"
                  type="number"
                  placeholder="Number of workers"
                  error={errors.manpowerCapacity?.message}
                  {...register('manpowerCapacity', { valueAsNumber: true })}
                />
                <Input
                  label="Service Coverage Area"
                  placeholder="e.g. Jabodetabek"
                  error={errors.serviceCoverageArea?.message}
                  {...register('serviceCoverageArea')}
                />
                <Input
                  label="Certifications"
                  placeholder="e.g. ISO 9001, OHSAS 18001"
                  error={errors.certifications?.message}
                  {...register('certifications')}
                />
              </div>
              <div>
                <label htmlFor="scopeDescription" className="mb-1 block text-sm font-medium text-secondary-700">
                  Scope Description
                </label>
                <textarea
                  id="scopeDescription"
                  rows={3}
                  className="block w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm placeholder:text-secondary-400 focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500"
                  placeholder="Describe the scope of services..."
                  {...register('scopeDescription')}
                />
                {errors.scopeDescription && (
                  <p className="mt-1 text-sm text-red-600">{errors.scopeDescription.message}</p>
                )}
              </div>
              <div className="flex gap-2">
                <Button type="submit" size="sm" isLoading={isCreating}>
                  Add Service
                </Button>
                <Button type="button" size="sm" variant="ghost" onClick={() => setShowForm(false)}>
                  Cancel
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      )}

      {services.length > 0 && (
        <div className="space-y-2">
          {services.map((service) => (
            <div
              key={service.id}
              className="flex items-center justify-between rounded-md border border-secondary-200 p-3"
            >
              <div className="flex-1">
                <div className="flex items-center gap-2">
                  <span className="font-medium text-secondary-900">{service.serviceName}</span>
                  <Badge variant={getStatusBadgeVariant(service.status)}>
                    {service.status}
                  </Badge>
                </div>
                <div className="mt-1 text-sm text-secondary-500">
                  <span>{service.category}</span>
                  {service.experienceYears != null && <span className="ml-3">{service.experienceYears} yrs exp.</span>}
                  {service.manpowerCapacity != null && <span className="ml-3">{service.manpowerCapacity} workers</span>}
                  {service.serviceCoverageArea && <span className="ml-3">{service.serviceCoverageArea}</span>}
                </div>
                {service.rejectionReason && (
                  <p className="mt-1 text-sm text-red-600">Rejection: {service.rejectionReason}</p>
                )}
              </div>
              <Button size="sm" variant="ghost" onClick={() => handleDelete(service.id)}>
                Remove
              </Button>
            </div>
          ))}
        </div>
      )}

      {services.length === 0 && !showForm && (
        <div className="rounded-md border border-dashed border-secondary-300 p-6 text-center">
          <p className="text-sm text-secondary-500">No services in catalog. Add your service offerings.</p>
        </div>
      )}
    </div>
  );
}
