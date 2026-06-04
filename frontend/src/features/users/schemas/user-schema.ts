import { z } from 'zod';

export const createUserSchema = z.object({
  email: z
    .string()
    .min(1, 'Email is required')
    .email('Please enter a valid email address'),
  firstName: z
    .string()
    .min(1, 'First name is required')
    .max(100, 'First name must not exceed 100 characters'),
  lastName: z
    .string()
    .min(1, 'Last name is required')
    .max(100, 'Last name must not exceed 100 characters'),
  password: z
    .string()
    .min(8, 'Password must be at least 8 characters')
    .max(128, 'Password must not exceed 128 characters'),
  userType: z.enum(['internal', 'vendor'], {
    required_error: 'User type is required',
  }),
  vendorId: z.string().optional(),
  status: z.enum(['active', 'inactive', 'suspended'], {
    required_error: 'Status is required',
  }),
  roleIds: z
    .array(z.string())
    .min(1, 'At least one role must be assigned'),
});

export type CreateUserFormValues = z.infer<typeof createUserSchema>;

export const editUserSchema = z.object({
  email: z
    .string()
    .min(1, 'Email is required')
    .email('Please enter a valid email address'),
  firstName: z
    .string()
    .min(1, 'First name is required')
    .max(100, 'First name must not exceed 100 characters'),
  lastName: z
    .string()
    .min(1, 'Last name is required')
    .max(100, 'Last name must not exceed 100 characters'),
  status: z.enum(['active', 'inactive', 'suspended'], {
    required_error: 'Status is required',
  }),
  roleIds: z
    .array(z.string())
    .min(1, 'At least one role must be assigned'),
});

export type EditUserFormValues = z.infer<typeof editUserSchema>;

export const createRoleSchema = z.object({
  name: z
    .string()
    .min(1, 'Role name is required')
    .max(100, 'Role name must not exceed 100 characters'),
  description: z
    .string()
    .max(500, 'Description must not exceed 500 characters')
    .optional(),
  roleType: z.enum(['internal', 'vendor'], {
    required_error: 'Role type is required',
  }),
  permissionIds: z
    .array(z.string())
    .min(1, 'At least one permission must be assigned'),
});

export type CreateRoleFormValues = z.infer<typeof createRoleSchema>;
