"use client";

import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";

import { adminCategoryLabel, selectedCategoryLabel } from "../category-label";
import type { AdminCategory } from "../types";

type CategorySelectProps = {
  id: string;
  value: string;
  categories: AdminCategory[] | undefined;
  disabled?: boolean;
  onChange: (value: string) => void;
};

export function CategorySelect({
  id,
  value,
  categories,
  disabled,
  onChange,
}: CategorySelectProps) {
  return (
    <Select
      value={value || null}
      onValueChange={(next) => onChange(typeof next === "string" ? next : "")}
      disabled={disabled}
    >
      <SelectTrigger id={id} className="w-full">
        <SelectValue placeholder="Select category">
          {(selected) => {
            if (typeof selected !== "string" || selected.trim() === "") {
              return "Select category";
            }
            return selectedCategoryLabel(selected, categories) ?? "Selected category";
          }}
        </SelectValue>
      </SelectTrigger>
      <SelectContent>
        {categories?.map((category) => (
          <SelectItem key={category.id} value={category.id}>
            {adminCategoryLabel(category)}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
