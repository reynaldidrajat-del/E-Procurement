import { useQuery, useMutation } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import { toEndOfDayIso, toStartOfDayIso } from '@/lib/utils';
import type { PaginatedResponse } from '@/types';
import type {
  AuditLog,
  AuditLogFilter,
  AuditExportRequest,
  AuditExportResponse,
} from '../types';
import { AUDIT_PAGE_SIZE } from '../types';

const AUDIT_LOGS_KEY = 'audit-logs';

type AuditLogApiRecord = Omit<AuditLog, 'actorName' | 'objectLabel' | 'timestamp'> & {
  actorName?: string | undefined;
  actor_name?: string | undefined;
  objectLabel?: string | undefined;
  object_label?: string | undefined;
  timestamp?: string | undefined;
  created_at?: string | undefined;
  updated_at?: string | undefined;
};

function compactId(id: string | undefined): string {
  return id ? `${id.slice(0, 8)}...` : '-';
}

function normalizeAuditLog(log: AuditLogApiRecord): AuditLog {
  const createdAt = log.createdAt ?? log.created_at ?? log.timestamp ?? '';
  const updatedAt = log.updatedAt ?? log.updated_at ?? createdAt;

  return {
    ...log,
    actorName: log.actorName ?? log.actor_name ?? compactId(log.actorId),
    objectLabel: log.objectLabel ?? log.object_label ?? undefined,
    timestamp: log.timestamp ?? createdAt,
    createdAt,
    updatedAt,
  };
}

function getFileName(contentDisposition: string | undefined, fallback: string): string {
  if (!contentDisposition) return fallback;

  const match = /filename="?([^";]+)"?/i.exec(contentDisposition);
  return match?.[1] ?? fallback;
}

// --- Audit Logs List ---

export function useAuditLogs(filter: AuditLogFilter) {
  return useQuery({
    queryKey: [AUDIT_LOGS_KEY, filter],
    queryFn: async () => {
      const params: Record<string, string> = {};

      if (filter.actor) params.actor_id = filter.actor;
      if (filter.action) params.action = filter.action;
      if (filter.objectType) params.object_type = filter.objectType;
      if (filter.objectId) params.object_id = filter.objectId;
      const dateFrom = toStartOfDayIso(filter.dateFrom);
      const dateTo = toEndOfDayIso(filter.dateTo);
      if (dateFrom) params.date_from = dateFrom;
      if (dateTo) params.date_to = dateTo;
      params.page = String(filter.page ?? 1);
      params.page_size = String(filter.pageSize ?? AUDIT_PAGE_SIZE);

      const response = await apiClient.get<PaginatedResponse<AuditLogApiRecord>>('/audit-logs', {
        params,
      });
      return {
        ...response.data,
        data: response.data.data.map(normalizeAuditLog),
      };
    },
    placeholderData: (previousData) => previousData,
  });
}

// --- Audit Log Export ---

export function useAuditExport() {
  return useMutation({
    mutationFn: async (data: AuditExportRequest) => {
      const dateFrom = toStartOfDayIso(data.filter.dateFrom);
      const dateTo = toEndOfDayIso(data.filter.dateTo);
      const response = await apiClient.post<Blob>(
        '/audit-logs/export',
        {
          format: data.format,
          actor_id: data.filter.actor,
          action: data.filter.action,
          object_type: data.filter.objectType,
          object_id: data.filter.objectId,
          date_from: dateFrom,
          date_to: dateTo,
        },
        { responseType: 'blob' },
      );

      const fileName = getFileName(
        response.headers['content-disposition'],
        `audit_logs.${data.format === 'pdf' ? 'pdf' : 'csv'}`,
      );
      const downloadUrl = URL.createObjectURL(response.data);

      return {
        downloadUrl,
        fileName,
      } satisfies AuditExportResponse;
    },
    onSuccess: (data) => {
      // Trigger download
      const link = document.createElement('a');
      link.href = data.downloadUrl;
      link.download = data.fileName;
      document.body.appendChild(link);
      link.click();
      document.body.removeChild(link);
      URL.revokeObjectURL(data.downloadUrl);
    },
  });
}
