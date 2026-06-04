import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Select } from '@/components/ui';
import { vendorProfileSchema, type VendorProfileFormValues } from '../schemas/vendor-schema';
import { useUpdateVendorProfile } from '../hooks/use-vendor-profile';
import type { Vendor } from '../types';

const ENTITY_TYPE_OPTIONS = [
  { value: 'pt', label: 'PT (Perseroan Terbatas)' },
  { value: 'cv', label: 'CV (Commanditaire Vennootschap)' },
  { value: 'firma', label: 'Firma' },
  { value: 'ud', label: 'UD (Usaha Dagang)' },
  { value: 'koperasi', label: 'Koperasi' },
  { value: 'yayasan', label: 'Yayasan' },
  { value: 'foreign', label: 'Foreign Entity' },
];

interface VendorProfileFormProps {
  vendorId: string;
  vendor: Vendor | undefined;
  onSuccess?: () => void;
}

export function VendorProfileForm({ vendorId, vendor, onSuccess }: VendorProfileFormProps) {
  const { mutate: updateProfile, isPending, error } = useUpdateVendorProfile(vendorId);

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<VendorProfileFormValues>({
    resolver: zodResolver(vendorProfileSchema),
    defaultValues: {
      vendorName: vendor?.vendorName ?? '',
      entityType: vendor?.entityType ?? '',
      nib: vendor?.nib ?? '',
      npwp: vendor?.npwp ?? '',
      registeredAddress: vendor?.registeredAddress ?? '',
      operationalAddress: vendor?.operationalAddress ?? '',
      website: vendor?.website ?? '',
      companyEmail: vendor?.companyEmail ?? '',
      companyPhone: vendor?.companyPhone ?? '',
      yearEstablished: vendor?.yearEstablished,
      employeeCount: vendor?.employeeCount,
      serviceCoverageArea: vendor?.serviceCoverageArea ?? '',
    },
  });

  const onSubmit = (data: VendorProfileFormValues) => {
    updateProfile(
      {
        vendorName: data.vendorName,
        entityType: data.entityType,
        nib: data.nib,
        npwp: data.npwp,
        registeredAddress: data.registeredAddress,
        operationalAddress: data.operationalAddress || undefined,
        website: data.website || undefined,
        companyEmail: data.companyEmail,
        companyPhone: data.companyPhone || undefined,
        yearEstablished: data.yearEstablished,
        employeeCount: data.employeeCount,
        serviceCoverageArea: data.serviceCoverageArea || undefined,
      },
      onSuccess ? { onSuccess } : undefined,
    );
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-6" noValidate>
      {error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          {error instanceof Error ? error.message : 'Failed to update profile. Please try again.'}
        </div>
      )}

      <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
        <Input
          label="Company Name *"
          placeholder="Enter company name"
          error={errors.vendorName?.message}
          {...register('vendorName')}
        />

        <Select
          label="Entity Type *"
          options={ENTITY_TYPE_OPTIONS}
          placeholder="Select entity type"
          error={errors.entityType?.message}
          {...register('entityType')}
        />

        <Input
          label="NIB *"
          placeholder="Enter NIB number"
          error={errors.nib?.message}
          {...register('nib')}
        />

        <Input
          label="NPWP *"
          placeholder="Enter NPWP number"
          error={errors.npwp?.message}
          {...register('npwp')}
        />

        <Input
          label="Company Email *"
          type="email"
          placeholder="company@example.com"
          error={errors.companyEmail?.message}
          {...register('companyEmail')}
        />

        <Input
          label="Company Phone"
          type="tel"
          placeholder="+62..."
          error={errors.companyPhone?.message}
          {...register('companyPhone')}
        />

        <Input
          label="Website"
          type="url"
          placeholder="https://www.example.com"
          error={errors.website?.message}
          {...register('website')}
        />

        <Input
          label="Year Established"
          type="number"
          placeholder="e.g. 2010"
          error={errors.yearEstablished?.message}
          {...register('yearEstablished', { valueAsNumber: true })}
        />

        <Input
          label="Employee Count"
          type="number"
          placeholder="Number of employees"
          error={errors.employeeCount?.message}
          {...register('employeeCount', { valueAsNumber: true })}
        />
      </div>

      <div className="space-y-4">
        <div>
          <label htmlFor="registeredAddress" className="mb-1 block text-sm font-medium text-secondary-700">
            Registered Address *
          </label>
          <textarea
            id="registeredAddress"
            rows={3}
            className="block w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm placeholder:text-secondary-400 focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500"
            placeholder="Enter registered address"
            aria-invalid={errors.registeredAddress ? 'true' : undefined}
            {...register('registeredAddress')}
          />
          {errors.registeredAddress && (
            <p className="mt-1 text-sm text-red-600" role="alert">{errors.registeredAddress.message}</p>
          )}
        </div>

        <div>
          <label htmlFor="operationalAddress" className="mb-1 block text-sm font-medium text-secondary-700">
            Operational Address
          </label>
          <textarea
            id="operationalAddress"
            rows={3}
            className="block w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm placeholder:text-secondary-400 focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500"
            placeholder="Enter operational address (if different)"
            {...register('operationalAddress')}
          />
          {errors.operationalAddress && (
            <p className="mt-1 text-sm text-red-600" role="alert">{errors.operationalAddress.message}</p>
          )}
        </div>

        <div>
          <label htmlFor="serviceCoverageArea" className="mb-1 block text-sm font-medium text-secondary-700">
            Service Coverage Area
          </label>
          <textarea
            id="serviceCoverageArea"
            rows={2}
            className="block w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm placeholder:text-secondary-400 focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500"
            placeholder="e.g. Jabodetabek, Jawa Barat, Nationwide"
            {...register('serviceCoverageArea')}
          />
          {errors.serviceCoverageArea && (
            <p className="mt-1 text-sm text-red-600" role="alert">{errors.serviceCoverageArea.message}</p>
          )}
        </div>
      </div>

      <div className="flex justify-end">
        <Button type="submit" isLoading={isPending}>
          Save Profile
        </Button>
      </div>
    </form>
  );
}
