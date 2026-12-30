"use client";

import { useState } from "react";
import { toast } from "sonner";

import { FadeIn } from "@/components/motion/fade-in";
import { Button } from "@/components/ui/button";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Skeleton } from "@/components/ui/skeleton";
import { getErrorMessage } from "@/lib/errors";

import { deleteAddressConfirmCopy } from "../address-confirm";
import { useAddressesQuery, useDeleteAddressMutation, useSetDefaultAddressMutation } from "../hooks";
import { useAuthStore } from "../store";
import type { Address } from "../types";
import { AddressForm } from "./address-form";
import { AddressList } from "./address-list";

export function AddressesPanel() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const addressesQuery = useAddressesQuery(Boolean(accessToken));
  const deleteMutation = useDeleteAddressMutation();
  const defaultMutation = useSetDefaultAddressMutation();
  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<Address | null>(null);
  const [pendingDelete, setPendingDelete] = useState<Address | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);

  const busyId = deleteMutation.isPending
    ? deleteMutation.variables ?? null
    : defaultMutation.isPending
      ? defaultMutation.variables ?? null
      : null;

  const deleteCopy = pendingDelete ? deleteAddressConfirmCopy(pendingDelete.recipient_name) : null;

  const openCreate = () => {
    setEditing(null);
    setFormOpen(true);
  };

  const openEdit = (address: Address) => {
    setEditing(address);
    setFormOpen(true);
  };

  const closeForm = () => {
    setFormOpen(false);
    setEditing(null);
  };

  const onDelete = async () => {
    if (!pendingDelete) {
      return;
    }
    setActionError(null);
    try {
      await deleteMutation.mutateAsync(pendingDelete.id);
      toast.success("Address deleted");
      if (editing?.id === pendingDelete.id) {
        closeForm();
      }
      setPendingDelete(null);
    } catch (error) {
      const message = getErrorMessage(error, "Unable to delete address");
      setActionError(message);
      toast.error(message);
    }
  };

  const onSetDefault = async (address: Address) => {
    setActionError(null);
    try {
      await defaultMutation.mutateAsync(address.id);
      toast.success("Primary address updated");
    } catch (error) {
      const message = getErrorMessage(error, "Unable to set primary address");
      setActionError(message);
      toast.error(message);
    }
  };

  return (
    <div className="mx-auto w-full max-w-5xl px-6 py-12 sm:px-10">
      <FadeIn>
        <p className="text-xs font-semibold uppercase tracking-[0.24em] text-muted-foreground">
          Account
        </p>
        <div className="mt-3 flex flex-wrap items-end justify-between gap-4">
          <div>
            <h1 className="font-[family-name:var(--font-display)] text-4xl font-bold tracking-tight">
              Shipping addresses
            </h1>
            <p className="mt-2 max-w-md text-sm text-muted-foreground">
              Add a delivery destination and mark one as primary for checkout.
            </p>
          </div>
          <Button type="button" onClick={openCreate}>
            Add address
          </Button>
        </div>

        <div className="mt-8">
          {addressesQuery.isLoading ? (
            <div className="space-y-3" aria-busy="true" aria-label="Loading addresses">
              <Skeleton className="h-28 w-full" />
              <Skeleton className="h-28 w-full" />
            </div>
          ) : null}
          {addressesQuery.isError ? (
            <p className="text-sm text-destructive" role="alert">
              {getErrorMessage(addressesQuery.error, "Unable to load addresses")}
            </p>
          ) : null}
          {actionError ? (
            <p className="mb-3 text-sm text-destructive" role="alert">
              {actionError}
            </p>
          ) : null}
          {addressesQuery.data && addressesQuery.data.length === 0 ? (
            <div className="border border-dashed border-border px-6 py-12 text-center">
              <p className="font-[family-name:var(--font-display)] text-xl font-bold">No addresses yet</p>
              <p className="mt-2 text-sm text-muted-foreground">
                Add a shipping address before you check out.
              </p>
              <Button type="button" className="mt-5" onClick={openCreate}>
                Add address
              </Button>
            </div>
          ) : null}
          {addressesQuery.data && addressesQuery.data.length > 0 ? (
            <AddressList
              addresses={addressesQuery.data}
              manageable
              busyId={busyId}
              onEdit={openEdit}
              onDelete={setPendingDelete}
              onSetDefault={(address) => {
                void onSetDefault(address);
              }}
            />
          ) : null}
        </div>
      </FadeIn>

      <Dialog
        open={formOpen}
        onOpenChange={(open) => {
          if (!open) {
            closeForm();
          }
        }}
      >
        <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-lg">
          <DialogHeader>
            <DialogTitle>{editing ? "Edit address" : "Add address"}</DialogTitle>
            <DialogDescription>
              {editing
                ? "Changes apply to this saved destination only."
                : "Saved to your member account only."}
            </DialogDescription>
          </DialogHeader>
          <AddressForm
            address={editing}
            onSaved={() => {
              toast.success("Address updated");
              closeForm();
            }}
            onCreated={() => {
              toast.success("Address saved");
              closeForm();
            }}
            onCancel={closeForm}
          />
        </DialogContent>
      </Dialog>

      <AlertDialog
        open={Boolean(pendingDelete)}
        onOpenChange={(open) => {
          if (!open && !deleteMutation.isPending) {
            setPendingDelete(null);
          }
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{deleteCopy?.title ?? "Delete this address?"}</AlertDialogTitle>
            <AlertDialogDescription>{deleteCopy?.description ?? ""}</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={deleteMutation.isPending}>Cancel</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive"
              disabled={deleteMutation.isPending || !pendingDelete}
              onClick={(event) => {
                event.preventDefault();
                if (deleteMutation.isPending || !pendingDelete) {
                  return;
                }
                void onDelete();
              }}
            >
              {deleteMutation.isPending ? "Deleting…" : (deleteCopy?.confirmLabel ?? "Delete address")}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
