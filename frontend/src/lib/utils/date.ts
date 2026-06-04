import { format, formatDistanceToNow } from 'date-fns';

export type DateInput = Date | number | string | null | undefined;

export function parseValidDate(value: DateInput): Date | null {
  if (value === null || value === undefined || value === '') {
    return null;
  }

  const date = value instanceof Date ? value : new Date(value);
  return Number.isNaN(date.getTime()) ? null : date;
}

export function formatDate(value: DateInput, pattern = 'dd MMM yyyy', fallback = '-'): string {
  const date = parseValidDate(value);
  return date ? format(date, pattern) : fallback;
}

export function formatDateTime(value: DateInput, pattern = 'dd MMM yyyy HH:mm', fallback = '-'): string {
  return formatDate(value, pattern, fallback);
}

export function formatRelativeDate(value: DateInput, fallback = '-'): string {
  const date = parseValidDate(value);
  return date ? formatDistanceToNow(date, { addSuffix: true }) : fallback;
}

export function formatLocaleDate(
  value: DateInput,
  locale = 'id-ID',
  options?: Intl.DateTimeFormatOptions,
  fallback = '-',
): string {
  const date = parseValidDate(value);
  return date ? date.toLocaleDateString(locale, options) : fallback;
}

export function formatLocaleDateTime(
  value: DateInput,
  locale = 'id-ID',
  options?: Intl.DateTimeFormatOptions,
  fallback = '-',
): string {
  const date = parseValidDate(value);
  return date ? date.toLocaleString(locale, options) : fallback;
}

export function toStartOfDayIso(value: DateInput): string | undefined {
  const date = parseValidDate(value);
  if (!date) return undefined;
  date.setHours(0, 0, 0, 0);
  return date.toISOString();
}

export function toEndOfDayIso(value: DateInput): string | undefined {
  const date = parseValidDate(value);
  if (!date) return undefined;
  date.setHours(23, 59, 59, 999);
  return date.toISOString();
}
