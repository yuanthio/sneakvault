"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";
import { toast } from "sonner";

import { FadeIn } from "@/components/motion/fade-in";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { PageControls } from "@/components/ui/page-controls";
import { Textarea } from "@/components/ui/textarea";
import { useAuthStore } from "@/features/auth";
import {
  adminRefundActions,
  approveReturnSchema,
  manualReferenceSchema,
  parseAdminReturnStatus,
  receiveReturnSchema,
  refundStatusLabel,
  rejectReturnSchema,
  returnStatusLabel,
  RETURN_STATUSES,
  type ReturnRequest,
} from "@/features/orders";
import { getErrorMessage } from "@/lib/errors";
import { formatIDR, formatShoeSize } from "@/lib/format";

import {
  useAdminReturnsQuery,
  useDecideAdminReturnMutation,
  useManualAdminRefundMutation,
  useReceiveAdminReturnMutation,
  useRetryAdminRefundMutation,
} from "../hooks";
import { AdminListSkeleton } from "./admin-list-skeleton";
import { ConfirmActionDialog } from "./confirm-action-dialog";
import type { ConfirmCopy } from "../confirm";

type PendingAction =
  | { kind: "approve"; request: ReturnRequest; note: string }
  | { kind: "reject"; request: ReturnRequest; note: string }
  | { kind: "receive"; request: ReturnRequest; flags: Record<string, boolean> }
  | { kind: "retry"; request: ReturnRequest }
  | { kind: "manual-switch"; request: ReturnRequest }
  | { kind: "manual-complete"; request: ReturnRequest; reference: string };

export function ReturnsAdmin() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const accessToken = useAuthStore((state) => state.accessToken);
  const user = useAuthStore((state) => state.user);
  const isAdmin = Boolean(accessToken) && user?.role === "admin";
  const status = parseAdminReturnStatus(searchParams.get("status"));
  const [page, setPage] = useState(1);
  const returnsQuery = useAdminReturnsQuery(status, page, isAdmin);

  useEffect(() => {
    setPage(1);
  }, [status]);
  const decideMutation = useDecideAdminReturnMutation();
  const receiveMutation = useReceiveAdminReturnMutation();
  const retryMutation = useRetryAdminRefundMutation();
  const manualMutation = useManualAdminRefundMutation();
  const [pending, setPending] = useState<PendingAction | null>(null);
  const busy =
    decideMutation.isPending ||
    receiveMutation.isPending ||
    retryMutation.isPending ||
    manualMutation.isPending;

  const confirmCopy = pending ? confirmCopyFor(pending) : null;

  const runPending = async () => {
    if (!pending) {
      return;
    }
    try {
      if (pending.kind === "approve") {
        await decideMutation.mutateAsync({
          id: pending.request.id,
          payload: { status: "APPROVED", admin_note: pending.note },
        });
        toast.success("Return approved. The member can send the shoes back.");
      } else if (pending.kind === "reject") {
        await decideMutation.mutateAsync({
          id: pending.request.id,
          payload: { status: "REJECTED", admin_note: pending.note },
        });
        toast.success("Return rejected. Stock and refunds were not changed.");
      } else if (pending.kind === "receive") {
        await receiveMutation.mutateAsync({
          id: pending.request.id,
          items: pending.request.items.map((item) => ({
            return_item_id: item.id,
            is_resellable: pending.flags[item.id] === true,
          })),
        });
        toast.success("Goods received. Stock and refund were processed once.");
      } else if (pending.kind === "retry") {
        await retryMutation.mutateAsync(pending.request.id);
        toast.success("Refund retry submitted.");
      } else if (pending.kind === "manual-switch") {
        await manualMutation.mutateAsync({ id: pending.request.id });
        toast.success("Refund switched to a manual transfer.");
      } else {
        await manualMutation.mutateAsync({
          id: pending.request.id,
          manualReference: pending.reference,
        });
        toast.success("Manual refund marked complete.");
      }
      setPending(null);
    } catch (error) {
      toast.error(getErrorMessage(error, "Unable to update this return"));
      setPending(null);
      void returnsQuery.refetch();
    }
  };

  return (
    <div className="mx-auto w-full max-w-6xl space-y-8">
      <FadeIn>
        <h1 className="font-[family-name:var(--font-display)] text-4xl font-bold tracking-tight">Returns</h1>
        <p className="mt-2 max-w-2xl text-sm text-muted-foreground">
          Approve or reject a request, then mark the shoes received. Stock and refunds happen only
          after receipt, and only once.
        </p>
      </FadeIn>

      <div className="flex flex-wrap gap-2">
        <FilterButton
          active={!status}
          label="All"
          onClick={() => {
            setPage(1);
            router.replace("/admin/returns");
          }}
        />
        {RETURN_STATUSES.map((value) => (
          <FilterButton
            key={value}
            active={status === value}
            label={returnStatusLabel(value)}
            onClick={() => {
              setPage(1);
              router.replace(`/admin/returns?status=${value}`);
            }}
          />
        ))}
      </div>

      {returnsQuery.isLoading ? <AdminListSkeleton /> : null}
      {returnsQuery.isError ? (
        <p className="text-sm text-destructive">{getErrorMessage(returnsQuery.error)}</p>
      ) : null}

      <div className="space-y-4">
        {(returnsQuery.data?.items ?? []).map((request) => (
          <ReturnQueueCard
            key={request.id}
            request={request}
            busy={busy}
            onApprove={(note) => setPending({ kind: "approve", request, note })}
            onReject={(note) => setPending({ kind: "reject", request, note })}
            onReceive={(flags) => setPending({ kind: "receive", request, flags })}
            onRetry={() => setPending({ kind: "retry", request })}
            onSwitchManual={() => setPending({ kind: "manual-switch", request })}
            onCompleteManual={(reference) => setPending({ kind: "manual-complete", request, reference })}
          />
        ))}
      </div>

      {returnsQuery.data && returnsQuery.data.items.length === 0 ? (
        <p className="text-sm text-muted-foreground">No return requests in this queue.</p>
      ) : null}

      {returnsQuery.data?.meta ? (
        <PageControls
          page={returnsQuery.data.meta.page}
          totalPages={returnsQuery.data.meta.total_pages}
          onPageChange={setPage}
        />
      ) : null}

      <ConfirmActionDialog
        open={pending !== null}
        copy={confirmCopy}
        pending={busy}
        onOpenChange={(open) => {
          if (!open && !busy) {
            setPending(null);
          }
        }}
        onConfirm={() => void runPending()}
      />
    </div>
  );
}

