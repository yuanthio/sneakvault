"use client";

import { useQueries } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import { toast } from "sonner";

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
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { catalogKeys, getProductBySlug } from "@/features/catalog";
import { useAuthStore } from "@/features/auth";
import { getErrorMessage } from "@/lib/errors";
import { formatIDR, formatShoeSize } from "@/lib/format";

import { useCreateOrderReturnMutation, useOrderReturnsQuery } from "../hooks";
import {
  buildCreateReturnPayload,
  canRequestReturn,
  createReturnSchema,
  eligibleExchangeVariants,
  refundStatusLabel,
  remainingReturnQuantity,
  returnStatusLabel,
  returnWindowOpen,
  type CreateReturnItemPayload,
  type CreateReturnPayload,
  type ReturnRequest,
  type ReturnType,
} from "../returns";
import type { OrderItem } from "../types";

type OrderReturnPanelProps = {
  orderNumber: string;
  deliveredAt?: string | null;
  items: OrderItem[];
};

type DraftItem = {
  selected: boolean;
  quantity: number;
  exchangeVariantId: string;
};

export function OrderReturnPanel({ orderNumber, deliveredAt, items }: OrderReturnPanelProps) {
  const accessToken = useAuthStore((state) => state.accessToken);
  const returnsQuery = useOrderReturnsQuery(orderNumber, Boolean(accessToken));
  const createMutation = useCreateOrderReturnMutation(orderNumber);
  const returns = returnsQuery.data ?? [];
  const itemsHaveIds = items.every((item) => Boolean(item.id));
  const windowOpen = returnWindowOpen(deliveredAt);
  const canRequest =
    itemsHaveIds &&
    canRequestReturn({
      status: "DELIVERED",
      deliveredAt,
      items: items.map((item) => ({ id: item.id ?? "", quantity: item.quantity })),
      returns,
    });

  return (
    <section className="space-y-4">
      <div>
        <h2 className="font-[family-name:var(--font-display)] text-xl font-bold">Returns</h2>
        <p className="mt-1 text-sm text-muted-foreground">
          A return or size exchange can be requested for 7 days after delivery. The order stays
          delivered. Refunds exclude shipping and are calculated by the store after the shoes arrive.
        </p>
      </div>

      {returnsQuery.isLoading ? <p className="text-sm text-muted-foreground">Loading return requests…</p> : null}
      {returnsQuery.isError ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(returnsQuery.error, "Unable to load return requests")}
        </p>
      ) : null}

      {returns.length > 0 ? (
        <ul className="space-y-3">
          {returns.map((request) => (
            <li key={request.id}>
              <ReturnStatusCard request={request} />
            </li>
          ))}
        </ul>
      ) : null}

      {!itemsHaveIds ? (
        <p className="text-sm text-destructive" role="alert">
          Reload this order before requesting a return. Item references are missing.
        </p>
      ) : null}

      {itemsHaveIds && !windowOpen ? (
        <p className="text-sm text-muted-foreground">The 7-day return window for this order has closed.</p>
      ) : null}

      {canRequest && returnsQuery.isSuccess ? (
        <ReturnRequestForm
          items={items}
          returns={returns}
          pending={createMutation.isPending}
          onSubmit={async (payload) => {
            await createMutation.mutateAsync(payload);
          }}
        />
      ) : null}
    </section>
  );
}

function ReturnStatusCard({ request }: { request: ReturnRequest }) {
  return (
    <article className="space-y-2 rounded-xl border border-border/80 px-4 py-3 text-sm">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="font-medium">{request.type === "EXCHANGE" ? "Size exchange" : "Return"}</p>
        <p className="text-muted-foreground">{returnStatusLabel(request.status)}</p>
      </div>
      <p className="text-muted-foreground">{request.reason}</p>
      <ul className="space-y-1">
        {request.items.map((item) => (
          <li key={item.id}>
            {item.product_name} · {formatShoeSize(item.size)} · qty {item.quantity}
            {item.exchange_size ? ` → ${formatShoeSize(item.exchange_size)}` : ""}
            {item.refund_amount > 0 ? ` · ${formatIDR(item.refund_amount)}` : ""}
          </li>
        ))}
      </ul>
      {request.admin_note ? <p>Store note: {request.admin_note}</p> : null}
      {request.refund ? (
        <p>
          Refund {formatIDR(request.refund.amount)} · {refundStatusLabel(request.refund.status)}
          {request.refund.manual_reference ? ` · ${request.refund.manual_reference}` : ""}
        </p>
      ) : null}
      {request.refund?.status === "PROCESSING" ? (
        <p className="text-muted-foreground">
          The refund is still being confirmed. This request cannot be switched to a manual transfer yet.
        </p>
      ) : null}
      {request.refund?.failure_reason ? (
        <p className="text-destructive">{request.refund.failure_reason}</p>
      ) : null}
    </article>
  );
}

