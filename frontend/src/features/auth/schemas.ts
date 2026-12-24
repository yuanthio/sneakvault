import { z } from "zod";

export const loginSchema = z.object({
  email: z.email("Enter a valid email"),
  password: z.string().min(8, "Password must be at least 8 characters").max(72),
});

export const registerSchema = z
  .object({
    name: z.string().trim().min(2, "Name is required").max(100),
    email: z.email("Enter a valid email"),
    password: z.string().min(8, "Password must be at least 8 characters").max(72),
    confirmPassword: z.string().min(8, "Confirm your password"),
  })
  .refine((value) => value.password === value.confirmPassword, {
    message: "Passwords do not match",
    path: ["confirmPassword"],
  });

export const profileSchema = z.object({
  name: z.string().trim().min(2, "Name is required").max(100),
});

export const forgotPasswordSchema = z.object({
  email: z.string().trim().pipe(z.email("Enter a valid email")),
});

export const resetPasswordSchema = z
  .object({
    password: z.string().min(8, "Password must be at least 8 characters").max(72),
    confirmPassword: z.string().min(8, "Confirm your password"),
  })
  .refine((value) => value.password === value.confirmPassword, {
    message: "Passwords do not match",
    path: ["confirmPassword"],
  });

export const changePasswordSchema = z
  .object({
    current_password: z.string().min(8, "Current password must be at least 8 characters").max(72),
    new_password: z.string().min(8, "New password must be at least 8 characters").max(72),
    confirm_password: z.string().min(8, "Confirm your new password"),
  })
  .refine((value) => value.new_password === value.confirm_password, {
    message: "Passwords do not match",
    path: ["confirm_password"],
  })
  .refine((value) => value.current_password !== value.new_password, {
    message: "New password must be different from the current password",
    path: ["new_password"],
  });

export const addressSchema = z.object({
  recipient_name: z.string().trim().min(2, "Recipient name is required").max(100),
  phone: z.string().trim().min(8, "Phone is required").max(20),
  street_address: z.string().trim().min(5, "Street address is required").max(255),
  city: z.string().trim().min(2, "City is required").max(100),
  postal_code: z.string().trim().min(3, "Postal code is required").max(20),
  is_default: z.boolean(),
});

export type LoginValues = z.infer<typeof loginSchema>;
export type RegisterValues = z.infer<typeof registerSchema>;
export type AddressValues = z.infer<typeof addressSchema>;
export type ProfileValues = z.infer<typeof profileSchema>;
export type ChangePasswordValues = z.infer<typeof changePasswordSchema>;
export type ForgotPasswordValues = z.infer<typeof forgotPasswordSchema>;
export type ResetPasswordValues = z.infer<typeof resetPasswordSchema>;
