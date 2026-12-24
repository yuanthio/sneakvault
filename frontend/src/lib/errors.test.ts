import { AxiosError } from "axios";
import { describe, expect, it } from "vitest";

import { isUncertainNetworkError } from "./errors";

describe("isUncertainNetworkError", () => {
  it("treats timeouts and missing responses as uncertain", () => {
    const timeout = new AxiosError("timeout of 15000ms exceeded");
    timeout.code = "ECONNABORTED";
    expect(isUncertainNetworkError(timeout)).toBe(true);

    const network = new AxiosError("Network Error");
    network.code = "ERR_NETWORK";
    expect(isUncertainNetworkError(network)).toBe(true);
  });

  it("does not treat API validation errors as uncertain", () => {
    const validation = new AxiosError("Request failed");
    validation.response = {
      data: { success: false, error: { message: "reset token is invalid or expired" } },
      status: 400,
      statusText: "Bad Request",
      headers: {},
      config: validation.config ?? { headers: {} as never },
    };
    expect(isUncertainNetworkError(validation)).toBe(false);
    expect(isUncertainNetworkError(new Error("nope"))).toBe(false);
  });
});
