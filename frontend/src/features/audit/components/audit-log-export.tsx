import { Button } from '@/components/ui';
import { useAuditExport } from '../hooks/use-audit';
import type { AuditLogFilter, AuditExportFormat } from '../types';

interface AuditLogExportProps {
  filter: AuditLogFilter;
}

export function AuditLogExport({ filter }: AuditLogExportProps) {
  const exportMutation = useAuditExport();

  const handleExport = (format: AuditExportFormat) => {
    exportMutation.mutate({ format, filter });
  };

  return (
    <div className="flex items-center gap-2">
      <span className="text-sm text-secondary-600">Export:</span>
      <Button
        variant="ghost"
        size="sm"
        onClick={() => handleExport('excel')}
        disabled={exportMutation.isPending}
      >
        <svg className="mr-1 h-4 w-4" fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="currentColor">
          <path strokeLinecap="round" strokeLinejoin="round" d="M3 16.5v2.25A2.25 2.25 0 005.25 21h13.5A2.25 2.25 0 0021 18.75V16.5M16.5 12L12 16.5m0 0L7.5 12m4.5 4.5V3" />
        </svg>
        Excel
      </Button>
      <Button
        variant="ghost"
        size="sm"
        onClick={() => handleExport('pdf')}
        disabled={exportMutation.isPending}
      >
        <svg className="mr-1 h-4 w-4" fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="currentColor">
          <path strokeLinecap="round" strokeLinejoin="round" d="M3 16.5v2.25A2.25 2.25 0 005.25 21h13.5A2.25 2.25 0 0021 18.75V16.5M16.5 12L12 16.5m0 0L7.5 12m4.5 4.5V3" />
        </svg>
        PDF
      </Button>
      {exportMutation.isPending && (
        <span className="text-xs text-secondary-500">Generating export...</span>
      )}
      {exportMutation.isError && (
        <span className="text-xs text-danger-600">Export failed. Try again.</span>
      )}
      {exportMutation.isSuccess && (
        <span className="text-xs text-success-600">
          Export ready.
        </span>
      )}
    </div>
  );
}
