import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type {
  Notification,
  NotificationPreferencesResponse,
  NotificationPreference,
  UpdatePreferencesRequest,
  MarkReadResponse,
} from '../types';

const NOTIFICATIONS_KEY = 'notifications';
const NOTIFICATION_PREFERENCES_KEY = 'notification-preferences';

type NotificationPreferenceApi = NotificationPreference & {
  inAppEnabled?: boolean | undefined;
  emailEnabled?: boolean | undefined;
};

function normalizePreference(preference: NotificationPreferenceApi): NotificationPreference {
  return {
    eventType: preference.eventType,
    inApp: preference.inApp ?? preference.inAppEnabled ?? false,
    email: preference.email ?? preference.emailEnabled ?? false,
  };
}

function normalizePreferencesResponse(
  response: NotificationPreferencesResponse,
): NotificationPreferencesResponse {
  return {
    preferences: response.preferences.map(normalizePreference),
  };
}

// --- Backend response shape for notifications list ---
interface NotificationListApiResponse {
  notifications: Notification[];
  unread_count: number;
}

// --- Notifications List ---

export function useNotifications() {
  return useQuery({
    queryKey: [NOTIFICATIONS_KEY],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<NotificationListApiResponse>>('/notifications');
      return response.data.data?.notifications ?? [];
    },
    refetchInterval: 30_000, // Refresh every 30 seconds for real-time feel
  });
}

export function useUnreadCount() {
  const { data: notifications } = useNotifications();
  return (notifications ?? []).filter((n) => !n.isRead).length;
}

// --- Mark as Read ---

export function useMarkAsRead() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (notificationId: string) => {
      const response = await apiClient.patch<ApiResponse<MarkReadResponse>>(
        `/notifications/${notificationId}/read`,
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [NOTIFICATIONS_KEY] });
    },
  });
}

// --- Mark All as Read ---

export function useMarkAllAsRead() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async () => {
      await apiClient.patch<ApiResponse<void>>('/notifications/read-all');
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [NOTIFICATIONS_KEY] });
    },
  });
}

// --- Notification Preferences ---

export function useNotificationPreferences() {
  return useQuery({
    queryKey: [NOTIFICATION_PREFERENCES_KEY],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<NotificationPreferencesResponse>>(
        '/notifications/preferences',
      );
      return normalizePreferencesResponse(response.data.data);
    },
  });
}

export function useUpdateNotificationPreferences() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: UpdatePreferencesRequest) => {
      const response = await apiClient.put<ApiResponse<NotificationPreferencesResponse>>(
        '/notifications/preferences',
        {
          preferences: data.preferences.map((p) => ({
            event_type: p.eventType,
            in_app_enabled: p.inApp,
            email_enabled: p.email,
          })),
        },
      );
      return normalizePreferencesResponse(response.data.data);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [NOTIFICATION_PREFERENCES_KEY] });
    },
  });
}
