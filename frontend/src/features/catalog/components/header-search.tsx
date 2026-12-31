"use client";

import { CircleNotch, MagnifyingGlass, X } from "@phosphor-icons/react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { FormEvent, useEffect, useId, useRef, useState, useTransition } from "react";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";

import { CATALOG_SEARCH_MAX_LENGTH } from "../filters";
import {
  createHeaderSearchController,
  headerSearchQuery,
  type HeaderSearchController,
} from "../header-search";

export function HeaderSearch({ className }: { className?: string }) {
  const router = useRouter();
  const pathname = usePathname();
  const search = useSearchParams().toString();
  const inputID = useId();
  const formRef = useRef<HTMLFormElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const composingRef = useRef(false);
  const controllerRef = useRef<HeaderSearchController | null>(null);
  const [searching, startSearch] = useTransition();
  const [query, setQuery] = useState(() => headerSearchQuery({ pathname, search }));

  useEffect(() => {
    const controller = createHeaderSearchController({
      location: { pathname: window.location.pathname, search: window.location.search },
      reset: setQuery,
      navigate: ({ href, mode }) => {
        startSearch(() => {
          if (mode === "replace") {
            router.replace(href, { scroll: false });
          } else {
            router.push(href);
          }
        });
      },
    });
    controllerRef.current = controller;

    // A pending search must not override a link the user clicks right after typing.
    const onClick = (event: MouseEvent) => {
      if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) {
        return;
      }
      const link = event.target instanceof Element ? event.target.closest("a[href]") : null;
      if (link && link.getAttribute("target") !== "_blank" && !formRef.current?.contains(link)) {
        controller.abandon();
      }
    };
    document.addEventListener("click", onClick, true);

    return () => {
      controller.cancel();
      controllerRef.current = null;
      document.removeEventListener("click", onClick, true);
    };
  }, [router]);

  useEffect(() => {
    controllerRef.current?.sync({ pathname, search });
  }, [pathname, search]);

  // Declared after the sync effect so a landed navigation is recognised first.
  useEffect(() => {
    if (!searching) {
      controllerRef.current?.settle();
    }
  }, [searching]);

  const onChange = (value: string) => {
    setQuery(value);
    if (!composingRef.current) {
      controllerRef.current?.edit(value);
    }
  };

  const onSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!composingRef.current) {
      controllerRef.current?.submit(query);
    }
  };

  const onClear = () => {
    setQuery("");
    controllerRef.current?.clear();
    inputRef.current?.focus();
  };

  return (
    <form
      ref={formRef}
      action="/catalog"
      method="get"
      role="search"
      aria-busy={searching}
      className={cn("relative min-w-0", className)}
      onSubmit={onSubmit}
    >
      <label htmlFor={inputID} className="sr-only">
        Search catalog
      </label>
      <span
        aria-hidden="true"
        className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground"
      >
        {searching ? (
          <CircleNotch size={16} weight="bold" className="motion-safe:animate-spin" />
        ) : (
          <MagnifyingGlass size={16} weight="bold" />
        )}
      </span>
      <Input
        ref={inputRef}
        id={inputID}
        name="q"
        type="search"
        enterKeyHint="search"
        value={query}
        maxLength={CATALOG_SEARCH_MAX_LENGTH}
        placeholder="Search name, brand, SKU, or description"
        autoComplete="off"
        className="h-9 bg-background pl-9 pr-9 focus-visible:bg-white [&::-webkit-search-cancel-button]:appearance-none"
        onChange={(event) => onChange(event.target.value)}
        onCompositionStart={() => {
          composingRef.current = true;
          controllerRef.current?.cancel();
        }}
        onCompositionEnd={(event) => {
          composingRef.current = false;
          onChange(event.currentTarget.value);
        }}
      />
      {query ? (
        <Button
          type="button"
          variant="ghost"
          size="icon-xs"
          aria-label="Clear search"
          className="absolute right-1.5 top-1/2 -translate-y-1/2 text-muted-foreground"
          onClick={onClear}
        >
          <X size={14} weight="bold" />
        </Button>
      ) : null}
    </form>
  );
}
