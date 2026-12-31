import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";

import { sizeGuideRows } from "../size-guide";

export function SizeGuide({ availableSizes }: { availableSizes: string[] }) {
  const offered = new Set(availableSizes);
  return (
    <section aria-labelledby="size-guide-heading" className="space-y-3 border-t border-border/70 pt-6">
      <div>
        <h2 id="size-guide-heading" className="text-sm font-medium text-foreground">
          EU size guide
        </h2>
        <p className="mt-1 text-xs leading-relaxed text-muted-foreground">
          Measure the longer foot from heel to toe. If you are between sizes, choose the larger EU size.
          Fit can differ by model.
        </p>
      </div>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>EU</TableHead>
            <TableHead>Foot length</TableHead>
            <TableHead>This pair</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {sizeGuideRows().map((row) => (
            <TableRow key={row.eu}>
              <TableCell className="font-medium">{row.eu}</TableCell>
              <TableCell>{row.footCm} cm</TableCell>
              <TableCell>{offered.has(row.eu) ? "Offered" : "Not offered"}</TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </section>
  );
}
