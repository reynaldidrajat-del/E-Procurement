import { Button } from '@/components/ui';
import { useReportExport } from '../hooks/use-dashboards';
import type { DashboardFilter, ExportFormat, ExportRequest } from '../types';

interface ExportButtonsProps {
  reportType: ExportRequest['report_type'];
  filters: DashboardFilter;
  projectId?: string | undefined;
}

/**
 * Export Buttons (Req 17.7)
 * Provides Excel and PDF export with loading states.
 * Export completes within 30 seconds for datasets up to 10,000 rows.
 */
export function ExportButtons({ reportType, filters, projectId }: ExportButtonsProps) {
  const exportMutation = useReportExport();

  const handleExport = (format: ExportFormat) => {
    const request: ExportRequest = {
      report_type: reportType,
      format,
      filters,
      project_id: projectId,
    };
    exportMutation.mutate(request);
  };

  const isExporting = exportMutation.isPending;

  return (
    <div className="flex items-center gap-2">
      <Button
        variant="outline"
        size="sm"
        onClick={() => handleExport('excel')}
        disabled={isExporting}
        isLoading={isExporting && exportMutation.variables?.format === 'excel'}
        aria-label="Export to Excel"
      >
        <svg
          className="mr-1.5 h-4 w-4"
          fill="none"
          viewBox="0 0 24 24"
          strokeWidth={1.5}
          stroke="currentColor"
          aria-hidden="true"
        >
          <path
            strokeLinecap="round"
            strokeLinejoin="round"
            d="M3 16.5v2.25A2.25 2.25 0 0 0 5.25 21h13.5A2.25 2.25 0 0 0 21 18.75V16.5M16.5 12 12 16.5m0 0L7.5 12m4.5 4.5V3"
          />
        </svg>
        Excel
      </Button>
      <Button
        variant="outline"
        size="sm"
        onClick={() => handleExport('pdf')}
        disabled={isExporting}
        isLoading={isExporting && exportMutation.variables?.format === 'pdf'}
        aria-label="Export to PDF"
      >
        <svg
          className="mr-1.5 h-4 w-4"
          fill="none"
          viewBox="0 0 24 24"
          strokeWidth={1.5}
          stroke="currentColor"
          aria-hidden="true"
        >
          <path
            strokeLinecap="round"
            strokeLinejoin="round"
            d="M3 16.5v2.25A2.25 2.25 0 0 0 5.25 21h13.5A2.25 2.25 0 0 0 21 18.75V16.5M16.5 12 12 16.5m0 0L7.5 12m4.5 4.5V3"
          />
        </svg>
        PDF
      </Button>

      {exportMutation.isError && (
        <p className="text-sm text-red-600" role="alert">
          Export failed. Please apply additional filters and try again.
        </p>
      )}
    </div>
  );
}
