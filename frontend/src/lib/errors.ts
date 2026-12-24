import axios from "axios";

export type ApiErrorShape = {
  success?: boolean;
  error?: {
    code?: string;
    message?: string;
  };
  message?: string;
};

export function getErrorMessage(error: unknown, fallback = "Something went wrong"): string {
  if (axios.isAxiosError(error)) {
    const data = error.response?.data as ApiErrorShape | undefined;
    if (data?.error?.message) {
      return data.error.message;
    }
    if (typeof data?.message === "string" && data.message.trim()) {
      return data.message;
    }
    if (error.message) {
      return error.message;
    }
  }

  if (error instanceof Error && error.message) {
    return error.message;
  }

  return fallback;
}

export function getErrorCode(error: unknown): string | undefined {
  if (!axios.isAxiosError(error)) {
    return undefined;
  }
  const data = error.response?.data as ApiErrorShape | undefined;
  return data?.error?.code;
}

export function isUncertainNetworkError(error: unknown): boolean {
  if (!axios.isAxiosError(error)) {
    return false;
  }
  return error.code === "ECONNABORTED" || error.code === "ERR_NETWORK" || !error.response;
}
