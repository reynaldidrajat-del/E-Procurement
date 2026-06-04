import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Select } from '@/components/ui';
import { DocumentSection, WorkflowStageBar } from '@/components/shared/operational-layout';
import {
  createRfqSchema,
  type CreateRfqFormValues,
} from '../schemas/rfq-schema';
import { useCreateRfq, usePublishRfq, useRfq } from '../hooks/use-rfq';
import { useProjects } from '@/features/projects/hooks/use-projects';
import { useWBSTree } from '@/features/projects/hooks/use-wbs';
import { useCostCodes } from '@/features/projects/hooks/use-cost-codes';
import { PROCUREMENT_ROUTE_OPTIONS, RFQ_LEVEL_OPTIONS } from '../types';
import { VendorInvitation } from './vendor-invitation';

interface CreateRfqFormProps {
  onSuccess: (rfqId: string) => void;
  onCancel: () => void;
  defaultValues?: Partial<CreateRfqFormValues>;
}

export function CreateRfqForm({ onSuccess, onCancel, defaultValues }: CreateRfqFormProps) {
  const [createdRfqId, setCreatedRfqId] = useState<string | undefined>(undefined);
  const createRfq = useCreateRfq();
  const { data: createdRfq } = useRfq(createdRfqId ?? '');
  const publishRfq = usePublishRfq(createdRfqId ?? '');
  const { data: projectsData } = useProjects({ pageSize: 100 });

  const {
    register,
    handleSubmit,
    watch,
    formState: { errors },
  } = useForm<CreateRfqFormValues>({
    resolver: zodResolver(createRfqSchema),
    defaultValues: {
      projectId: '',
      wbsId: '',
      costCodeId: '',
      title: '',
      level: 0,
      procurementRoute: 'simple_rfq',
      scopeOfWork: '',
      submissionDeadline: '',
      bidValidityDays: 30,
      paymentTerms: '',
      evaluationMethod: 'weighted_scoring',
      technicalWeight: 60,
      commercialWeight: 40,
      clarificationDeadline: '',
      sealedBidding: false,
      bidOpeningTime: '',
      directAppointmentJustification: '',
      ...defaultValues,
    },
  });

  const selectedProjectId = watch('projectId');
  const selectedRoute = watch('procurementRoute');
  const technicalWeight = watch('technicalWeight');
  const commercialWeight = watch('commercialWeight');
  const { data: wbsTree } = useWBSTree(selectedProjectId);
  const { data: costCodes } = useCostCodes(selectedProjectId);

  const projectOptions = (projectsData?.data ?? [])
    .filter((p) => p.status === 'active')
    .map((p) => ({
      value: p.id,
      label: `${p.projectCode} - ${p.name}`,
    }));

  const wbsOptions = (wbsTree ?? []).map((w) => ({
    value: w.id,
    label: `${w.code} - ${w.name}`,
  }));

  const costCodeOptions = (costCodes ?? []).map((c) => ({
    value: c.id,
    label: `${c.code} - ${c.name} (${c.category})`,
  }));

  const weightSum = (technicalWeight ?? 0) + (commercialWeight ?? 0);
  const isWeightValid = weightSum === 100;

  const onSubmit = (data: CreateRfqFormValues) => {
    createRfq.mutate(
      {
        projectId: data.projectId,
        wbsId: data.wbsId,
        costCodeId: data.costCodeId,
        packageId: data.packageId,
        prId: data.prId,
        title: data.title,
        level: data.level as 0 | 1 | 2 | 3 | 4 | 5,
        procurementRoute: data.procurementRoute,
        scopeOfWork: data.scopeOfWork,
        submissionDeadline: data.submissionDeadline,
        bidValidityDays: data.bidValidityDays,
        paymentTerms: data.paymentTerms,
        evaluationMethod: data.evaluationMethod,
        technicalWeight: data.technicalWeight,
        commercialWeight: data.commercialWeight,
        clarificationDeadline: data.clarificationDeadline,
        sealedBidding: data.sealedBidding,
        bidOpeningTime: data.bidOpeningTime,
        directAppointmentJustification: data.directAppointmentJustification,
      },
      {
        onSuccess: (rfq) => setCreatedRfqId(rfq.id),
      },
    );
  };

  if (createdRfqId) {
    return (
      <div className="space-y-5">
        <div>
          <p className="text-xs font-semibold uppercase tracking-normal text-primary-700">
            Purchase / Goods Order
          </p>
          <h2 className="mt-1 text-xl font-semibold text-secondary-950">
            {createdRfq?.rfqNumber ?? 'Draft RFQ saved'}
          </h2>
          <p className="mt-1 text-sm text-secondary-600">
            Draft RFQ is ready for supplier selection and vendor portal publication.
          </p>
        </div>

        <WorkflowStageBar
          current="vendors"
          stages={[
            { label: 'Draft', value: 'draft' },
            { label: 'Invite Vendors', value: 'vendors' },
            { label: 'Publish', value: 'publish' },
            { label: 'Compare', value: 'compare' },
            { label: 'Award', value: 'award' },
            { label: 'PO', value: 'po' },
          ]}
        />

        <DocumentSection
          title="RFQ Header"
          description="Header controls are ready for supplier invitation and publication."
        >
          <dl className="grid grid-cols-2 gap-x-4 gap-y-2 text-sm">
            <dt className="text-secondary-600">RFQ Number</dt>
            <dd className="font-mono font-medium">{createdRfq?.rfqNumber ?? '-'}</dd>
            <dt className="text-secondary-600">Title</dt>
            <dd className="font-medium">{createdRfq?.title ?? '-'}</dd>
            <dt className="text-secondary-600">Status</dt>
            <dd className="capitalize">{createdRfq?.status ?? 'draft'}</dd>
            <dt className="text-secondary-600">Route</dt>
            <dd>{createdRfq?.procurementRoute ?? '-'}</dd>
          </dl>
        </DocumentSection>

        {createdRfq ? (
          <DocumentSection
            title="Supplier Selection"
            description="Select the required suppliers based on the procurement route."
          >
            <VendorInvitation rfq={createdRfq} />
          </DocumentSection>
        ) : (
          <div className="flex justify-center py-6">
            <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
          </div>
        )}

        {publishRfq.isError && (
          <div className="rounded-md border border-red-200 bg-red-50 p-3 text-sm text-red-700">
            RFQ publication failed. Confirm supplier invitations and minimum vendor rules.
          </div>
        )}

        <div className="flex flex-wrap justify-end gap-3 pt-2">
          <Button type="button" variant="outline" onClick={() => onSuccess(createdRfqId)}>
            Open RFQ Detail
          </Button>
          <Button
            type="button"
            isLoading={publishRfq.isPending}
            disabled={!createdRfq || createdRfq.status !== 'draft'}
            onClick={() => {
              publishRfq.mutate(undefined, {
                onSuccess: () => onSuccess(createdRfqId),
              });
            }}
            className="bg-amber-500 text-slate-950 hover:bg-amber-400 focus:ring-amber-500"
          >
            Publish RFQ
          </Button>
        </div>
      </div>
    );
  }

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-6" noValidate>
      <div>
        <p className="text-xs font-semibold uppercase tracking-normal text-primary-700">
          Purchase / Goods Order
        </p>
        <h2 className="mt-1 text-xl font-semibold text-secondary-950">New RFQ</h2>
        <p className="mt-1 text-sm text-secondary-600">
          Prepare the RFQ header, route, deadline, and evaluation controls before inviting suppliers.
        </p>
      </div>

      <WorkflowStageBar
        current="draft"
        stages={[
          { label: 'Draft', value: 'draft' },
          { label: 'Invite Vendors', value: 'vendors' },
          { label: 'Publish', value: 'publish' },
          { label: 'Compare', value: 'compare' },
          { label: 'Award', value: 'award' },
          { label: 'PO', value: 'po' },
        ]}
      />

      {createRfq.error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          Failed to create RFQ. Please try again.
        </div>
      )}

      <DocumentSection
        title="Project Details"
        description="Project, WBS, and cost code connect the RFQ to the approved budget and procurement package."
      >
        <div className="grid grid-cols-1 gap-4 lg:grid-cols-3">
          <Select
            label="Project"
            options={[{ value: '', label: 'Select a project...' }, ...projectOptions]}
            error={errors.projectId?.message}
            {...register('projectId')}
          />

          <Select
            label="WBS"
            options={[{ value: '', label: 'Select WBS...' }, ...wbsOptions]}
            error={errors.wbsId?.message}
            disabled={!selectedProjectId}
            {...register('wbsId')}
          />

          <Select
            label="Cost Code"
            options={[{ value: '', label: 'Select cost code...' }, ...costCodeOptions]}
            error={errors.costCodeId?.message}
            disabled={!selectedProjectId}
            {...register('costCodeId')}
          />
        </div>
      </DocumentSection>

      <DocumentSection
        title="RFQ Details"
        description="Define the tender title, procurement route, and commercial scope before selecting suppliers."
      >
        <div className="grid grid-cols-1 gap-4 lg:grid-cols-3">
          <div className="lg:col-span-3">
            <Input
              label="Title"
              placeholder="Enter RFQ title..."
              error={errors.title?.message}
              {...register('title')}
            />
          </div>

          <Select
            label="RFQ Level"
            options={RFQ_LEVEL_OPTIONS.map((o) => ({ value: String(o.value), label: o.label }))}
            error={errors.level?.message}
            {...register('level')}
          />

          <Select
            label="Procurement Route"
            options={PROCUREMENT_ROUTE_OPTIONS.map((o) => ({ value: o.value, label: o.label }))}
            error={errors.procurementRoute?.message}
            {...register('procurementRoute')}
          />
        </div>

        <div className="mt-4">
          <label className="mb-1 block text-sm font-medium text-secondary-700">
            Scope of Work
          </label>
          <textarea
            className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
            rows={4}
            placeholder="Describe the scope of work..."
            {...register('scopeOfWork')}
          />
          {errors.scopeOfWork && (
            <p className="mt-1 text-sm text-red-600">{errors.scopeOfWork.message}</p>
          )}
        </div>

        {selectedRoute === 'direct_appointment' && (
          <div className="mt-4">
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Direct Appointment Justification (min 50 characters)
            </label>
            <textarea
              className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
              rows={3}
              placeholder="Provide justification for direct appointment..."
              {...register('directAppointmentJustification')}
            />
            {errors.directAppointmentJustification && (
              <p className="mt-1 text-sm text-red-600">
                {errors.directAppointmentJustification.message}
              </p>
            )}
          </div>
        )}
      </DocumentSection>

      <DocumentSection
        title="Timeline"
        description="Deadlines control vendor portal visibility, clarification cutoff, and sealed bid opening."
      >
        <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
          <Input
            label="Submission Deadline"
            type="datetime-local"
            error={errors.submissionDeadline?.message}
            {...register('submissionDeadline')}
          />

          <Input
            label="Clarification Deadline"
            type="datetime-local"
            error={errors.clarificationDeadline?.message}
            {...register('clarificationDeadline')}
          />
        </div>

        <div className="mt-4 grid grid-cols-1 gap-4 lg:grid-cols-2">
          <Input
            label="Bid Validity (days)"
            type="number"
            min={14}
            error={errors.bidValidityDays?.message}
            {...register('bidValidityDays')}
          />

          <Input
            label="Payment Terms"
            placeholder="e.g., Net 30"
            error={errors.paymentTerms?.message}
            {...register('paymentTerms')}
          />
        </div>
      </DocumentSection>

      <DocumentSection
        title="Evaluation Weights"
        description="Technical and commercial weights must total 100 before the RFQ can be saved."
      >
        <div className="grid grid-cols-1 gap-4 lg:grid-cols-3">
          <Input
            label="Technical Weight (%)"
            type="number"
            min={0}
            max={100}
            error={errors.technicalWeight?.message}
            {...register('technicalWeight')}
          />

          <Input
            label="Commercial Weight (%)"
            type="number"
            min={0}
            max={100}
            error={errors.commercialWeight?.message}
            {...register('commercialWeight')}
          />

          <div className="flex items-end pb-2">
            <span
              className={`text-sm font-medium ${isWeightValid ? 'text-green-600' : 'text-red-600'}`}
            >
              Total: {weightSum}%{' '}
              {isWeightValid ? 'OK' : '(must equal 100%)'}
            </span>
          </div>
        </div>

        <div className="mt-4">
          <Input
            label="Evaluation Method"
            placeholder="e.g., weighted_scoring"
            error={errors.evaluationMethod?.message}
            {...register('evaluationMethod')}
          />
        </div>
      </DocumentSection>

      <DocumentSection
        title="Sealed Bidding"
        description="Use sealed bidding when commercial prices must stay hidden until the bid opening time."
      >
        <div className="flex items-center gap-2">
          <input
            type="checkbox"
            id="sealedBidding"
            className="h-4 w-4 rounded border-secondary-300 text-primary-600 focus:ring-primary-500"
            {...register('sealedBidding')}
          />
          <label htmlFor="sealedBidding" className="text-sm text-secondary-700">
            Enable sealed bidding (prices hidden until bid opening time)
          </label>
        </div>

        <div className="mt-4">
          <Input
            label="Bid Opening Time"
            type="datetime-local"
            error={errors.bidOpeningTime?.message}
            {...register('bidOpeningTime')}
          />
        </div>
      </DocumentSection>

      <div className="flex justify-end gap-3 pt-4 border-t border-secondary-200">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={createRfq.isPending}>
          Save Draft RFQ
        </Button>
      </div>
    </form>
  );
}
