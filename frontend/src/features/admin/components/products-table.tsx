"use client";

import Link from "next/link";

import { Badge } from "@/components/ui/badge";
import { Button, buttonVariants } from "@/components/ui/button";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { LOW_STOCK_LABEL, productStockStatus } from "@/features/catalog/stock";
import { formatIDR } from "@/lib/format";

import { productDetailPath } from "../list-media";
import type { AdminProductListItem } from "../types";
import { AdminProductThumb } from "./admin-product-thumb";

type ProductsTableProps = {
  products: AdminProductListItem[];
  hiddenCategories: Set<string>;
  stale: boolean;
  busy: boolean;
  onDeactivate: (product: AdminProductListItem) => void;
  onReactivate: (product: AdminProductListItem) => void;
};

export function ProductsTable({
  products,
  hiddenCategories,
  stale,
  busy,
  onDeactivate,
  onReactivate,
}: ProductsTableProps) {
  return (
    <div className={`border border-border bg-white ${stale ? "opacity-60" : ""}`} aria-busy={stale}>
      <Table aria-label="Products" className="min-w-[52rem]">
        <TableHeader>
          <TableRow className="hover:bg-transparent">
            <TableHead>Product</TableHead>
            <TableHead>Category</TableHead>
            <TableHead>Base price</TableHead>
            <TableHead>Stock</TableHead>
            <TableHead>Status</TableHead>
            <TableHead className="text-right">Actions</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {products.map((product) => {
            const detailPath = productDetailPath(product.id);
            const hidden = hiddenCategories.has(product.category_id);
            return (
              <TableRow key={product.id}>
                <TableCell>
                  <div className="flex items-center gap-3">
                    <AdminProductThumb src={product.primary_image} alt="" className="h-14 w-12 shrink-0" />
                    <div className="min-w-0">
                      <p className="font-medium">{product.name}</p>
                      <p className="text-muted-foreground">{product.brand}</p>
                    </div>
                  </div>
                </TableCell>
                <TableCell>
                  <p>{product.category_name}</p>
                  {hidden ? <p className="text-xs text-muted-foreground">Hidden from storefront</p> : null}
                </TableCell>
                <TableCell className="whitespace-nowrap tabular-nums">{formatIDR(product.base_price)}</TableCell>
                <TableCell>
                  <StockCell product={product} />
                </TableCell>
                <TableCell>
                  <Badge variant={product.is_active ? "outline" : "secondary"}>
                    {product.is_active ? "Active" : "Inactive"}
                  </Badge>
                </TableCell>
                <TableCell>
                  <div className="flex justify-end gap-2">
                    {detailPath ? (
                      <Link
                        href={detailPath}
                        aria-label={`Manage ${product.name}`}
                        className={buttonVariants({ variant: "outline", size: "sm" })}
                      >
                        Manage
                      </Link>
                    ) : null}
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      disabled={busy || stale}
                      aria-label={`${product.is_active ? "Deactivate" : "Reactivate"} ${product.name}`}
                      onClick={() => (product.is_active ? onDeactivate(product) : onReactivate(product))}
                    >
                      {product.is_active ? "Deactivate" : "Reactivate"}
                    </Button>
                  </div>
                </TableCell>
              </TableRow>
            );
          })}
        </TableBody>
      </Table>
    </div>
  );
}

function StockCell({ product }: { product: AdminProductListItem }) {
  const stock = productStockStatus(product);
  return (
    <div className="space-y-1 whitespace-nowrap tabular-nums">
      <p>
        {product.total_stock} {product.total_stock === 1 ? "pair" : "pairs"}
      </p>
      {stock ? <p className="text-xs text-muted-foreground">{stock.label}</p> : null}
      {stock?.level === "low" ? (
        <Badge className="bg-[var(--sv-accent)] text-[var(--sv-ink)]">{LOW_STOCK_LABEL}</Badge>
      ) : null}
    </div>
  );
}
