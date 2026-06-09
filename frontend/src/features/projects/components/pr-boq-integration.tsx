import { useState, useMemo, useCallback } from 'react';
import { useProjects } from '../hooks/use-projects';
import { useWBSAllocations } from '../hooks/use-wbs-allocations';
import { PRBOQSelector, type PRBOQSelection } from './pr-boq-selector';

export interface AddendumLine {
  itemDescription: string;
  category: string;
  quantity: number;
  unit: string;
  unitPrice: number;
  totalPrice: number;
  reason: string;
}

export interface PRBOQSubmitData {
  projectId: string;
  wbsId: string;
  boqSelections: PRBOQSelection[];
  addendumLines: AddendumLine[];
  boqTotal: number;
  addendumTotal: number;
  grandTotal: number;
}

export interface PRBOQIntegrationProps {
  onSubmit: (data: PRBOQSubmitData) => void;
}

/**
 * Format a number as IDR currency.
 */
function formatIDR(value: number): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(value);
}

const EMPTY_ADDENDUM: AddendumLine = {
  itemDescription: '',
  category: 'material',
  quantity: 0,
  unit: '',
  unitPrice: 0,
  totalPrice: 0,
  reason: '',
};

const CATEGORY_OPTIONS = [
  { value: 'labor', label: 'Labor' },
  { value: 'material', label: 'Material' },
  { value: 'equipment', label: 'Equipment' },
  { value: 'subcontract', label: 'Subcontract' },
  { value: 'other', label: 'Other' },
];

