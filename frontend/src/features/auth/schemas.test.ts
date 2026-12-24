import { describe, expect, it } from "vitest";
import {
  addressSchema,
  changePasswordSchema,
  forgotPasswordSchema,
  loginSchema,
  profileSchema,
  registerSchema,
  resetPasswordSchema,
} from "./schemas";

describe("loginSchema", () => {
  it("accepts a valid payload", () => {
    const parsed = loginSchema.safeParse({
      email: "ada@example.com",
      password: "secret123",
    });
    expect(parsed.success).toBe(true);
  });

  it("rejects short passwords and invalid emails", () => {
    const parsed = loginSchema.safeParse({
      email: "not-an-email",
      password: "short",
    });
    expect(parsed.success).toBe(false);
  });
});

describe("registerSchema", () => {
  it("requires matching passwords", () => {
    const mismatch = registerSchema.safeParse({
      name: "Ada Member",
      email: "ada@example.com",
      password: "secret123",
      confirmPassword: "secret999",
    });
    expect(mismatch.success).toBe(false);

    const match = registerSchema.safeParse({
      name: "Ada Member",
      email: "ada@example.com",
      password: "secret123",
      confirmPassword: "secret123",
    });
    expect(match.success).toBe(true);
  });
});

describe("profileSchema", () => {
  it("accepts a valid display name", () => {
    const parsed = profileSchema.safeParse({ name: "Ada Member" });
    expect(parsed.success).toBe(true);
  });

  it("rejects a short name", () => {
    const parsed = profileSchema.safeParse({ name: "A" });
    expect(parsed.success).toBe(false);
  });
});

describe("forgotPasswordSchema", () => {
  it("accepts a valid email", () => {
    const parsed = forgotPasswordSchema.safeParse({ email: "ada@example.com" });
    expect(parsed.success).toBe(true);
  });

  it("trims surrounding spaces before validating email", () => {
    const parsed = forgotPasswordSchema.safeParse({ email: "  ada@example.com  " });
    expect(parsed.success).toBe(true);
    if (parsed.success) {
      expect(parsed.data.email).toBe("ada@example.com");
    }
  });

  it("rejects an invalid email", () => {
    const parsed = forgotPasswordSchema.safeParse({ email: "not-an-email" });
    expect(parsed.success).toBe(false);
  });
});

describe("resetPasswordSchema", () => {
  it("accepts a matching new password", () => {
    const parsed = resetPasswordSchema.safeParse({
      password: "newsecret1",
      confirmPassword: "newsecret1",
    });
    expect(parsed.success).toBe(true);
  });

  it("rejects a short password or mismatch", () => {
    const shortPassword = resetPasswordSchema.safeParse({
      password: "short",
      confirmPassword: "short",
    });
    expect(shortPassword.success).toBe(false);

    const mismatch = resetPasswordSchema.safeParse({
      password: "newsecret1",
      confirmPassword: "newsecret2",
    });
    expect(mismatch.success).toBe(false);
  });
});

describe("changePasswordSchema", () => {
  it("accepts a matching new password", () => {
    const parsed = changePasswordSchema.safeParse({
      current_password: "secret123",
      new_password: "newsecret1",
      confirm_password: "newsecret1",
    });
    expect(parsed.success).toBe(true);
  });

  it("rejects mismatched or unchanged passwords", () => {
    const mismatch = changePasswordSchema.safeParse({
      current_password: "secret123",
      new_password: "newsecret1",
      confirm_password: "newsecret2",
    });
    expect(mismatch.success).toBe(false);

    const unchanged = changePasswordSchema.safeParse({
      current_password: "secret123",
      new_password: "secret123",
      confirm_password: "secret123",
    });
    expect(unchanged.success).toBe(false);
  });
});

describe("addressSchema", () => {
  it("accepts an edited shipping address payload", () => {
    const parsed = addressSchema.safeParse({
      recipient_name: "Ada Updated",
      phone: "08129876543",
      street_address: "Jl. Thamrin No. 8",
      city: "Jakarta",
      postal_code: "10310",
      is_default: false,
    });
    expect(parsed.success).toBe(true);
  });

  it("accepts a complete shipping address", () => {
    const parsed = addressSchema.safeParse({
      recipient_name: "Ada Lovelace",
      phone: "08123456789",
      street_address: "Jl. Merdeka No. 1",
      city: "Jakarta",
      postal_code: "10110",
      is_default: true,
    });
    expect(parsed.success).toBe(true);
  });

  it("rejects empty city", () => {
    const parsed = addressSchema.safeParse({
      recipient_name: "Ada",
      phone: "08123456789",
      street_address: "Jl. Merdeka No. 1",
      city: " ",
      postal_code: "10110",
      is_default: false,
    });
    expect(parsed.success).toBe(false);
  });
});