function FilterButton({
  active,
  label,
  onClick,
}: {
  active: boolean;
  label: string;
  onClick: () => void;
}) {
  return (
    <Button type="button" variant={active ? "default" : "outline"} onClick={onClick}>
      {label}
    </Button>
  );
}

function ReturnQueueCard({
  request,
  busy,
  onApprove,
  onReject,
  onReceive,
  onRetry,
  onSwitchManual,
  onCompleteManual,
}: {
  request: ReturnRequest;
  busy: boolean;
  onApprove: (note: string) => void;
  onReject: (note: string) => void;
  onReceive: (flags: Record<string, boolean>) => void;
  onRetry: () => void;
  onSwitchManual: () => void;
  onCompleteManual: (reference: string) => void;
}) {
  const [note, setNote] = useState("");
  const [reference, setReference] = useState("");
  const [flags, setFlags] = useState<Record<string, boolean | undefined>>({});
  const [localError, setLocalError] = useState<string | null>(null);
  const refundActions = adminRefundActions(request.refund);

  return (
    <article className="space-y-4 border border-border bg-white p-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <p className="font-medium">
            {request.type === "EXCHANGE" ? "Size exchange" : "Return"} · {returnStatusLabel(request.status)}
          </p>
          <Link
            href={`/admin/orders/${encodeURIComponent(request.order_number)}`}
            className="text-sm text-muted-foreground underline-offset-4 hover:underline"
          >
            {request.order_number}
          </Link>
        </div>
        {request.refund ? (
          <p className="text-sm font-semibold tabular-nums">
            {formatIDR(request.refund.amount)} · {refundStatusLabel(request.refund.status)}
          </p>
        ) : null}
      </div>

      <p className="text-sm text-muted-foreground">{request.reason}</p>
      <ul className="space-y-1 text-sm">
        {request.items.map((item) => (
          <li key={item.id}>
            {item.product_name} · {formatShoeSize(item.size)} · qty {item.quantity}
            {item.exchange_size ? ` → ${formatShoeSize(item.exchange_size)}` : ""}
            {item.is_resellable === true ? " · resellable" : null}
            {item.is_resellable === false ? " · not resellable" : null}
          </li>
        ))}
      </ul>
      {request.admin_note ? <p className="text-sm">Note: {request.admin_note}</p> : null}
      {request.refund?.failure_reason ? (
        <p className="text-sm text-destructive">{request.refund.failure_reason}</p>
      ) : null}
      {request.refund?.status === "PROCESSING" ? (
        <p className="text-sm text-muted-foreground">
          This refund is still being confirmed. Do not retry it or switch it to a manual transfer.
        </p>
      ) : null}

      {request.status === "PENDING" || request.status === "APPROVED" ? (
        <div className="space-y-2">
          <Label htmlFor={`return-note-${request.id}`}>Admin note</Label>
          <Textarea
            id={`return-note-${request.id}`}
            value={note}
            onChange={(event) => setNote(event.target.value)}
          />
        </div>
      ) : null}

      {request.status === "APPROVED" ? (
        <div className="space-y-2">
          <p className="text-sm font-medium">Mark each received item</p>
          {request.items.map((item) => (
            <fieldset key={item.id} className="flex flex-wrap gap-4 text-sm">
              <legend className="sr-only">
                {item.product_name} {item.size}
              </legend>
              <label className="flex items-center gap-2">
                <input
                  type="radio"
                  name={`resellable-${item.id}`}
                  checked={flags[item.id] === true}
                  onChange={() => setFlags((current) => ({ ...current, [item.id]: true }))}
                />
                Resellable
              </label>
              <label className="flex items-center gap-2">
                <input
                  type="radio"
                  name={`resellable-${item.id}`}
                  checked={flags[item.id] === false}
                  onChange={() => setFlags((current) => ({ ...current, [item.id]: false }))}
                />
                Not resellable
              </label>
            </fieldset>
          ))}
        </div>
      ) : null}

      {refundActions.canCompleteManual ? (
        <div className="space-y-2">
          <Label htmlFor={`manual-ref-${request.id}`}>Transfer reference</Label>
          <Input
            id={`manual-ref-${request.id}`}
            value={reference}
            maxLength={64}
            onChange={(event) => setReference(event.target.value)}
          />
        </div>
      ) : null}

      {localError ? (
        <p className="text-sm text-destructive" role="alert">
          {localError}
        </p>
      ) : null}

      <div className="flex flex-wrap gap-2">
        {request.status === "PENDING" ? (
          <Button
            type="button"
            disabled={busy}
            onClick={() => {
              const parsed = approveReturnSchema.safeParse({ admin_note: note });
              if (!parsed.success) {
                setLocalError(parsed.error.issues[0]?.message ?? "Check the note");
                return;
              }
              setLocalError(null);
              onApprove(parsed.data.admin_note);
            }}
          >
            Approve
          </Button>
        ) : null}
        {request.status === "PENDING" || request.status === "APPROVED" ? (
          <Button
            type="button"
            variant="outline"
            disabled={busy}
            onClick={() => {
              const parsed = rejectReturnSchema.safeParse({ admin_note: note });
              if (!parsed.success) {
                setLocalError(parsed.error.issues[0]?.message ?? "A rejection note is required");
                return;
              }
              setLocalError(null);
              onReject(parsed.data.admin_note);
            }}
          >
            Reject
          </Button>
        ) : null}
        {request.status === "APPROVED" ? (
          <Button
            type="button"
            disabled={busy}
            onClick={() => {
              const items = request.items.map((item) => ({
                return_item_id: item.id,
                is_resellable: flags[item.id],
              }));
              if (items.some((item) => typeof item.is_resellable !== "boolean")) {
                setLocalError("Mark every item as resellable or not.");
                return;
              }
              const parsed = receiveReturnSchema.safeParse({ items });
              if (!parsed.success) {
                setLocalError(parsed.error.issues[0]?.message ?? "Check the received items");
                return;
              }
              setLocalError(null);
              onReceive(
                Object.fromEntries(parsed.data.items.map((item) => [item.return_item_id, item.is_resellable])),
              );
            }}
          >
            Mark received
          </Button>
        ) : null}
        {refundActions.canRetry ? (
          <Button type="button" disabled={busy} onClick={onRetry}>
            Retry refund
          </Button>
        ) : null}
        {refundActions.canSwitchToManual ? (
          <Button type="button" variant="outline" disabled={busy} onClick={onSwitchManual}>
            Switch to manual
          </Button>
        ) : null}
        {refundActions.canCompleteManual ? (
          <Button
            type="button"
            disabled={busy}
            onClick={() => {
              const parsed = manualReferenceSchema.safeParse({ manual_reference: reference });
              if (!parsed.success) {
                setLocalError(parsed.error.issues[0]?.message ?? "Enter the transfer reference");
                return;
              }
              setLocalError(null);
              onCompleteManual(parsed.data.manual_reference);
            }}
          >
            Mark transfer complete
          </Button>
        ) : null}
      </div>
    </article>
  );
}

