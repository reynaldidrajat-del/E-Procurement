import { useState, useCallback } from 'react';
import { Button, Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui';
import { useUploadBudget } from '../hooks/use-budgets';
import type { BudgetUploadLine, BudgetUploadResult } from '../types';

interface BudgetUploadFormProps {
  projectId: string;
  onSuccess: () => void;
  onCancel: () => void;
}

function parseCSVLine(line: string): string[] {
  const result: string[] = [];
  let current = '';
  let inQuotes = false;

  for (const char of line) {
    if (char === '"') {
      inQuotes = !inQuotes;
    } else if (char === ',' && !inQuotes) {
      result.push(current.trim());
      current = '';
    } else {
      current += char;
    }
  }
  result.push(current.trim());
  return result;
}

function parseFileContent(content: string): { lines: BudgetUploadLine[]; parseErrors: string[] } {
  const rows = content.split('\n').filter((row) => row.trim() !== '');
  const parseErrors: string[] = [];
  const lines: BudgetUploadLine[] = [];

  if (rows.length < 2) {
    parseErrors.push('File must contain a header row and at least one data row.');
    return { lines, parseErrors };
  }

  // Skip header row
  for (let i = 1; i < rows.length; i++) {
    const cols = parseCSVLine(rows[i]!);

    if (cols.length < 6) {
      parseErrors.push(`Row ${i + 1}: Expected 6 columns (wbs_code, cost_code, original_budget, approved_budget, revised_budget, forecast_final_cost), got ${cols.length}`);
      continue;
    }

    const originalBudget = parseFloat(cols[2] ?? '');
    const approvedBudget = parseFloat(cols[3] ?? '');
    const revisedBudget = parseFloat(cols[4] ?? '');
    const forecastFinalCost = parseFloat(cols[5] ?? '');

    if (isNaN(originalBudget) || isNaN(approvedBudget) || isNaN(revisedBudget) || isNaN(forecastFinalCost)) {
      parseErrors.push(`Row ${i + 1}: Budget values must be valid numbers`);
      continue;
    }

    lines.push({
      wbsCode: cols[0] ?? '',
      costCodeCode: cols[1] ?? '',
      originalBudget,
      approvedBudget,
      revisedBudget,
      forecastFinalCost,
    });
  }

  return { lines, parseErrors };
}

export function BudgetUploadForm({ projectId, onSuccess, onCancel }: BudgetUploadFormProps) {
  const uploadBudget = useUploadBudget(projectId);
  const [parsedLines, setParsedLines] = useState<BudgetUploadLine[]>([]);
  const [parseErrors, setParseErrors] = useState<string[]>([]);
  const [uploadResult, setUploadResult] = useState<BudgetUploadResult | null>(null);
  const [fileName, setFileName] = useState('');

  const handleFileChange = useCallback((e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    setFileName(file.name);
    setUploadResult(null);

    const reader = new FileReader();
    reader.onload = (event) => {
      const content = event.target?.result as string;
      const { lines, parseErrors: errors } = parseFileContent(content);
      setParsedLines(lines);
      setParseErrors(errors);
    };
    reader.readAsText(file);
  }, []);

  const handleUpload = () => {
    if (parsedLines.length === 0) return;

    uploadBudget.mutate(
      { lines: parsedLines },
      {
        onSuccess: (result) => {
          setUploadResult(result);
          if (result.errorCount === 0) {
            onSuccess();
          }
        },
      },
    );
  };

  return (
    <div className="space-y-4">
      <h2 className="text-lg font-semibold text-secondary-900">Upload Budget</h2>

      <div className="rounded-md bg-secondary-50 p-4">
        <p className="text-sm text-secondary-700">
          Upload a CSV file with the following columns:
        </p>
        <p className="mt-1 font-mono text-xs text-secondary-600">
          wbs_code, cost_code, original_budget, approved_budget, revised_budget, forecast_final_cost
        </p>
      </div>

      <div>
        <label
          htmlFor="budget-file"
          className="mb-1 block text-sm font-medium text-secondary-700"
        >
          Budget File (CSV)
        </label>
        <input
          id="budget-file"
          type="file"
          accept=".csv,.xlsx,.xls"
          onChange={handleFileChange}
          className="block w-full text-sm text-secondary-500 file:mr-4 file:rounded-md file:border-0 file:bg-primary-50 file:px-4 file:py-2 file:text-sm file:font-medium file:text-primary-700 hover:file:bg-primary-100"
        />
        {fileName && (
          <p className="mt-1 text-sm text-secondary-500">Selected: {fileName}</p>
        )}
      </div>

      {parseErrors.length > 0 && (
        <div className="rounded-md bg-red-50 p-3" role="alert">
          <p className="text-sm font-medium text-red-800">Parse Errors:</p>
          <ul className="mt-1 list-inside list-disc text-sm text-red-700">
            {parseErrors.map((err, i) => (
              <li key={i}>{err}</li>
            ))}
          </ul>
        </div>
      )}

      {parsedLines.length > 0 && (
        <div className="space-y-2">
          <p className="text-sm text-secondary-600">
            {parsedLines.length} line(s) parsed successfully
          </p>
          <div className="max-h-60 overflow-auto">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>#</TableHead>
                  <TableHead>WBS Code</TableHead>
                  <TableHead>Cost Code</TableHead>
                  <TableHead>Original</TableHead>
                  <TableHead>Approved</TableHead>
                  <TableHead>Revised</TableHead>
                  <TableHead>Forecast</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {parsedLines.map((line, i) => (
                  <TableRow key={i}>
                    <TableCell>{i + 1}</TableCell>
                    <TableCell className="font-mono text-xs">{line.wbsCode}</TableCell>
                    <TableCell className="font-mono text-xs">{line.costCodeCode}</TableCell>
                    <TableCell>{line.originalBudget.toLocaleString()}</TableCell>
                    <TableCell>{line.approvedBudget.toLocaleString()}</TableCell>
                    <TableCell>{line.revisedBudget.toLocaleString()}</TableCell>
                    <TableCell>{line.forecastFinalCost.toLocaleString()}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>
        </div>
      )}

      {uploadResult && (
        <div className={`rounded-md p-3 ${uploadResult.errorCount > 0 ? 'bg-yellow-50' : 'bg-green-50'}`}>
          <p className="text-sm font-medium text-secondary-800">
            Upload Result: {uploadResult.successCount} succeeded, {uploadResult.errorCount} failed
          </p>
          {uploadResult.errors && uploadResult.errors.length > 0 && (
            <ul className="mt-2 list-inside list-disc text-sm text-red-700">
              {uploadResult.errors.map((err, i) => (
                <li key={i}>
                  Line {err.lineNumber} ({err.wbsCode}/{err.costCode}): {err.error}
                </li>
              ))}
            </ul>
          )}
        </div>
      )}

      <div className="flex justify-end gap-3 pt-4">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button
          onClick={handleUpload}
          disabled={parsedLines.length === 0}
          isLoading={uploadBudget.isPending}
        >
          Upload Budget
        </Button>
      </div>
    </div>
  );
}
