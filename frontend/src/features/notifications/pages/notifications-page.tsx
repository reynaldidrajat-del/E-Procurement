import { NotificationPreferences } from '../components/notification-preferences';
import { NotificationFullList } from '../components/notification-full-list';

export function NotificationsPage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-secondary-900">Notifications</h1>
        <p className="mt-1 text-sm text-secondary-500">
          View your notifications and manage notification preferences.
        </p>
      </div>

      <NotificationFullList />
      <NotificationPreferences />
    </div>
  );
}
