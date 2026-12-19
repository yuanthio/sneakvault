"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useEffect } from "react";
import { useForm } from "react-hook-form";

import { FadeIn } from "@/components/motion/fade-in";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { getErrorMessage } from "@/lib/errors";

import { useChangePasswordMutation, useProfileQuery, useUpdateProfileMutation } from "../hooks";
import {
  changePasswordSchema,
  profileSchema,
  type ChangePasswordValues,
  type ProfileValues,
} from "../schemas";
import { useAuthStore } from "../store";

export function ProfilePanel() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const profileQuery = useProfileQuery(Boolean(accessToken));
  const updateMutation = useUpdateProfileMutation();
  const passwordMutation = useChangePasswordMutation();

  const profileForm = useForm<ProfileValues>({
    resolver: zodResolver(profileSchema),
    defaultValues: { name: "" },
  });
  const passwordForm = useForm<ChangePasswordValues>({
    resolver: zodResolver(changePasswordSchema),
    defaultValues: {
      current_password: "",
      new_password: "",
      confirm_password: "",
    },
  });

  useEffect(() => {
    if (profileQuery.data?.name) {
      profileForm.reset({ name: profileQuery.data.name });
    }
  }, [profileForm, profileQuery.data?.name]);

  const onSaveProfile = profileForm.handleSubmit(async (values) => {
    try {
      await updateMutation.mutateAsync(values);
    } catch {
      // Error surface via mutation.error
    }
  });

  const onChangePassword = passwordForm.handleSubmit(async (values) => {
    try {
      await passwordMutation.mutateAsync(values);
      passwordForm.reset({
        current_password: "",
        new_password: "",
        confirm_password: "",
      });
    } catch {
      // Error surface via mutation.error
    }
  });

  return (
    <div className="mx-auto grid w-full max-w-5xl gap-10 px-6 py-12 sm:px-10 lg:grid-cols-2">
      <FadeIn>
        <p className="text-xs font-semibold uppercase tracking-[0.24em] text-muted-foreground">
          Account
        </p>
        <h1 className="mt-3 font-[family-name:var(--font-display)] text-4xl font-extrabold tracking-tight">
          Profile
        </h1>
        <p className="mt-2 max-w-md text-sm text-muted-foreground">
          Update your display name. Email stays locked to the account you registered with.
        </p>

        {profileQuery.isLoading ? (
          <p className="mt-8 text-sm text-muted-foreground">Loading profile…</p>
        ) : null}
        {profileQuery.isError ? (
          <p className="mt-8 text-sm text-destructive" role="alert">
            {getErrorMessage(profileQuery.error, "Unable to load profile")}
          </p>
        ) : null}

        {profileQuery.data ? (
          <form className="mt-8 space-y-4" onSubmit={onSaveProfile} noValidate>
            <div className="space-y-2">
              <Label htmlFor="profile-name">Name</Label>
              <Input
                id="profile-name"
                autoComplete="name"
                aria-invalid={Boolean(profileForm.formState.errors.name)}
                {...profileForm.register("name")}
              />
              {profileForm.formState.errors.name ? (
                <p className="text-xs text-destructive">{profileForm.formState.errors.name.message}</p>
              ) : null}
            </div>

            <div className="space-y-2">
              <Label htmlFor="profile-email">Email</Label>
              <Input id="profile-email" value={profileQuery.data.email} readOnly disabled />
            </div>

            {updateMutation.isError ? (
              <p className="text-sm text-destructive" role="alert">
                {getErrorMessage(updateMutation.error, "Unable to update profile")}
              </p>
            ) : null}
            {updateMutation.isSuccess ? (
              <p className="text-sm text-muted-foreground">Name updated.</p>
            ) : null}

            <Button type="submit" disabled={updateMutation.isPending}>
              {updateMutation.isPending ? "Saving…" : "Save name"}
            </Button>
          </form>
        ) : null}
      </FadeIn>

      <FadeIn delay={0.08} className="rounded-2xl border border-border/80 bg-white/70 p-5 backdrop-blur-sm">
        <h2 className="font-[family-name:var(--font-display)] text-xl font-bold tracking-tight">
          Change password
        </h2>
        <p className="mt-1 text-sm text-muted-foreground">
          Confirm your current password before setting a new one.
        </p>

        <form className="mt-5 space-y-4" onSubmit={onChangePassword} noValidate>
          <div className="space-y-2">
            <Label htmlFor="current-password">Current password</Label>
            <Input
              id="current-password"
              type="password"
              autoComplete="current-password"
              aria-invalid={Boolean(passwordForm.formState.errors.current_password)}
              {...passwordForm.register("current_password")}
            />
            {passwordForm.formState.errors.current_password ? (
              <p className="text-xs text-destructive">
                {passwordForm.formState.errors.current_password.message}
              </p>
            ) : null}
          </div>

          <div className="space-y-2">
            <Label htmlFor="new-password">New password</Label>
            <Input
              id="new-password"
              type="password"
              autoComplete="new-password"
              aria-invalid={Boolean(passwordForm.formState.errors.new_password)}
              {...passwordForm.register("new_password")}
            />
            {passwordForm.formState.errors.new_password ? (
              <p className="text-xs text-destructive">{passwordForm.formState.errors.new_password.message}</p>
            ) : null}
          </div>

          <div className="space-y-2">
            <Label htmlFor="confirm-password">Confirm new password</Label>
            <Input
              id="confirm-password"
              type="password"
              autoComplete="new-password"
              aria-invalid={Boolean(passwordForm.formState.errors.confirm_password)}
              {...passwordForm.register("confirm_password")}
            />
            {passwordForm.formState.errors.confirm_password ? (
              <p className="text-xs text-destructive">
                {passwordForm.formState.errors.confirm_password.message}
              </p>
            ) : null}
          </div>

          {passwordMutation.isError ? (
            <p className="text-sm text-destructive" role="alert">
              {getErrorMessage(passwordMutation.error, "Unable to change password")}
            </p>
          ) : null}
          {passwordMutation.isSuccess ? (
            <p className="text-sm text-muted-foreground">Password updated.</p>
          ) : null}

          <Button type="submit" disabled={passwordMutation.isPending}>
            {passwordMutation.isPending ? "Updating…" : "Update password"}
          </Button>
        </form>
      </FadeIn>
    </div>
  );
}
