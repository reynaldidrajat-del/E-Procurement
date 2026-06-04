import { Badge, Button, Modal } from '@/components/ui';
import { formatDateTime } from '@/lib/utils';
import type { AuditLog } from '../types';

interface AuditLogDetailModalProps {
  log: AuditLog | undefined;
  isOpen: boolean;
  onClose: () => void;
}

export function AuditLogDetailModal({ log, isOpen, onClose }: AuditLogDetailModalProps) {
  if (!log) return null;

  return (
    <Modal isOpen={isOpen} onClose={onClose} title="Audit Log Detail">
      <div className="space-y-4">
        {/* Metadata */}
        <div className="grid grid-cols-2 gap-3 text-sm">
          <div>
            <span className="font-medium text-secondary-700">Timestamp</span>
            <p className="text-secondary-900">
              {formatDateTime(log.timestamp, 'yyyy-MM-dd HH:mm:ss.SSS')}
            </p>
          </div>
          <div>
            <span className="font-medium text-secondary-700">Actor</span>
            <p className="text-secondary-900">{log.actorName}</p>
            <p className="text-xs text-secondary-500">
              {log.actorType} &middot; {log.actorId}
            </p>
          </div>
          <div>
            <span className="font-medium text-secondary-700">Action</span>
            <p>
              <Badge variant="info">{log.action.replace(/_/g, ' ')}</Badge>
            </p>
          </div>
          <div>
            <span className="font-medium text-secondary-700">Object</span>
            <p className="text-secondary-900">
              {log.objectType.replace(/_/g, ' ')}
            </p>
            <p className="text-xs text-secondary-500">
              {log.objectLabel ?? log.objectId}
            </p>
          </div>
          <div>
            <span className="font-medium text-secondary-700">IP Address</span>
            <p className="text-secondary-900">{log.ipAddress}</p>
          </div>
          <div>
            <span className="font-medium text-secondary-700">User Agent</span>
            <p className="max-w-[250px] truncate text-xs text-secondary-600" title={log.userAgent}>
              {log.userAgent}
            </p>
          </div>
        </div>

        {/* State Changes */}
        {(log.beforeState || log.afterState) && (
          <div className="space-y-2">
            <h4 className="text-sm font-semibold text-secondary-900">State Changes</h4>
            <div className="grid grid-cols-1 gap-3 lg:grid-cols-2">
              {log.beforeState && (
                <div>
                  <span className="mb-1 block text-xs font-medium text-secondary-600">Before</span>
                  <pre className="max-h-48 overflow-auto rounded-md bg-secondary-50 p-3 text-xs text-secondary-800">
                    {JSON.stringify(log.beforeState, null, 2)}
                  </pre>
                </div>
              )}
              {log.afterState && (
                <div>
                  <span className="mb-1 block text-xs font-medium text-secondary-600">After</span>
                  <pre className="max-h-48 overflow-auto rounded-md bg-secondary-50 p-3 text-xs text-secondary-800">
                    {JSON.stringify(log.afterState, null, 2)}
                  </pre>
                </div>
              )}
            </div>
          </div>
        )}

        <div className="flex justify-end pt-2">
          <Button variant="ghost" onClick={onClose}>
            Close
          </Button>
        </div>
      </div>
    </Modal>
  );
}