export function PRBOQIntegration({ onSubmit }: PRBOQIntegrationProps) {
  const { data: projectsData, isLoading: projectsLoading } = useProjects();
  const projects = useMemo(
    () => (projectsData?.data ?? []).filter((p) => p.status === 'active'),
    [projectsData],
  );

  const [selectedProjectId, setSelectedProjectId] = useState('');
  const [selectedWbsId, setSelectedWbsId] = useState('');
  const [boqSelections, setBOQSelections] = useState<PRBOQSelection[]>([]);
  const [boqTotal, setBOQTotal] = useState(0);
  const [addendumLines, setAddendumLines] = useState<AddendumLine[]>([]);

  const { data: allocations = [], isLoading: wbsLoading } = useWBSAllocations(selectedProjectId);

  // Calculate addendum total
  const addendumTotal = useMemo(
    () => addendumLines.reduce((sum, line) => sum + line.totalPrice, 0),
    [addendumLines],
  );

  const grandTotal = boqTotal + addendumTotal;

  // Find WBS remaining budget
  const wbsAllocation = useMemo(
    () => allocations.find((a) => a.wbsId === selectedWbsId),
    [allocations, selectedWbsId],
  );
  const wbsRemainingBudget = wbsAllocation?.remainingBudget ?? 0;
  const isBudgetExceeded = grandTotal > wbsRemainingBudget && grandTotal > 0;

  // Handlers
  const handleProjectChange = (e: React.ChangeEvent<HTMLSelectElement>) => {
    setSelectedProjectId(e.target.value);
    setSelectedWbsId('');
    setBOQSelections([]);
    setBOQTotal(0);
    setAddendumLines([]);
  };

  const handleWBSChange = (e: React.ChangeEvent<HTMLSelectElement>) => {
    setSelectedWbsId(e.target.value);
    setBOQSelections([]);
    setBOQTotal(0);
  };

  const handleSelectionChange = useCallback(
    (selections: PRBOQSelection[], total: number) => {
      setBOQSelections(selections);
      setBOQTotal(total);
    },
    [],
  );

  // Addendum management
  const handleAddAddendum = () => {
    setAddendumLines((prev) => [...prev, { ...EMPTY_ADDENDUM }]);
  };

  const handleRemoveAddendum = (index: number) => {
    setAddendumLines((prev) => prev.filter((_, i) => i !== index));
  };

  const handleAddendumChange = (
    index: number,
    field: keyof AddendumLine,
    value: string | number,
  ) => {
    setAddendumLines((prev) =>
      prev.map((item, i) => {
        if (i !== index) return item;

        if (field === 'quantity') {
          const qty = Number(value) || 0;
          return { ...item, quantity: qty, totalPrice: qty * item.unitPrice };
        }
        if (field === 'unitPrice') {
          const price = Number(value) || 0;
          return { ...item, unitPrice: price, totalPrice: item.quantity * price };
        }
        return { ...item, [field]: String(value) };
      }),
    );
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();

    if (!selectedProjectId || !selectedWbsId) return;
    if (boqSelections.length === 0 && addendumLines.length === 0) return;

    onSubmit({
      projectId: selectedProjectId,
      wbsId: selectedWbsId,
      boqSelections,
      addendumLines,
      boqTotal,
      addendumTotal,
      grandTotal,
    });
  };

  const canSubmit =
    selectedProjectId &&
    selectedWbsId &&
    (boqSelections.length > 0 || addendumLines.length > 0) &&
    !isBudgetExceeded;

  return (
    <form onSubmit={handleSubmit} className="space-y-6">
      {/* Step 1: Project Selection */}
      <section className="space-y-2">
        <h3 className="text-lg font-semibold text-secondary-900">1. Select Project</h3>
        <select
          value={selectedProjectId}
          onChange={handleProjectChange}
          className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
          aria-label="Select project"
          disabled={projectsLoading}
        >
          <option value="">
            {projectsLoading ? 'Loading projects...' : '-- Select a project --'}
          </option>
          {projects.map((project) => (
            <option key={project.id} value={project.id}>
              {project.projectCode} - {project.name}
            </option>
          ))}
        </select>
        {projects.length === 0 && !projectsLoading && (
          <p className="text-xs text-secondary-500">
            No active projects available. A project must be active to create a PR.
          </p>
        )}
      </section>

      {/* Step 2: WBS Selection */}
      {selectedProjectId && (
        <section className="space-y-2">
          <h3 className="text-lg font-semibold text-secondary-900">2. Select WBS</h3>
          <select
            value={selectedWbsId}
            onChange={handleWBSChange}
            className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
            aria-label="Select WBS"
            disabled={wbsLoading}
          >
            <option value="">
              {wbsLoading ? 'Loading WBS...' : '-- Select a WBS --'}
            </option>
            {allocations.map((alloc) => (
              <option key={alloc.wbsId} value={alloc.wbsId}>
                {alloc.wbsCode} - {alloc.wbsName} (Remaining: {formatIDR(alloc.remainingBudget)})
              </option>
            ))}
          </select>
          {allocations.length === 0 && !wbsLoading && selectedProjectId && (
            <p className="text-xs text-secondary-500">
              No WBS found for this project. Create WBS items and allocate budget first.
            </p>
          )}
        </section>
      )}

      {/* Step 3: BOQ Line Selector */}
      {selectedProjectId && selectedWbsId && (
        <section className="space-y-2">
          <h3 className="text-lg font-semibold text-secondary-900">
            3. Select BOQ Lines
          </h3>
          <PRBOQSelector
            projectId={selectedProjectId}
            wbsId={selectedWbsId}
            onSelectionChange={handleSelectionChange}
          />
        </section>
      )}

      {/* Step 4: Addendum Section */}
      {selectedProjectId && selectedWbsId && (
        <section className="space-y-3">
          <div className="flex items-center justify-between">
            <h3 className="text-lg font-semibold text-secondary-900">
              4. Addendum Lines
            </h3>
            <button
              type="button"
              onClick={handleAddAddendum}
              className="rounded-md bg-primary-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
            >
              + Add Line
            </button>
          </div>
          <p className="text-xs text-secondary-500">
            Add items not in the original BOQ or adjust quantities/prices as needed.
          </p>

          {addendumLines.length === 0 ? (
            <div className="rounded-lg border border-dashed border-secondary-300 p-4 text-center text-sm text-secondary-500">
              No addendum lines. Click &quot;+ Add Line&quot; to add items outside the BOQ.
            </div>
          ) : (
            <div className="space-y-3">
              {addendumLines.map((line, index) => (
                <div
                  key={index}
                  className="rounded-lg border border-secondary-200 bg-white p-4 shadow-sm"
                >
                  <div className="mb-2 flex items-center justify-between">
                    <span className="text-sm font-medium text-secondary-700">
                      Addendum #{index + 1}
                    </span>
                    <button
                      type="button"
                      onClick={() => handleRemoveAddendum(index)}
                      className="text-sm text-red-600 hover:text-red-800"
                      aria-label={`Remove addendum line ${index + 1}`}
                    >
                      Remove
                    </button>
                  </div>
                  <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
                    <div>
                      <label className="mb-1 block text-xs text-secondary-600">
                        Description
                      </label>
                      <input
                        type="text"
                        value={line.itemDescription}
                        onChange={(e) =>
                          handleAddendumChange(index, 'itemDescription', e.target.value)
                        }
                        placeholder="Item description"
                        className="w-full rounded border border-secondary-300 px-2 py-1.5 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                        required
                      />
                    </div>
                    <div>
                      <label className="mb-1 block text-xs text-secondary-600">
                        Category
                      </label>
                      <select
                        value={line.category}
                        onChange={(e) =>
                          handleAddendumChange(index, 'category', e.target.value)
                        }
                        className="w-full rounded border border-secondary-300 px-2 py-1.5 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                      >
                        {CATEGORY_OPTIONS.map((opt) => (
                          <option key={opt.value} value={opt.value}>
                            {opt.label}
                          </option>
                        ))}
                      </select>
                    </div>
                    <div>
                      <label className="mb-1 block text-xs text-secondary-600">
                        Unit
                      </label>
                      <input
                        type="text"
                        value={line.unit}
                        onChange={(e) =>
                          handleAddendumChange(index, 'unit', e.target.value)
                        }
                        placeholder="e.g. kg, m2, pcs"
                        className="w-full rounded border border-secondary-300 px-2 py-1.5 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                        required
                      />
                    </div>
                    <div>
                      <label className="mb-1 block text-xs text-secondary-600">
                        Quantity
                      </label>
                      <input
                        type="number"
                        min="0"
                        step="any"
                        value={line.quantity || ''}
                        onChange={(e) =>
                          handleAddendumChange(index, 'quantity', e.target.value)
                        }
                        placeholder="0"
                        className="w-full rounded border border-secondary-300 px-2 py-1.5 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                        required
                      />
                    </div>
                    <div>
                      <label className="mb-1 block text-xs text-secondary-600">
                        Unit Price
                      </label>
                      <input
                        type="number"
                        min="0"
                        step="any"
                        value={line.unitPrice || ''}
                        onChange={(e) =>
                          handleAddendumChange(index, 'unitPrice', e.target.value)
                        }
                        placeholder="0"
                        className="w-full rounded border border-secondary-300 px-2 py-1.5 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                        required
                      />
                    </div>
                    <div>
                      <label className="mb-1 block text-xs text-secondary-600">
                        Total
                      </label>
                      <div className="flex h-[34px] items-center rounded border border-secondary-200 bg-secondary-50 px-2 text-sm font-medium">
                        {line.totalPrice > 0 ? formatIDR(line.totalPrice) : '-'}
                      </div>
                    </div>
                    <div className="sm:col-span-2 lg:col-span-3">
                      <label className="mb-1 block text-xs text-secondary-600">
                        Reason
                      </label>
                      <input
                        type="text"
                        value={line.reason}
                        onChange={(e) =>
                          handleAddendumChange(index, 'reason', e.target.value)
                        }
                        placeholder="Reason for addendum"
                        className="w-full rounded border border-secondary-300 px-2 py-1.5 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                        required
                      />
                    </div>
                  </div>
                </div>
              ))}
            </div>
          )}

          {addendumTotal > 0 && (
            <div className="text-right text-sm text-secondary-700">
              Addendum Total: <span className="font-semibold">{formatIDR(addendumTotal)}</span>
            </div>
          )}
        </section>
      )}

      {/* Step 5: Budget Validation Feedback & Submit */}
      {selectedProjectId && selectedWbsId && grandTotal > 0 && (
        <section className="space-y-3">
          <h3 className="text-lg font-semibold text-secondary-900">
            5. Budget Validation
          </h3>
          <div
            className={`rounded-lg border p-4 ${
              isBudgetExceeded
                ? 'border-red-200 bg-red-50'
                : 'border-green-200 bg-green-50'
            }`}
          >
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
              <div className="text-sm">
                <span className="text-secondary-600">BOQ Lines Total:</span>{' '}
                <span className="font-medium">{formatIDR(boqTotal)}</span>
              </div>
              <div className="text-sm">
                <span className="text-secondary-600">Addendum Total:</span>{' '}
                <span className="font-medium">{formatIDR(addendumTotal)}</span>
              </div>
              <div className="text-sm">
                <span className="text-secondary-600">Grand Total:</span>{' '}
                <span className="text-lg font-bold">{formatIDR(grandTotal)}</span>
              </div>
              <div className="text-sm">
                <span className="text-secondary-600">WBS Remaining:</span>{' '}
                <span className="font-medium">{formatIDR(wbsRemainingBudget)}</span>
              </div>
            </div>
            {isBudgetExceeded && (
              <p className="mt-2 text-sm font-medium text-red-700" role="alert">
                Budget exceeded by {formatIDR(grandTotal - wbsRemainingBudget)}. Cannot submit
                PR until budget is resolved.
              </p>
            )}
            {!isBudgetExceeded && (
              <p className="mt-2 text-sm font-medium text-green-700">
                Within budget. Ready to submit.
              </p>
            )}
          </div>
        </section>
      )}

      {/* Submit button */}
      {selectedProjectId && selectedWbsId && (
        <div className="flex justify-end pt-2">
          <button
            type="submit"
            disabled={!canSubmit}
            className="rounded-md bg-primary-600 px-6 py-2.5 text-sm font-medium text-white hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
          >
            Submit Purchase Request
          </button>
        </div>
      )}
    </form>
  );
}
