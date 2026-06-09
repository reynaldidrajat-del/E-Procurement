import { useState, useCallback } from 'react';
import { Modal, Button, Table, TableHeader, TableBody, TableRow, TableHead, TableCell, Badge } from '@/components/ui';
import { useBulkImportBOQ } from '../hooks/use-boq-lines';
import type { BulkImportBOQLine, BulkImportResult } from '../services/boq-api';

interface BOQImportDialogProps {
  projectId: string;
  wbsId: string;
  isOpen: boolean;
  onClose: () => void;
}

type ImportStage = 'upload' | 'preview' | 'result';

interface ParsedImportData {
  lines: BulkImportBOQLine[];
  parseErrors: string[];
}

const VALID_CATEGORIES = ['labor', 'material', 'equipment', 'subcontract', 'other'];

/**
 * Validate a single parsed line and return an error message if invalid.
 */
function validateLine(line: unknown, index: number): string | null {
  if (typeof line !== 'object' || line === null) {
    return `Line ${index + 1}: must be an object`;
  }

  const obj = line as Record<string, unknown>;

  if (!obj.itemDescription || typeof obj.itemDescription !== 'string') {
    return `Line ${index + 1}: itemDescription is required and must be a string`;
  }

  if (!obj.category || !VALID_CATEGORIES.includes(obj.category as string)) {
    return `Line ${index + 1}: category must be one of: ${VALID_CATEGORIES.join(', ')}`;
  }

  if (typeof obj.quantity !== 'number' || obj.quantity <= 0) {
    return `Line ${index + 1}: quantity must be a number greater than 0`;
  }

  if (!obj.unit || typeof obj.unit !== 'string') {
    return `Line ${index + 1}: unit is required and must be a string`;
  }

  if (typeof obj.unitPrice !== 'number' || obj.unitPrice < 0) {
    return `Line ${index + 1}: unitPrice must be a number >= 0`;
  }

  return null;
}

/**
 * Parse and validate JSON file content into BOQ import lines.
 */
