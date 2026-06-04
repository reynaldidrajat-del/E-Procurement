import { Card, CardHeader, CardTitle, CardContent, Badge } from '@/components/ui';
import { formatLocaleDateTime } from '@/lib/utils';
import { useInvoiceNotifications } from '../hooks/use-invoices';
import { INVOICE_STATUS_LABELS, INVOICE_STATUS_VARIANTS } from '../types';
import type { InvoiceNotification } from '../types';

interface InvoiceNotificationsProps {
  onViewInvoice?: ((invoiceId: string) => void) | undefined;
}

function NotificationItem({
  notification,
  onView,
}: {
  notification: InvoiceNotification;
  onView?: ((invoiceId: string) => void) | undefined;
}) {
  return (
    <div
      className={`flex items-start gap-3 rounded-md border p-3 ${
        notification.read
          ? 'border-secondary-200 bg-white'
          : 'border-primary-200 bg-primary-50'
      }`}
    >
      <div className="flex-1 space-y-1">
        <div className="flex items-center gap-2">
          <span className="text-sm font-medium text-secondary-900">
            {notification.invoiceNumber}
          </span>
          {!notification.read && (
            <span className="h-2 w-2 rounded-full bg-primary-500" />
          )}
        </div>
        <p className="text-sm text-secondary-600">{notification.message}</p>
        <div className="flex items-center gap-2">
          {notification.previousStatus && (
            <>
              <Badge variant={INVOICE_STATUS_VARIANTS[notification.previousStatus]} >
                {INVOICE_STATUS_LABELS[notification.previousStatus]}
              </Badge>
              <span className="text-xs text-secondary-400">→</span>
            </>
          )}
          <Badge variant={INVOICE_STATUS_VARIANTS[notification.newStatus]}>
            {INVOICE_STATUS_LABELS[notification.newStatus]}
          </Badge>
        </div>
        <p className="text-xs text-secondary-400">
          {formatLocaleDateTime(notification.createdAt)}
        </p>
      </div>
      {onView && (
        <button
          type="button"
          onClick={() => onView(notification.invoiceId)}
          className="shrink-0 text-xs font-medium text-primary-600 hover:text-primary-700"
        >
          View
        </button>
      )}
    </div>
  );
}

export function InvoiceNotifications({ onViewInvoice }: InvoiceNotificationsProps) {
  const { data: notifications, isLoading } = useInvoiceNotifications();

  const unreadCount = notifications?.filter((n) => !n.read).length ?? 0;

  return (
    <Card>
      <CardHeader>
        <div className="flex items-center justify-between">
          <CardTitle>Invoice Notifications</CardTitle>
          {unreadCount > 0 && (
            <Badge variant="info">{unreadCount} new</Badge>
          )}
        </div>
      </CardHeader>
      <CardContent>
        {isLoading ? (
          <div className="flex justify-center py-4">
            <div className="h-5 w-5 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
          </div>
        ) : notifications && notifications.length > 0 ? (
          <div className="space-y-2">
            {notifications.map((notification) => (
              <NotificationItem
                key={notification.id}
                notification={notification}
                onView={onViewInvoice}
              />
            ))}
          </div>
        ) : (
          <p className="text-center text-sm text-secondary-500">
            No invoice notifications.
          </p>
        )}
      </CardContent>
    </Card>
  );
}
