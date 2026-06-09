import { z } from 'zod';

const boqCategoryEnum = z.enum(
  ['labor', 'material', 'equipment', 'subcontract', 'other'],
  { required_error: 'Category is required' }
);

export const createBOQLineSchema = z.object({
  masterMaterialId: z
    .string()
    .uuid('Master material is required'),
  itemDescription: z
    .string()
    .min(1, 'Item description is required')
    .max(500, 'Item description must not exceed 500 characters'),
  category: boqCategoryEnum,
  quantity: z
    .number({
      required_error: 'Quantity is required',
      invalid_type_error: 'Quantity must be a number',
    })
    .gt(0, 'Quantity must be greater than zero'),
  unit: z
    .string()
    .min(1, 'Unit is required')
    .max(20, 'Unit must not exceed 20 characters'),
  unitPrice: z
    .number({
      required_error: 'Unit price is required',
      invalid_type_error: 'Unit price must be a number',
    })
    .gte(0, 'Unit price must be zero or greater'),
});

export type CreateBOQLineFormValues = z.infer<typeof createBOQLineSchema>;

export const updateBOQLineSchema = createBOQLineSchema.partial();

export type UpdateBOQLineFormValues = z.infer<typeof updateBOQLineSchema>;
