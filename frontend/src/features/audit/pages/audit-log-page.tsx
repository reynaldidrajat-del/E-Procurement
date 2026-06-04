import { useState } from 'react';
import { Card, CardHeader, CardTitle, CardContent } from '@/components/ui';
import { useAuditLogs } from '../hooks/use-audit';
import { AuditLogFilters } from '../components/audit-log-filters';
import { AuditLogTable } from '../components/audit-log-table';
import { AuditLogExport } from '../components/audit-log-export';
import { AuditLogDetailModal } from '../components/audit-log-detail-modal';
import type { AuditLog, AuditLogFilter } from '../types';
import { AUDIT_PAGE_SIZE } from '../types';

const INITIAL_FILTER: AuditLogFilter = {
  page: 1,
  pageSize: AUDIT_PAGE_SIZE,
};

export function AuditLogPage() {
  const [filter, setFilter] = useState<AuditLogFilter>(INITIAL_FILTER);
  const [selectedLog, setSelectedLog] = useState<AuditLog | undefined>(undefined);
  const [isDetailOpen, setIsDetailOpen] = useState(false);

  const { data: response, isLoading } = useAuditLogs(filter);

  const handlePageChange = (page: number) => {
    setFilter((prev) => ({ ...prev, page }));
  };

  const handleViewDetail = (log: AuditLog) => {
    setSelectedLog(log);
    setIsDetailOpen(true);
  };

  const handleCloseDetail = () => {
    setIsDetailOpen(false);
    setSelectedLog(undefined);
  };

  const handleReset = () => {
    setFilter(INITIAL_FILTER);
  };

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-secondary-900">Audit Log</h1>
          <p className="mt-1 text-sm text-secondary-500">
            Complete audit trail of all system activities for compliance verification and investigation.
          </p>
        </div>
        <AuditLogExport filter={filter} />
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Search & Filter</CardTitle>
        </CardHeader>
        <CardContent>
          <AuditLogFilters
            filter={filter}
            onFilterChange={setFilter}
            onReset={handleReset}
          />
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>
            Audit Entries
            {response?.pagination && (
              <span className="ml-2 text-sm font-normal text-secondary-500">
                ({response.pagination.totalItems} total)
              </span>
            )}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <AuditLogTable
            logs={response?.data ?? []}
            pagination={response?.pagination}
            isLoading={isLoading}
            onPageChange={handlePageChange}
            onViewDetail={handleViewDetail}
          />
        </CardContent>
      </Card>

      <AuditLogDetailModal
        log={selectedLog}
        isOpen={isDetailOpen}
        onClose={handleCloseDetail}
      />
    </div>
  );
}
