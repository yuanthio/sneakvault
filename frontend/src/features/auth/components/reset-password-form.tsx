"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";

import { FadeIn } from "@/components/motion/fade-in";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { getErrorMessage, isUncertainNetworkError } from "@/lib/errors";

import { useResetPasswordMutation } from "../hooks";
import {
  clearPersistedResetToken,
  markPasswordResetComplete,
  resolveResetToken,
  stripResetTokenFromUrl,
} from "../reset-session";
import { resetPasswordSchema, type ResetPasswordValues } from "../schemas";

const RESET_RETRY_HINT =
  "If you already saved a new password, sign in with it. Otherwise request a new reset link.";

export function ResetPasswordForm() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const resetMutation = useResetPasswordMutation();
  const [token, setToken] = useState("");
  const [tokenReady, setTokenReady] = useState(false);

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<ResetPasswordValues>({
    resolver: zodResolver(resetPasswordSchema),
    defaultValues: {
      password: "",
      confirmPassword: "",
    },
  });

  useEffect(() => {
    const resolved = resolveResetToken(searchParams.toString());
    stripResetTokenFromUrl();
    setToken(resolved);
    setTokenReady(true);
  }, [searchParams]);

  const onSubmit = handleSubmit(async (values) => {
    try {
      await resetMutation.mutateAsync({ token, values });
      clearPersistedResetToken();
      markPasswordResetComplete();
      router.replace("/login");
    } catch (error) {
      const message = getErrorMessage(error, "");
      if (message.includes("invalid or expired")) {
        clearPersistedResetToken();
      }
    }
  });

  const resetError = resetMutation.error;
  const showRetryHint =
    resetMutation.isError &&
    (isUncertainNetworkError(resetError) ||
      getErrorMessage(resetError, "").includes("invalid or expired"));

  return (
    <FadeIn className="w-full max-w-md space-y-8">
      <div>
        <p className="text-xs font-semibold uppercase tracking-[0.24em] text-muted-foreground">
          Member
        </p>
        <h1 className="mt-3 font-[family-name:var(--font-display)] text-4xl font-extrabold tracking-tight">
          Choose a new password
        </h1>
        <p className="mt-2 text-sm text-muted-foreground">
          This link can be used once and expires 30 minutes after it is sent.
        </p>
      </div>

      {!tokenReady ? (
        <p className="text-sm text-muted-foreground">Checking reset link…</p>
      ) : !token ? (
        <p className="text-sm text-destructive" role="alert">
          This reset link is missing or invalid. Request a new one from the forgot password page.
        </p>
      ) : (
        <form className="space-y-4" onSubmit={onSubmit} noValidate>
          <div className="space-y-2">
            <Label htmlFor="reset-password">New password</Label>
            <Input
              id="reset-password"
              type="password"
              autoComplete="new-password"
              aria-invalid={Boolean(errors.password)}
              {...register("password")}
            />
            {errors.password ? (
              <p className="text-xs text-destructive">{errors.password.message}</p>
            ) : null}
          </div>

          <div className="space-y-2">
            <Label htmlFor="reset-confirm">Confirm new password</Label>
            <Input
              id="reset-confirm"
              type="password"
              autoComplete="new-password"
              aria-invalid={Boolean(errors.confirmPassword)}
              {...register("confirmPassword")}
            />
            {errors.confirmPassword ? (
              <p className="text-xs text-destructive">{errors.confirmPassword.message}</p>
            ) : null}
          </div>

          {resetMutation.isError ? (
            <div className="space-y-2" role="alert">
              <p className="text-sm text-destructive">
                {isUncertainNetworkError(resetError)
                  ? "The reset request timed out or lost connection."
                  : getErrorMessage(resetError, "Unable to reset password")}
              </p>
              {showRetryHint ? (
                <p className="text-sm text-muted-foreground">
                  {RESET_RETRY_HINT}{" "}
                  <Link href="/login" className="font-medium text-foreground underline-offset-4 hover:underline">
                    Sign in
                  </Link>
                </p>
              ) : null}
            </div>
          ) : null}

          <Button type="submit" size="lg" className="w-full" disabled={resetMutation.isPending}>
            {resetMutation.isPending ? "Saving…" : "Save new password"}
          </Button>
        </form>
      )}

      <p className="text-sm text-muted-foreground">
        Need a new link?{" "}
        <Link
          href="/forgot-password"
          className="font-medium text-foreground underline-offset-4 hover:underline"
        >
          Request another reset
        </Link>
      </p>
    </FadeIn>
  );
}
