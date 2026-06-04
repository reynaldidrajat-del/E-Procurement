// Pages
export { NotificationsPage } from './pages/notifications-page';

// Components
export { NotificationBell } from './components/notification-bell';
export { NotificationList } from './components/notification-list';
export { NotificationFullList } from './components/notification-full-list';
export { NotificationPreferences } from './components/notification-preferences';

// Hooks
export {
  useNotifications,
  useUnreadCount,
  useMarkAsRead,
  useMarkAllAsRead,
  useNotificationPreferences,
  useUpdateNotificationPreferences,
} from './hooks/use-notifications';

// Types
export type {
  NotificationChannel,
  NotificationEventType,
  Notification,
  NotificationPreference,
  NotificationPreferencesResponse,
  UpdatePreferencesRequest,
  MarkReadResponse,
} from './types';

export {
  NOTIFICATION_EVENT_TYPE_OPTIONS,
  MAX_STORED_NOTIFICATIONS,
} from './types';
