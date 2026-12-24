"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useForm } from "react-hook-form";

import { FadeIn } from "@/components/motion/fade-in";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { getErrorMessage } from "@/lib/errors";

import { useForgotPasswordMutation } from "../hooks";
import { forgotPasswordSchema, type ForgotPasswordValues } from "../schemas";

const GENERIC_FORGOT_MESSAGE =
  "If the email is registered, a password reset link has been sent.";

export function ForgotPasswordForm() {
  const forgotMutation = useForgotPasswordMutation();

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<ForgotPasswordValues>({
    resolver: zodResolver(forgotPasswordSchema),
    defaultValues: { email: "" },
  });

  const onSubmit = handleSubmit(async (values) => {
    try {
      await forgotMutation.mutateAsync(values);
    } catch {
      // Error surface via mutation.error
    }
  });

  return (
    <FadeIn className="w-full max-w-md space-y-8">
      <div>
        <p className="text-xs font-semibold uppercase tracking-[0.24em] text-muted-foreground">
          Member
        </p>
        <h1 className="mt-3 font-[family-name:var(--font-display)] text-4xl font-extrabold tracking-tight">
          Forgot password
        </h1>
        <p className="mt-2 text-sm text-muted-foreground">
          Enter the email on your account. We will send a reset link if it is registered.
        </p>
      </div>

      {forgotMutation.isSuccess ? (
        <p className="text-sm text-muted-foreground" role="status">
          {GENERIC_FORGOT_MESSAGE}
        </p>
      ) : (
        <form className="space-y-4" onSubmit={onSubmit} noValidate>
          <div className="space-y-2">
            <Label htmlFor="forgot-email">Email</Label>
            <Input
              id="forgot-email"
              type="email"
              autoComplete="email"
              aria-invalid={Boolean(errors.email)}
              {...register("email")}
            />
            {errors.email ? (
              <p className="text-xs text-destructive">{errors.email.message}</p>
            ) : null}
          </div>

          {forgotMutation.isError ? (
            <p className="text-sm text-destructive" role="alert">
              {getErrorMessage(forgotMutation.error, "Unable to request a reset link")}
            </p>
          ) : null}

          <Button type="submit" size="lg" className="w-full" disabled={forgotMutation.isPending}>
            {forgotMutation.isPending ? "Sending…" : "Send reset link"}
          </Button>
        </form>
      )}

      <p className="text-sm text-muted-foreground">
        Remembered it?{" "}
        <Link href="/login" className="font-medium text-foreground underline-offset-4 hover:underline">
          Sign in
        </Link>
      </p>
    </FadeIn>
  );
}
