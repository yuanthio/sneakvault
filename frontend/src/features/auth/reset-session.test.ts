import { beforeEach, describe, expect, it } from "vitest";

import {
  clearPasswordResetComplete,
  clearPersistedResetToken,
  markPasswordResetComplete,
  peekPasswordResetComplete,
  persistResetToken,
  readPersistedResetToken,
  readResetTokenFromSearch,
  resolveResetToken,
} from "./reset-session";

const memory = new Map<string, string>();

beforeEach(() => {
  memory.clear();
  Object.defineProperty(globalThis, "window", {
    configurable: true,
    value: {
      sessionStorage: {
        getItem: (key: string) => memory.get(key) ?? null,
        setItem: (key: string, value: string) => {
          memory.set(key, value);
        },
        removeItem: (key: string) => {
          memory.delete(key);
        },
      },
    },
  });
});

describe("reset session helpers", () => {
  it("reads a trimmed token from the query string", () => {
    expect(readResetTokenFromSearch("?token=abc123")).toBe("abc123");
    expect(readResetTokenFromSearch("token=%20xyz%20")).toBe("xyz");
    expect(readResetTokenFromSearch("")).toBe("");
  });

  it("keeps the token in session storage after the URL is cleaned", () => {
    persistResetToken("one-time-token");
    expect(readPersistedResetToken()).toBe("one-time-token");
    expect(resolveResetToken("")).toBe("one-time-token");
    clearPersistedResetToken();
    expect(readPersistedResetToken()).toBe("");
  });

  it("marks reset completion without using a public query flag", () => {
    expect(peekPasswordResetComplete()).toBe(false);
    markPasswordResetComplete();
    expect(peekPasswordResetComplete()).toBe(true);
    clearPasswordResetComplete();
    expect(peekPasswordResetComplete()).toBe(false);
  });
});
