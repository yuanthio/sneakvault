import { describe, expect, it } from "vitest";
import { addressSchema, loginSchema, registerSchema } from "./schemas";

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

describe("addressSchema", () => {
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
