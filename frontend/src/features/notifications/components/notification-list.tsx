import { Badge, Button } from '@/components/ui';
import { formatRelativeDate } from '@/lib/utils';
import { useMarkAsRead, useMarkAllAsRead } from '../hooks/use-notifications';
import type { Notification, NotificationEventType } from '../types';

interface NotificationListProps {
  notifications: Notification[];
  onClose: () => void;
}

const eventTypeVariant: Record<NotificationEventType, 'info' | 'warning' | 'danger' | 'success' | 'default'> = {
  approval_pending: 'warning',
  approval_completed: 'success',
  rfq_invitation: 'info',
  bid_deadline_reminder: 'danger',
  document_expiry: 'warning',
  payment_status_change: 'info',
  po_acknowledgment: 'info',
  contract_milestone: 'default',
  escalation: 'danger',
  vendor_status_change: 'warning',
};

const eventTypeIcon: Record<NotificationEventType, string> = {
  approval_pending: '📋',
  approval_completed: '✅',
  rfq_invitation: '📨',
  bid_deadline_reminder: '⏰',
  document_expiry: '📄',
  payment_status_change: '💰',
  po_acknowledgment: '📦',
  contract_milestone: '🏁',
  escalation: '🚨',
  vendor_status_change: '🏢',
};

export function NotificationList({ notifications, onClose }: NotificationListProps) {
  const markAsRead = useMarkAsRead();
  const markAllAsRead = useMarkAllAsRead();

  const unreadCount = notifications.filter((n) => !n.isRead).length;

  const handleMarkAsRead = (notificationId: string) => {
    markAsRead.mutate(notificationId);
  };

  const handleMarkAllAsRead = () => {
    markAllAsRead.mutate();
  };

  return (
    <div className="flex max-h-[480px] flex-col">
      {/* Header */}
      <div className="flex items-center justify-between border-b border-secondary-200 px-4 py-3">
        <h3 className="text-sm font-semibold text-secondary-900">
          Notifications
          {unreadCount > 0 && (
            <span className="ml-2 text-xs font-normal text-secondary-500">
              ({unreadCount} unread)
            </span>
          )}
        </h3>
        <div className="flex items-center gap-2">
          {unreadCount > 0 && (
            <Button
              variant="ghost"
              size="sm"
              onClick={handleMarkAllAsRead}
              disabled={markAllAsRead.isPending}
            >
              Mark all read
            </Button>
          )}
          <button
            type="button"
            className="text-secondary-400 hover:text-secondary-600"
            onClick={onClose}
            aria-label="Close notifications"
          >
            <svg className="h-4 w-4" fill="none" viewBox="0 0 24 24" strokeWidth={2} stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>
      </div>

      {/* Notification Items */}
      <div className="flex-1 overflow-y-auto">
        {notifications.length === 0 ? (
          <div className="flex flex-col items-center justify-center py-8 text-secondary-500">
            <svg className="mb-2 h-8 w-8" fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" d="M14.857 17.082a23.848 23.848 0 005.454-1.31A8.967 8.967 0 0118 9.75v-.7V9A6 6 0 006 9v.75a8.967 8.967 0 01-2.312 6.022c1.733.64 3.56 1.085 5.455 1.31m5.714 0a24.255 24.255 0 01-5.714 0m5.714 0a3 3 0 11-5.714 0" />
            </svg>
            <p className="text-sm">No notifications</p>
          </div>
        ) : (
          <ul role="list" className="divide-y divide-secondary-100">
            {notifications.map((notification) => (
              <li
                key={notification.id}
                className={`relative px-4 py-3 transition-colors hover:bg-secondary-50 ${
                  !notification.isRead ? 'bg-primary-50/50' : ''
                }`}
              >
                <div className="flex gap-3">
                  <span className="flex-shrink-0 text-lg" aria-hidden="true">
                    {eventTypeIcon[notification.eventType]}
                  </span>
                  <div className="min-w-0 flex-1">
                    <div className="flex items-start justify-between gap-2">
                      <p className={`text-sm ${!notification.isRead ? 'font-semibold text-secondary-900' : 'text-secondary-700'}`}>
                        {notification.title}
                      </p>
                      <Badge variant={eventTypeVariant[notification.eventType]} className="flex-shrink-0 text-xs">
                        {notification.eventType.replace(/_/g, ' ')}
                      </Badge>
                    </div>
                    <p className="mt-0.5 text-xs text-secondary-500 line-clamp-2">
                      {notification.message}
                    </p>
                    <div className="mt-1 flex items-center justify-between">
                      <span className="text-xs text-secondary-400">
                        {formatRelativeDate(notification.createdAt)}
                      </span>
                      {!notification.isRead && (
                        <button
                          type="button"
                          className="text-xs text-primary-600 hover:text-primary-800"
                          onClick={() => handleMarkAsRead(notification.id)}
                          disabled={markAsRead.isPending}
                        >
                          Mark read
                        </button>
                      )}
                    </div>
                  </div>
                </div>
                {!notification.isRead && (
                  <span className="absolute left-1.5 top-1/2 h-2 w-2 -translate-y-1/2 rounded-full bg-primary-500" aria-hidden="true" />
                )}
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  );
}
