import { useMutation } from '@tanstack/react-query';
import { useNavigate } from 'react-router-dom';
import { apiClient } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type { Vendor, RegisterVendorRequest } from '../types';

export function useRegisterVendor() {
  const navigate = useNavigate();

  return useMutation({
    mutationFn: async (data: RegisterVendorRequest) => {
      const response = await apiClient.post<ApiResponse<Vendor>>(
        '/vendors/register',
        {
          vendor_name: data.vendorName,
          company_email: data.companyEmail,
          password: data.password,
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      navigate('/login', { state: { message: 'Registration successful! Please login with your credentials.' } });
    },
  });
}

export function useVerifyEmail() {
  const navigate = useNavigate();

  return useMutation({
    mutationFn: async ({ vendorId, token }: { vendorId: string; token: string }) => {
      const response = await apiClient.post<ApiResponse<Vendor>>(
        `/vendors/${vendorId}/verify-email`,
        { token },
      );
      return response.data.data;
    },
    onSuccess: () => {
      navigate('/vendor-portal/profile');
    },
  });
}
