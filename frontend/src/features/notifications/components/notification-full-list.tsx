import { useState } from 'react';
import {
  Badge,
  Button,
  Card,
  CardHeader,
  CardTitle,
  CardContent,
  Select,
} from '@/components/ui';
import type { SelectOption } from '@/components/ui';
import { formatDateTime, formatRelativeDate } from '@/lib/utils';
import { useNotifications, useMarkAsRead, useMarkAllAsRead } from '../hooks/use-notifications';
import type { Notification, NotificationEventType } from '../types';
import { NOTIFICATION_EVENT_TYPE_OPTIONS } from '../types';

const eventTypeSelectOptions: SelectOption[] = [
  { value: 'all', label: 'All event types' },
  ...NOTIFICATION_EVENT_TYPE_OPTIONS.map((o) => ({ value: o.value, label: o.label })),
];

type FilterStatus = 'all' | 'unread' | 'read';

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

export function NotificationFullList() {
  const { data: notifications, isLoading } = useNotifications();
  const markAsRead = useMarkAsRead();
  const markAllAsRead = useMarkAllAsRead();
  const [statusFilter, setStatusFilter] = useState<FilterStatus>('all');
  const [eventFilter, setEventFilter] = useState<string>('all');

  const filtered = (notifications ?? []).filter((n) => {
    if (statusFilter === 'unread' && n.isRead) return false;
    if (statusFilter === 'read' && !n.isRead) return false;
    if (eventFilter !== 'all' && n.eventType !== eventFilter) return false;
    return true;
  });

  const unreadCount = (notifications ?? []).filter((n) => !n.isRead).length;

  return (
    <Card>
      <CardHeader>
        <div className="flex items-center justify-between">
          <CardTitle>
            All Notifications
            {unreadCount > 0 && (
              <span className="ml-2 text-sm font-normal text-secondary-500">
                ({unreadCount} unread)
              </span>
            )}
          </CardTitle>
          {unreadCount > 0 && (
            <Button
              variant="ghost"
              size="sm"
              onClick={() => markAllAsRead.mutate()}
              disabled={markAllAsRead.isPending}
            >
              Mark all as read
            </Button>
          )}
        </div>
      </CardHeader>
      <CardContent>
        {/* Filters */}
        <div className="mb-4 flex flex-wrap gap-3">
          <div className="flex gap-1">
            {(['all', 'unread', 'read'] as const).map((status) => (
              <Button
                key={status}
                variant={statusFilter === status ? 'primary' : 'ghost'}
                size="sm"
                onClick={() => setStatusFilter(status)}
              >
                {status.charAt(0).toUpperCase() + status.slice(1)}
              </Button>
            ))}
          </div>
          <Select
            options={eventTypeSelectOptions}
            value={eventFilter}
            onChange={(e) => setEventFilter(e.target.value)}
            className="w-48"
          />
        </div>

        {/* List */}
        {isLoading ? (
          <div className="flex justify-center py-8">
            <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
          </div>
        ) : filtered.length === 0 ? (
          <div className="py-8 text-center text-secondary-500">
            <p className="text-sm">No notifications match your filters.</p>
          </div>
        ) : (
          <ul role="list" className="divide-y divide-secondary-100">
            {filtered.map((notification) => (
              <NotificationItem
                key={notification.id}
                notification={notification}
                onMarkRead={() => markAsRead.mutate(notification.id)}
                isMarking={markAsRead.isPending}
              />
            ))}
          </ul>
        )}
      </CardContent>
    </Card>
  );
}

interface NotificationItemProps {
  notification: Notification;
  onMarkRead: () => void;
  isMarking: boolean;
}

function NotificationItem({ notification, onMarkRead, isMarking }: NotificationItemProps) {
  return (
    <li
      className={`flex items-start gap-3 px-2 py-3 ${
        !notification.isRead ? 'bg-primary-50/30' : ''
      }`}
    >
      {!notification.isRead && (
        <span className="mt-2 h-2 w-2 flex-shrink-0 rounded-full bg-primary-500" aria-hidden="true" />
      )}
      {notification.isRead && <span className="mt-2 h-2 w-2 flex-shrink-0" />}

      <div className="min-w-0 flex-1">
        <div className="flex items-start justify-between gap-2">
          <div>
            <p className={`text-sm ${!notification.isRead ? 'font-semibold text-secondary-900' : 'text-secondary-700'}`}>
              {notification.title}
            </p>
            <p className="mt-0.5 text-xs text-secondary-500">
              {notification.message}
            </p>
          </div>
          <Badge variant={eventTypeVariant[notification.eventType]} className="flex-shrink-0 text-xs">
            {notification.eventType.replace(/_/g, ' ')}
          </Badge>
        </div>
        <div className="mt-1 flex items-center justify-between">
          <span className="text-xs text-secondary-400" title={formatDateTime(notification.createdAt, 'PPpp')}>
            {formatRelativeDate(notification.createdAt)}
          </span>
          {!notification.isRead && (
            <button
              type="button"
              className="text-xs text-primary-600 hover:text-primary-800"
              onClick={onMarkRead}
              disabled={isMarking}
            >
              Mark as read
            </button>
          )}
        </div>
      </div>
    </li>
  );
}