function ReturnRequestForm({
  items,
  returns,
  pending,
  onSubmit,
}: {
  items: OrderItem[];
  returns: ReturnRequest[];
  pending: boolean;
  onSubmit: (payload: CreateReturnPayload) => Promise<void>;
}) {
  const [type, setType] = useState<ReturnType>("RETURN");
  const [reason, setReason] = useState("");
  const [drafts, setDrafts] = useState<Record<string, DraftItem>>({});
  const [formError, setFormError] = useState<string | null>(null);
  const [confirmOpen, setConfirmOpen] = useState(false);

  const returnable = items.filter((item) => remainingReturnQuantity({ id: item.id ?? "", quantity: item.quantity }, returns) > 0);
  const selected = returnable.filter((item) => drafts[item.id ?? ""]?.selected);
  const exchangeSlugs = useMemo(() => {
    if (type !== "EXCHANGE") {
      return [];
    }
    return [...new Set(selected.map((item) => item.product_slug).filter(Boolean))];
  }, [selected, type]);

  const productQueries = useQueries({
    queries: exchangeSlugs.map((slug) => ({
      queryKey: catalogKeys.product(slug),
      queryFn: () => getProductBySlug(slug),
      staleTime: 60_000,
    })),
  });
  const productsBySlug = new Map(
    exchangeSlugs.map((slug, index) => [slug, productQueries[index]?.data] as const),
  );

  const updateDraft = (itemId: string, patch: Partial<DraftItem>) => {
    setDrafts((current) => {
      const previous = current[itemId] ?? { selected: false, quantity: 1, exchangeVariantId: "" };
      return { ...current, [itemId]: { ...previous, ...patch } };
    });
  };

  const buildPayload = () => {
    const payloadItems: CreateReturnItemPayload[] = selected.map((item) => {
      const draft = drafts[item.id ?? ""];
      const remaining = remainingReturnQuantity({ id: item.id ?? "", quantity: item.quantity }, returns);
      const quantity = Math.min(Math.max(1, draft?.quantity ?? 1), remaining);
      const row: CreateReturnItemPayload = {
        order_item_id: item.id ?? "",
        quantity,
      };
      if (type === "EXCHANGE") {
        row.exchange_variant_id = draft?.exchangeVariantId;
      }
      return row;
    });
    return buildCreateReturnPayload({ type, reason, items: payloadItems });
  };

  const requestConfirm = () => {
    setFormError(null);
    const payloadItems: CreateReturnItemPayload[] = selected.map((item) => {
      const draft = drafts[item.id ?? ""];
      return {
        order_item_id: item.id ?? "",
        quantity: draft?.quantity ?? 1,
        exchange_variant_id: type === "EXCHANGE" ? draft?.exchangeVariantId : undefined,
      };
    });
    const parsed = createReturnSchema.safeParse({ type, reason, items: payloadItems });
    if (!parsed.success) {
      setFormError(parsed.error.issues[0]?.message ?? "Check the return form");
      return;
    }
    for (const item of selected) {
      const remaining = remainingReturnQuantity({ id: item.id ?? "", quantity: item.quantity }, returns);
      const quantity = drafts[item.id ?? ""]?.quantity ?? 1;
      if (quantity > remaining) {
        setFormError("Quantity cannot exceed the remaining returnable amount.");
        return;
      }
    }
    setConfirmOpen(true);
  };

  const submit = async () => {
    setFormError(null);
    try {
      await onSubmit(buildPayload());
      setConfirmOpen(false);
      setReason("");
      setDrafts({});
      toast.success("Return request submitted.");
    } catch (error) {
      setConfirmOpen(false);
      setFormError(getErrorMessage(error, "Unable to submit this return request"));
    }
  };

  return (
    <form
      className="space-y-4 rounded-xl border border-border/80 px-4 py-4"
      onSubmit={(event) => {
        event.preventDefault();
        requestConfirm();
      }}
    >
      <div className="space-y-2">
        <Label htmlFor="return-type">Request type</Label>
        <select
          id="return-type"
          className="h-9 w-full rounded-lg border border-input bg-transparent px-2.5 text-sm"
          value={type}
          onChange={(event) => setType(event.target.value as ReturnType)}
        >
          <option value="RETURN">Return for refund</option>
          <option value="EXCHANGE">Exchange size</option>
        </select>
      </div>

      <div className="space-y-2">
        <Label htmlFor="return-reason">Reason</Label>
        <Textarea
          id="return-reason"
          value={reason}
          maxLength={500}
          onChange={(event) => setReason(event.target.value)}
        />
      </div>

      <ul className="space-y-3">
        {returnable.map((item) => {
          const itemId = item.id ?? "";
          const remaining = remainingReturnQuantity({ id: itemId, quantity: item.quantity }, returns);
          const draft = drafts[itemId] ?? { selected: false, quantity: 1, exchangeVariantId: "" };
          const product = productsBySlug.get(item.product_slug);
          const replacements =
            type === "EXCHANGE" && product
              ? eligibleExchangeVariants(product.variants, item.product_variant_id, item.unit_price, draft.quantity)
              : [];
          return (
            <li key={itemId} className="space-y-2 rounded-lg border border-border/70 px-3 py-3">
              <label className="flex items-start gap-2 text-sm">
                <input
                  type="checkbox"
                  checked={draft.selected}
                  onChange={(event) => updateDraft(itemId, { selected: event.target.checked, quantity: 1 })}
                />
                <span>
                  {item.product_name} · {formatShoeSize(item.size)} · {remaining} left to request
                </span>
              </label>
              {draft.selected ? (
                <div className="grid gap-2 sm:grid-cols-2">
                  <div className="space-y-1">
                    <Label htmlFor={`return-qty-${itemId}`}>Quantity</Label>
                    <Input
                      id={`return-qty-${itemId}`}
                      type="number"
                      min={1}
                      max={remaining}
                      value={draft.quantity}
                      onChange={(event) =>
                        updateDraft(itemId, { quantity: Number(event.target.value) || 1, exchangeVariantId: "" })
                      }
                    />
                  </div>
                  {type === "EXCHANGE" ? (
                    <div className="space-y-1">
                      <Label htmlFor={`return-size-${itemId}`}>Replacement size</Label>
                      <select
                        id={`return-size-${itemId}`}
                        className="h-9 w-full rounded-lg border border-input bg-transparent px-2.5 text-sm"
                        value={draft.exchangeVariantId}
                        onChange={(event) => updateDraft(itemId, { exchangeVariantId: event.target.value })}
                      >
                        <option value="">Select a size</option>
                        {replacements.map((variant) => (
                          <option key={variant.id} value={variant.id}>
                            {formatShoeSize(variant.size)} · {variant.stock} left
                          </option>
                        ))}
                      </select>
                      {productQueries.some((query) => query.isError) ? (
                        <p className="text-xs text-destructive">Replacement sizes could not be loaded.</p>
                      ) : null}
                      {product && replacements.length === 0 ? (
                        <p className="text-xs text-muted-foreground">
                          No other size is available at the same price.
                        </p>
                      ) : null}
                    </div>
                  ) : null}
                </div>
              ) : null}
            </li>
          );
        })}
      </ul>

      {formError ? (
        <p className="text-sm text-destructive" role="alert">
          {formError}
        </p>
      ) : null}

      <Button type="submit" disabled={pending}>
        {pending ? "Submitting…" : "Submit request"}
      </Button>

      <AlertDialog open={confirmOpen} onOpenChange={(open) => !pending && setConfirmOpen(open)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Submit this {type === "EXCHANGE" ? "size exchange" : "return"}?</AlertDialogTitle>
            <AlertDialogDescription>
              The store reviews the request before you send the shoes back. Stock and any refund wait
              until the shoes are received. The refund amount is calculated by the store, not this form.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={pending}>Keep editing</AlertDialogCancel>
            <AlertDialogAction
              disabled={pending}
              onClick={(event) => {
                event.preventDefault();
                void submit();
              }}
            >
              {pending ? "Submitting…" : "Submit request"}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </form>
  );
}
