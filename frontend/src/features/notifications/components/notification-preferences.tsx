import { useEffect, useState } from 'react';
import { Button, Card, CardHeader, CardTitle, CardContent } from '@/components/ui';
import {
  useNotificationPreferences,
  useUpdateNotificationPreferences,
} from '../hooks/use-notifications';
import type { NotificationPreference } from '../types';
import { NOTIFICATION_EVENT_TYPE_OPTIONS } from '../types';

export function NotificationPreferences() {
  const { data: preferencesData, isLoading } = useNotificationPreferences();
  const updatePreferences = useUpdateNotificationPreferences();
  const [localPreferences, setLocalPreferences] = useState<NotificationPreference[]>([]);
  const [isDirty, setIsDirty] = useState(false);

  useEffect(() => {
    if (preferencesData?.preferences) {
      setLocalPreferences(preferencesData.preferences);
    }
  }, [preferencesData]);

  const handleToggle = (eventType: string, channel: 'inApp' | 'email') => {
    setLocalPreferences((prev) =>
      prev.map((p) =>
        p.eventType === eventType ? { ...p, [channel]: !p[channel] } : p,
      ),
    );
    setIsDirty(true);
  };

  const handleSave = () => {
    updatePreferences.mutate(
      { preferences: localPreferences },
      { onSuccess: () => setIsDirty(false) },
    );
  };

  const handleReset = () => {
    if (preferencesData?.preferences) {
      setLocalPreferences(preferencesData.preferences);
      setIsDirty(false);
    }
  };

  if (isLoading) {
    return (
      <Card>
        <CardContent>
          <div className="flex justify-center py-8">
            <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
          </div>
        </CardContent>
      </Card>
    );
  }

  return (
    <Card>
      <CardHeader>
        <div className="flex items-center justify-between">
          <CardTitle>Notification Preferences</CardTitle>
          <div className="flex gap-2">
            {isDirty && (
              <Button variant="ghost" size="sm" onClick={handleReset}>
                Reset
              </Button>
            )}
            <Button
              variant="primary"
              size="sm"
              onClick={handleSave}
              disabled={!isDirty || updatePreferences.isPending}
            >
              {updatePreferences.isPending ? 'Saving...' : 'Save Preferences'}
            </Button>
          </div>
        </div>
      </CardHeader>
      <CardContent>
        <p className="mb-4 text-sm text-secondary-500">
          Configure how you receive notifications for each event type. At least one channel must remain enabled per event type.
        </p>

        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b border-secondary-200">
                <th className="py-3 pr-4 text-left font-medium text-secondary-700">Event Type</th>
                <th className="px-4 py-3 text-center font-medium text-secondary-700">In-App</th>
                <th className="px-4 py-3 text-center font-medium text-secondary-700">Email</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-secondary-100">
              {localPreferences.map((pref) => {
                const option = NOTIFICATION_EVENT_TYPE_OPTIONS.find(
                  (o) => o.value === pref.eventType,
                );
                return (
                  <tr key={pref.eventType} className="hover:bg-secondary-50">
                    <td className="py-3 pr-4 text-secondary-900">
                      {option?.label ?? pref.eventType}
                    </td>
                    <td className="px-4 py-3 text-center">
                      <label className="relative inline-flex cursor-pointer items-center">
                        <input
                          type="checkbox"
                          className="peer sr-only"
                          checked={pref.inApp}
                          onChange={() => handleToggle(pref.eventType, 'inApp')}
                          aria-label={`In-app notifications for ${option?.label ?? pref.eventType}`}
                        />
                        <div className="h-5 w-9 rounded-full bg-secondary-300 after:absolute after:left-[2px] after:top-[2px] after:h-4 after:w-4 after:rounded-full after:bg-white after:transition-all peer-checked:bg-primary-600 peer-checked:after:translate-x-full peer-focus:ring-2 peer-focus:ring-primary-300" />
                      </label>
                    </td>
                    <td className="px-4 py-3 text-center">
                      <label className="relative inline-flex cursor-pointer items-center">
                        <input
                          type="checkbox"
                          className="peer sr-only"
                          checked={pref.email}
                          onChange={() => handleToggle(pref.eventType, 'email')}
                          aria-label={`Email notifications for ${option?.label ?? pref.eventType}`}
                        />
                        <div className="h-5 w-9 rounded-full bg-secondary-300 after:absolute after:left-[2px] after:top-[2px] after:h-4 after:w-4 after:rounded-full after:bg-white after:transition-all peer-checked:bg-primary-600 peer-checked:after:translate-x-full peer-focus:ring-2 peer-focus:ring-primary-300" />
                      </label>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>

        {updatePreferences.isError && (
          <p className="mt-3 text-sm text-danger-600">
            Failed to save preferences. Please try again.
          </p>
        )}
        {updatePreferences.isSuccess && !isDirty && (
          <p className="mt-3 text-sm text-success-600">
            Preferences saved successfully.
          </p>
        )}
      </CardContent>
    </Card>
  );
}
