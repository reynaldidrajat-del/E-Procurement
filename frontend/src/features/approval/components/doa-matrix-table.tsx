import { useState } from 'react';
import { useForm, useFieldArray } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import {
  Button,
  Badge,
  Input,
  Select,
  Modal,
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
  Card,
  CardHeader,
  CardTitle,
  CardContent,
} from '@/components/ui';
import { useApprovalMatrix, useConfigureMatrix } from '../hooks/use-approval';
import { configureMatrixSchema } from '../schemas/approval-schema';
import type { ConfigureMatrixFormValues } from '../schemas/approval-schema';
import type { ApprovalMatrix, ApprovalObjectType } from '../types';
import { APPROVAL_OBJECT_TYPE_OPTIONS, DEFAULT_SLA_HOURS } from '../types';

const objectTypeLabel: Record<ApprovalObjectType, string> = {
  project: 'Project',
  purchase_request: 'Purchase Request',
  rfq: 'RFQ',
  award: 'Award',
  purchase_order: 'Purchase Order',
  contract: 'Contract',
  variation_order: 'Variation Order',
  invoice: 'Invoice',
  budget_revision: 'Budget Revision',
};

export function DoaMatrixTable() {
  const { data: matrices, isLoading } = useApprovalMatrix();
  const configureMutation = useConfigureMatrix();
  const [showCreateModal, setShowCreateModal] = useState(false);

  const form = useForm<ConfigureMatrixFormValues>({
    resolver: zodResolver(configureMatrixSchema),
    defaultValues: {
      objectType: 'purchase_request',
      isActive: true,
      steps: [{ stepOrder: 1, approverRoleId: '', slaHours: DEFAULT_SLA_HOURS }],
    },
  });

  const { fields, append, remove } = useFieldArray({
    control: form.control,
    name: 'steps',
  });

  const handleSubmit = async (data: ConfigureMatrixFormValues) => {
    await configureMutation.mutateAsync({
      objectType: data.objectType,
      minValue: data.minValue,
      maxValue: data.maxValue,
      riskLevel: data.riskLevel,
      procurementRoute: data.procurementRoute,
      projectId: data.projectId,
      isActive: data.isActive,
      steps: data.steps.map((s) => ({
        stepOrder: s.stepOrder,
        approverRoleId: s.approverRoleId,
        slaHours: s.slaHours,
      })),
    });
    setShowCreateModal(false);
    form.reset();
  };

  const formatValue = (value: number | undefined) => {
    if (value === undefined || value === null) return '-';
    return new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);
  };

  return (
    <>
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle>Delegation of Authority Matrix</CardTitle>
            <Button onClick={() => setShowCreateModal(true)}>Add Matrix Rule</Button>
          </div>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="flex justify-center py-8">
              <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Object Type</TableHead>
                  <TableHead>Value Range</TableHead>
                  <TableHead>Risk Level</TableHead>
                  <TableHead>Route</TableHead>
                  <TableHead>Steps</TableHead>
                  <TableHead>Status</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {(matrices ?? []).map((matrix: ApprovalMatrix) => (
                  <TableRow key={matrix.id}>
                    <TableCell className="font-medium">
                      {objectTypeLabel[matrix.objectType]}
                    </TableCell>
                    <TableCell className="text-sm text-secondary-600">
                      {formatValue(matrix.minValue)} – {formatValue(matrix.maxValue)}
                    </TableCell>
                    <TableCell className="text-sm">
                      {matrix.riskLevel ?? '-'}
                    </TableCell>
                    <TableCell className="text-sm">
                      {matrix.procurementRoute ?? '-'}
                    </TableCell>
                    <TableCell>
                      <span className="text-sm text-secondary-600">
                        {matrix.steps.length} step{matrix.steps.length !== 1 ? 's' : ''}
                      </span>
                    </TableCell>
                    <TableCell>
                      <Badge variant={matrix.isActive ? 'success' : 'default'}>
                        {matrix.isActive ? 'Active' : 'Inactive'}
                      </Badge>
                    </TableCell>
                  </TableRow>
                ))}
                {(matrices ?? []).length === 0 && (
                  <TableRow>
                    <TableCell colSpan={6} className="text-center text-secondary-500">
                      No approval matrix rules configured.
                    </TableCell>
                  </TableRow>
                )}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      {/* Create Matrix Modal */}
      <Modal
        isOpen={showCreateModal}
        onClose={() => setShowCreateModal(false)}
        title="Configure Approval Matrix"
      >
        <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-4">
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-secondary-700 mb-1">
                Object Type <span className="text-red-500">*</span>
              </label>
              <Select
                options={APPROVAL_OBJECT_TYPE_OPTIONS.map((o) => ({ value: o.value, label: o.label }))}
                {...form.register('objectType')}
              />
              {form.formState.errors.objectType && (
                <p className="mt-1 text-sm text-red-600">
                  {form.formState.errors.objectType.message}
                </p>
              )}
            </div>
            <div className="flex items-end">
              <label className="flex items-center gap-2 text-sm">
                <input
                  type="checkbox"
                  className="rounded border-secondary-300"
                  {...form.register('isActive')}
                />
                Active
              </label>
            </div>
          </div>

          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-secondary-700 mb-1">
                Min Value
              </label>
              <Input
                type="number"
                placeholder="0"
                {...form.register('minValue')}
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-secondary-700 mb-1">
                Max Value
              </label>
              <Input
                type="number"
                placeholder="No limit"
                {...form.register('maxValue')}
              />
            </div>
          </div>

          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-secondary-700 mb-1">
                Risk Level
              </label>
              <Input
                placeholder="e.g., low, medium, high"
                {...form.register('riskLevel')}
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-secondary-700 mb-1">
                Procurement Route
              </label>
              <Input
                placeholder="e.g., simple_rfq"
                {...form.register('procurementRoute')}
              />
            </div>
          </div>

          {/* Steps */}
          <div>
            <div className="flex items-center justify-between mb-2">
              <label className="block text-sm font-medium text-secondary-700">
                Approval Steps <span className="text-red-500">*</span>
              </label>
              <Button
                type="button"
                variant="ghost"
                size="sm"
                onClick={() =>
                  append({
                    stepOrder: fields.length + 1,
                    approverRoleId: '',
                    slaHours: DEFAULT_SLA_HOURS,
                  })
                }
                disabled={fields.length >= 10}
              >
                + Add Step
              </Button>
            </div>
            <div className="space-y-2">
              {fields.map((field, index) => (
                <div key={field.id} className="flex items-center gap-2 rounded border border-secondary-200 p-2">
                  <span className="text-sm font-medium text-secondary-500 w-8">
                    #{index + 1}
                  </span>
                  <Input
                    placeholder="Approver Role ID"
                    className="flex-1"
                    {...form.register(`steps.${index}.approverRoleId`)}
                  />
                  <Input
                    type="number"
                    placeholder="SLA (hrs)"
                    className="w-24"
                    {...form.register(`steps.${index}.slaHours`)}
                  />
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onClick={() => remove(index)}
                    disabled={fields.length <= 1}
                  >
                    ✕
                  </Button>
                </div>
              ))}
            </div>
            {form.formState.errors.steps && (
              <p className="mt-1 text-sm text-red-600">
                {form.formState.errors.steps.message ?? form.formState.errors.steps.root?.message}
              </p>
            )}
          </div>

          <div className="flex justify-end gap-3 pt-2">
            <Button variant="ghost" type="button" onClick={() => setShowCreateModal(false)}>
              Cancel
            </Button>
            <Button type="submit" disabled={configureMutation.isPending}>
              {configureMutation.isPending ? 'Saving...' : 'Save Matrix'}
            </Button>
          </div>
        </form>
      </Modal>
    </>
  );
}
