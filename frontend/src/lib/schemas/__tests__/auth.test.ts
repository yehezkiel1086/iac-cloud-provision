import { describe, expect, it } from "vitest";
import { loginSchema, registerSchema } from "@/lib/schemas/auth";

describe("loginSchema", () => {
  it("accepts valid email and password", () => {
    const res = loginSchema.safeParse({
      email: "user@example.com",
      password: "password123",
    });
    expect(res.success).toBe(true);
  });

  it("rejects invalid email and empty password", () => {
    const res = loginSchema.safeParse({
      email: "not-an-email",
      password: "",
    });
    expect(res.success).toBe(false);
    if (!res.success) {
      const fields = res.error.issues.map((i) => i.path[0]);
      expect(fields).toContain("email");
      expect(fields).toContain("password");
    }
  });
});

describe("registerSchema", () => {
  it("accepts valid registration input", () => {
    const res = registerSchema.safeParse({
      name: "Alice",
      email: "alice@example.com",
      password: "password123",
    });
    expect(res.success).toBe(true);
  });

  it("rejects short password (< 8 chars) and blank name", () => {
    const res = registerSchema.safeParse({
      name: "   ",
      email: "alice@example.com",
      password: "123",
    });
    expect(res.success).toBe(false);
    if (!res.success) {
      const fields = res.error.issues.map((i) => i.path[0]);
      expect(fields).toContain("name");
      expect(fields).toContain("password");
    }
  });
});
