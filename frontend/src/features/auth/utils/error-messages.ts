import { AxiosError } from 'axios';
import type { ApiResponse } from '@/types';

export function getApiErrorMessage(error: unknown): string {
  if (error instanceof AxiosError) {
    const data = error.response?.data as ApiResponse<unknown> | undefined;

    if (data?.message) {
      return data.message;
    }

    if (error.response?.status === 401) {
      return 'Invalid username/email or password.';
    }

    if (error.response?.status === 423) {
      return 'Account is temporarily locked. Please try again later.';
    }

    if (error.response?.status === 429) {
      return 'Too many attempts. Please wait before trying again.';
    }

    if (error.response?.status === 403) {
      return 'You do not have permission to perform this action.';
    }

    if (!error.response) {
      return 'Unable to connect to the server. Please check your connection.';
    }
  }

  return 'An unexpected error occurred. Please try again.';
}
