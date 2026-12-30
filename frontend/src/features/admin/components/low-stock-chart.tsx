"use client";

import { Bar, BarChart, CartesianGrid, Cell, LabelList, XAxis, YAxis } from "recharts";

import {
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from "@/components/ui/chart";
import { formatShoeSize } from "@/lib/format";

import { lowStockChartRows, safeNonNegativeInt } from "../dashboard";
import type { LowStockVariant } from "../types";

type LowStockChartProps = {
  variants: LowStockVariant[];
};

const lowStockChartConfig = {
  stock: { label: "Stock", color: "var(--sv-ink)" },
} satisfies ChartConfig;

export function LowStockChart({ variants }: LowStockChartProps) {
  const rows = lowStockChartRows(variants).map((variant) => ({
    key: variant.variant_id,
    label: `${variant.product_name} ${formatShoeSize(variant.size)}`,
    stock: safeNonNegativeInt(variant.stock),
    fill: variant.stock <= 0 ? "var(--destructive)" : "var(--sv-ink)",
  }));

  if (rows.length === 0) {
    return null;
  }

  return (
    <div className="border border-border bg-white p-4">
      <p className="text-xs uppercase tracking-[0.16em] text-muted-foreground">
        Lowest current stock
      </p>
      <ChartContainer config={lowStockChartConfig} className="mt-3 h-[320px] w-full aspect-auto">
        <BarChart
          accessibilityLayer
          data={rows}
          layout="vertical"
          margin={{ left: 8, right: 28 }}
        >
          <CartesianGrid horizontal={false} />
          <XAxis type="number" allowDecimals={false} tickLine={false} axisLine={false} />
          <YAxis
            type="category"
            dataKey="label"
            tickLine={false}
            axisLine={false}
            width={168}
          />
          <ChartTooltip content={<ChartTooltipContent hideLabel />} />
          <Bar dataKey="stock" radius={4} isAnimationActive={false} minPointSize={4}>
            {rows.map((row) => (
              <Cell key={row.key} fill={row.fill} />
            ))}
            <LabelList dataKey="stock" position="right" className="fill-foreground text-xs" />
          </Bar>
        </BarChart>
      </ChartContainer>
      {variants.length > rows.length ? (
        <p className="mt-2 text-xs text-muted-foreground">
          Showing the {rows.length} lowest variants. The full list is below.
        </p>
      ) : null}
    </div>
  );
}
