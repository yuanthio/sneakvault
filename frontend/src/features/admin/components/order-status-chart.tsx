"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { Bar, BarChart, CartesianGrid, Cell, Pie, PieChart, XAxis, YAxis } from "recharts";

import {
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from "@/components/ui/chart";

import {
  adminOrdersPagePath,
  orderStatusPieRows,
  type OrderStatusChartRow,
} from "../dashboard";
import type { AdminOrderStatus } from "../order-filters";

type OrderStatusChartProps = {
  rows: OrderStatusChartRow[];
};

const statusChartConfig = {
  count: { label: "Orders" },
} satisfies ChartConfig;

export function OrderStatusChart({ rows }: OrderStatusChartProps) {
  const router = useRouter();
  const pieRows = orderStatusPieRows(rows);
  const total = rows.reduce((sum, row) => sum + row.count, 0);

  const openStatus = (status: AdminOrderStatus) => {
    router.push(adminOrdersPagePath({ status }));
  };

  return (
    <section className="space-y-4">
      <div>
        <h2 className="font-[family-name:var(--font-display)] text-2xl font-bold">Orders by status</h2>
        <p className="mt-1 text-sm text-muted-foreground">
          All-time counts. Click a status to filter the order list.
        </p>
      </div>

      <div className="grid gap-4 lg:grid-cols-[1.4fr_1fr]">
        <div className="border border-border bg-white p-4">
          <p className="text-xs uppercase tracking-[0.16em] text-muted-foreground">Count by status</p>
          <ChartContainer config={statusChartConfig} className="mt-3 h-[280px] w-full aspect-auto">
            <BarChart accessibilityLayer data={rows}>
              <CartesianGrid vertical={false} />
              <XAxis
                dataKey="label"
                tickLine={false}
                axisLine={false}
                interval={0}
                angle={-28}
                textAnchor="end"
                height={72}
              />
              <YAxis allowDecimals={false} tickLine={false} axisLine={false} width={32} />
              <ChartTooltip content={<ChartTooltipContent hideLabel />} />
              <Bar dataKey="count" radius={4} isAnimationActive={false}>
                {rows.map((row) => (
                  <Cell
                    key={row.status}
                    fill={row.fill}
                    cursor="pointer"
                    onClick={() => openStatus(row.status)}
                  />
                ))}
              </Bar>
            </BarChart>
          </ChartContainer>
        </div>

        <div className="border border-border bg-white p-4">
          <p className="text-xs uppercase tracking-[0.16em] text-muted-foreground">Share of orders</p>
          {pieRows.length === 0 ? (
            <p className="mt-8 text-sm text-muted-foreground">No orders have been placed yet.</p>
          ) : (
            <>
              <ChartContainer config={statusChartConfig} className="mt-3 h-[240px] w-full aspect-auto">
                <PieChart accessibilityLayer>
                  <ChartTooltip content={<ChartTooltipContent nameKey="label" hideLabel />} />
                  <Pie
                    data={pieRows}
                    dataKey="count"
                    nameKey="label"
                    innerRadius={52}
                    isAnimationActive={false}
                  >
                    {pieRows.map((row) => (
                      <Cell
                        key={row.status}
                        fill={row.fill}
                        cursor="pointer"
                        onClick={() => openStatus(row.status)}
                      />
                    ))}
                  </Pie>
                </PieChart>
              </ChartContainer>
              <ul className="mt-3 flex flex-wrap gap-x-3 gap-y-2">
                {pieRows.map((row) => (
                  <li key={row.status}>
                    <button
                      type="button"
                      className="inline-flex items-center gap-1.5 text-xs text-muted-foreground hover:text-foreground"
                      onClick={() => openStatus(row.status)}
                    >
                      <span
                        className="h-2 w-2 shrink-0"
                        style={{ backgroundColor: row.fill }}
                        aria-hidden="true"
                      />
                      {row.label} {row.count}
                    </button>
                  </li>
                ))}
              </ul>
            </>
          )}
        </div>
      </div>

      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        {rows.map((row) => (
          <Link
            key={row.status}
            href={adminOrdersPagePath({ status: row.status })}
            className="border border-border bg-white p-4 transition-colors hover:border-[var(--sv-ink)]"
          >
            <p className="text-xs uppercase tracking-[0.16em] text-muted-foreground">{row.label}</p>
            <p className="mt-2 font-[family-name:var(--font-display)] text-2xl font-bold tabular-nums">
              {row.count}
            </p>
          </Link>
        ))}
      </div>
      {total === 0 ? (
        <p className="text-sm text-muted-foreground">No orders have been placed yet.</p>
      ) : null}
    </section>
  );
}