function parseImportJSON(content: string): ParsedImportData {
  const parseErrors: string[] = [];
  const validLines: BulkImportBOQLine[] = [];

  let parsed: unknown;
  try {
    parsed = JSON.parse(content);
  } catch {
    return { lines: [], parseErrors: ['Invalid JSON format. Please check the file.'] };
  }

  // Accept either an array or an object with a "lines" property
  let rawLines: unknown[];
  if (Array.isArray(parsed)) {
    rawLines = parsed;
  } else if (typeof parsed === 'object' && parsed !== null && Array.isArray((parsed as Record<string, unknown>).lines)) {
    rawLines = (parsed as Record<string, unknown>).lines as unknown[];
  } else {
    return {
      lines: [],
      parseErrors: ['JSON must be an array of BOQ lines or an object with a "lines" array.'],
    };
  }

  if (rawLines.length === 0) {
    return { lines: [], parseErrors: ['No lines found in the file.'] };
  }

  for (let i = 0; i < rawLines.length; i++) {
    const error = validateLine(rawLines[i], i);
    if (error) {
      parseErrors.push(error);
    } else {
      const obj = rawLines[i] as Record<string, unknown>;
      validLines.push({
        itemDescription: obj.itemDescription as string,
        category: obj.category as BulkImportBOQLine['category'],
        quantity: obj.quantity as number,
        unit: obj.unit as string,
        unitPrice: obj.unitPrice as number,
      });
    }
  }

  return { lines: validLines, parseErrors };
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

export function BOQImportDialog({ projectId, wbsId, isOpen, onClose }: BOQImportDialogProps) {
  const bulkImport = useBulkImportBOQ(projectId, wbsId);

  const [stage, setStage] = useState<ImportStage>('upload');
  const [parsedData, setParsedData] = useState<ParsedImportData | null>(null);
  const [importResult, setImportResult] = useState<BulkImportResult | null>(null);
  const [fileError, setFileError] = useState('');

  const handleClose = useCallback(() => {
    setStage('upload');
    setParsedData(null);
    setImportResult(null);
    setFileError('');
    onClose();
  }, [onClose]);

  const handleFileChange = useCallback((e: React.ChangeEvent<HTMLInputElement>) => {
    setFileError('');
    const file = e.target.files?.[0];

    if (!file) return;

    if (!file.name.endsWith('.json')) {
      setFileError('Please select a .json file.');
      return;
    }

    const reader = new FileReader();
    reader.onload = (event) => {
      const content = event.target?.result as string;
      const result = parseImportJSON(content);
      setParsedData(result);
      setStage('preview');
    };
    reader.onerror = () => {
      setFileError('Failed to read the file. Please try again.');
    };
    reader.readAsText(file);
  }, []);

  const handleSubmit = useCallback(() => {
    if (!parsedData || parsedData.lines.length === 0) return;

    bulkImport.mutate(
      { lines: parsedData.lines },
      {
        onSuccess: (result) => {
          setImportResult(result);
          setStage('result');
        },
      },
    );
  }, [parsedData, bulkImport]);

  const handleBack = useCallback(() => {
    setStage('upload');
    setParsedData(null);
    setFileError('');
  }, []);

  return (
    <Modal isOpen={isOpen} onClose={handleClose} title="Bulk Import BOQ Lines" size="lg">
      {stage === 'upload' && (
        <UploadStage
          fileError={fileError}
          onFileChange={handleFileChange}
          onClose={handleClose}
        />
      )}

      {stage === 'preview' && parsedData && (
        <PreviewStage
          parsedData={parsedData}
          isSubmitting={bulkImport.isPending}
          onSubmit={handleSubmit}
          onBack={handleBack}
          onClose={handleClose}
        />
      )}

      {stage === 'result' && importResult && (
        <ResultStage result={importResult} onClose={handleClose} />
      )}
    </Modal>
  );
}

// --- Upload Stage ---

interface UploadStageProps {
  fileError: string;
  onFileChange: (e: React.ChangeEvent<HTMLInputElement>) => void;
  onClose: () => void;
}

function UploadStage({ fileError, onFileChange, onClose }: UploadStageProps) {
  return (
    <div className="space-y-4">
      <p className="text-sm text-secondary-600">
        Upload a JSON file containing BOQ lines. The file should be an array of objects with
        fields: <code className="rounded bg-secondary-100 px-1">itemDescription</code>,{' '}
        <code className="rounded bg-secondary-100 px-1">category</code>,{' '}
        <code className="rounded bg-secondary-100 px-1">quantity</code>,{' '}
        <code className="rounded bg-secondary-100 px-1">unit</code>,{' '}
        <code className="rounded bg-secondary-100 px-1">unitPrice</code>.
      </p>

      <div className="rounded-lg border-2 border-dashed border-secondary-300 p-6 text-center">
        <input
          type="file"
          accept=".json"
          onChange={onFileChange}
          className="block w-full text-sm text-secondary-500 file:mr-4 file:rounded-md file:border-0 file:bg-primary-50 file:px-4 file:py-2 file:text-sm file:font-medium file:text-primary-700 hover:file:bg-primary-100"
          aria-label="Select JSON file for BOQ import"
        />
      </div>

      {fileError && (
        <p className="text-sm text-red-600" role="alert">
          {fileError}
        </p>
      )}

      <div className="rounded-md bg-secondary-50 p-3">
        <p className="text-xs font-medium text-secondary-700">Example JSON format:</p>
        <pre className="mt-1 overflow-x-auto text-xs text-secondary-600">
{`[
  {
    "itemDescription": "Portland Cement",
    "category": "material",
    "quantity": 100,
    "unit": "bags",
    "unitPrice": 75000
  }
]`}
        </pre>
      </div>

      <div className="flex justify-end">
        <Button variant="outline" onClick={onClose}>
          Cancel
        </Button>
      </div>
    </div>
  );
}

// --- Preview Stage ---

interface PreviewStageProps {
  parsedData: ParsedImportData;
  isSubmitting: boolean;
  onSubmit: () => void;
  onBack: () => void;
  onClose: () => void;
}

function PreviewStage({ parsedData, isSubmitting, onSubmit, onBack, onClose }: PreviewStageProps) {
  const { lines, parseErrors } = parsedData;

  return (
    <div className="space-y-4">
      {/* Summary */}
      <div className="flex flex-wrap gap-3">
        <Badge variant="success">
          Valid: {lines.length} line{lines.length !== 1 ? 's' : ''}
        </Badge>
        {parseErrors.length > 0 && (
          <Badge variant="danger">
            Errors: {parseErrors.length}
          </Badge>
        )}
      </div>

      {/* Parse errors */}
      {parseErrors.length > 0 && (
        <div className="max-h-32 overflow-y-auto rounded-md bg-red-50 p-3">
          <p className="text-xs font-medium text-red-800">Validation errors (lines skipped):</p>
          <ul className="mt-1 list-inside list-disc text-xs text-red-700">
            {parseErrors.map((err, i) => (
              <li key={i}>{err}</li>
            ))}
          </ul>
        </div>
      )}

      {/* Preview table of valid lines */}
      {lines.length > 0 && (
        <div className="max-h-64 overflow-y-auto">
          <Table aria-label="BOQ import preview table">
            <TableHeader>
              <TableRow>
                <TableHead>#</TableHead>
                <TableHead>Description</TableHead>
                <TableHead>Category</TableHead>
                <TableHead>Qty</TableHead>
                <TableHead>Unit</TableHead>
                <TableHead>Unit Price</TableHead>
                <TableHead>Total</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {lines.map((line, idx) => (
                <TableRow key={idx}>
                  <TableCell>{idx + 1}</TableCell>
                  <TableCell>
                    <span className="max-w-xs truncate" title={line.itemDescription}>
                      {line.itemDescription}
                    </span>
                  </TableCell>
                  <TableCell>
                    <Badge variant="info" size="sm">{line.category}</Badge>
                  </TableCell>
                  <TableCell>{line.quantity.toLocaleString('id-ID')}</TableCell>
                  <TableCell>{line.unit}</TableCell>
                  <TableCell>{formatIDR(line.unitPrice)}</TableCell>
                  <TableCell className="font-medium">
                    {formatIDR(line.quantity * line.unitPrice)}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      )}

      {/* Actions */}
      <div className="flex justify-end gap-2">
        <Button variant="outline" onClick={onBack}>
          Back
        </Button>
        <Button variant="outline" onClick={onClose}>
          Cancel
        </Button>
        <Button
          onClick={onSubmit}
          isLoading={isSubmitting}
          disabled={lines.length === 0}
        >
          Import {lines.length} Line{lines.length !== 1 ? 's' : ''}
        </Button>
      </div>
    </div>
  );
}

// --- Result Stage ---

interface ResultStageProps {
  result: BulkImportResult;
  onClose: () => void;
}

function ResultStage({ result, onClose }: ResultStageProps) {
  return (
    <div className="space-y-4">
      <div className="flex flex-wrap gap-3">
        <Badge variant="default">
          Total: {result.totalLines}
        </Badge>
        <Badge variant="success">
          Success: {result.successCount}
        </Badge>
        {result.errorCount > 0 && (
          <Badge variant="danger">
            Errors: {result.errorCount}
          </Badge>
        )}
      </div>

      {result.successCount > 0 && (
        <div className="rounded-md bg-green-50 p-3 text-sm text-green-700">
          Successfully imported {result.successCount} BOQ line{result.successCount !== 1 ? 's' : ''}.
        </div>
      )}

      {result.errors.length > 0 && (
        <div className="max-h-40 overflow-y-auto rounded-md bg-red-50 p-3">
          <p className="text-xs font-medium text-red-800">Import errors:</p>
          <ul className="mt-1 list-inside list-disc text-xs text-red-700">
            {result.errors.map((err, i) => (
              <li key={i}>
                Line {err.lineIndex + 1}: {err.error}
              </li>
            ))}
          </ul>
        </div>
      )}

      <div className="flex justify-end">
        <Button onClick={onClose}>Close</Button>
      </div>
    </div>
  );
}
