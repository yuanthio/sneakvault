import { parseCatalogFilters, sanitizeCatalogSearch } from "./filters";
import { CATALOG_PAGE_PATH, catalogPagePath, catalogSearchPath } from "./routes";

export const HEADER_SEARCH_DEBOUNCE_MS = 400;

export type HeaderSearchLocation = {
  pathname: string;
  search: string;
};

export type HeaderSearchNavigation = {
  href: string;
  mode: "push" | "replace";
};

type SearchTrigger = "debounce" | "submit";

function filtersFromSearch(search: string) {
  const params = new URLSearchParams(search);
  const read = (key: string) => params.get(key) ?? "";
  return parseCatalogFilters({
    q: read("q"),
    category: read("category"),
    brand: read("brand"),
    size: read("size"),
    min_price: read("min_price"),
    max_price: read("max_price"),
    in_stock: read("in_stock"),
    sort: read("sort"),
    page: read("page"),
    page_size: read("page_size"),
  });
}

export function headerSearchQuery({ pathname, search }: HeaderSearchLocation): string {
  return pathname === CATALOG_PAGE_PATH ? filtersFromSearch(search).q : "";
}

/**
 * Decides where a header search should go. `requested` holds queries whose
 * navigation has started but has not reached the URL yet.
 */
export function planHeaderSearch(
  location: HeaderSearchLocation,
  rawQuery: string,
  trigger: SearchTrigger,
  requested: readonly string[] = [],
): HeaderSearchNavigation | null {
  const query = sanitizeCatalogSearch(rawQuery);
  const inFlight = requested.length > 0;
  const latest = inFlight ? requested[requested.length - 1] : headerSearchQuery(location);

  if (location.pathname === CATALOG_PAGE_PATH) {
    if (query === latest) {
      return null;
    }
    // Live search refines the current results, so other filters stay and paging restarts.
    const filters = { ...filtersFromSearch(location.search), q: query, page: 1 };
    return { href: catalogPagePath(filters), mode: "replace" };
  }

  if (inFlight) {
    // Still leaving another page: supersede that push so Back returns to the origin.
    return query === latest ? null : { href: catalogSearchPath(query), mode: "push" };
  }
  if (trigger === "debounce" && query === "") {
    return null;
  }
  return { href: catalogSearchPath(query), mode: "push" };
}

export type HeaderSearchController = {
  edit: (value: string) => void;
  submit: (value: string) => void;
  clear: () => void;
  cancel: () => void;
  abandon: () => void;
  sync: (location: HeaderSearchLocation) => void;
  settle: () => void;
};

export function createHeaderSearchController(options: {
  location: HeaderSearchLocation;
  navigate: (navigation: HeaderSearchNavigation) => void;
  reset: (value: string) => void;
  delayMs?: number;
}): HeaderSearchController {
  const delayMs = options.delayMs ?? HEADER_SEARCH_DEBOUNCE_MS;
  let location = options.location;
  let requested: string[] = [];
  let timer: ReturnType<typeof setTimeout> | null = null;

  const cancel = () => {
    if (timer !== null) {
      clearTimeout(timer);
      timer = null;
    }
  };

  const run = (value: string, trigger: SearchTrigger) => {
    cancel();
    const navigation = planHeaderSearch(location, value, trigger, requested);
    if (!navigation) {
      return;
    }
    requested = [...requested, sanitizeCatalogSearch(value)];
    options.navigate(navigation);
  };

  const committed = () =>
    requested.length > 0 ? requested[requested.length - 1] : headerSearchQuery(location);

  return {
    edit(value) {
      cancel();
      timer = setTimeout(() => run(value, "debounce"), delayMs);
    },
    submit(value) {
      run(value, "submit");
    },
    clear() {
      run("", "debounce");
    },
    cancel,
    abandon() {
      if (timer === null) {
        return;
      }
      cancel();
      options.reset(committed());
    },
    sync(next) {
      const previous = location;
      location = next;
      const query = headerSearchQuery(next);

      const landed = next.pathname === CATALOG_PAGE_PATH ? requested.lastIndexOf(query) : -1;
      if (landed >= 0) {
        // Our own result arrived; keep whatever the user typed in the meantime.
        requested = requested.slice(landed + 1);
        return;
      }
      if (previous.pathname === next.pathname && headerSearchQuery(previous) === query) {
        return;
      }
      cancel();
      requested = [];
      options.reset(query);
    },
    settle() {
      if (requested.length === 0) {
        return;
      }
      // Navigation ended without reaching the requested URL (for example, superseded).
      requested = [];
      if (timer === null) {
        options.reset(headerSearchQuery(location));
      }
    },
  };
}