function confirmCopyFor(action: PendingAction): ConfirmCopy {
  switch (action.kind) {
    case "approve":
      return {
        title: "Approve this return?",
        description: "The member can send the shoes back. Stock and refunds stay unchanged until receipt.",
        confirmLabel: "Approve return",
      };
    case "reject":
      return {
        title: "Reject this return?",
        description: "The request closes with your note. Stock and refunds are not changed.",
        confirmLabel: "Reject return",
      };
    case "receive":
      return {
        title: "Mark these shoes received?",
        description:
          "Resellable pairs return to stock, a size exchange takes replacement stock, and any refund starts. This runs once.",
        confirmLabel: "Receive goods",
      };
    case "retry":
      return {
        title: "Retry this refund?",
        description: "The store asks Midtrans again only after confirming the previous refund key was not accepted.",
        confirmLabel: "Retry refund",
      };
    case "manual-switch":
      return {
        title: "Switch this refund to a manual transfer?",
        description: "Use this only after Midtrans confirmed the failed refund was not paid.",
        confirmLabel: "Switch to manual",
      };
    case "manual-complete":
      return {
        title: "Record this manual transfer?",
        description: "Enter the transfer reference only after the buyer has been paid outside the app.",
        confirmLabel: "Mark transfer complete",
      };
  }
}
