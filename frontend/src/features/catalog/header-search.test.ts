import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import {
  HEADER_SEARCH_DEBOUNCE_MS,
  createHeaderSearchController,
  headerSearchQuery,
  planHeaderSearch,
} from "./header-search";

const home = { pathname: "/", search: "" };
const catalog = (search = "") => ({ pathname: "/catalog", search });

describe("headerSearchQuery", () => {
  it("reads q only on the catalog page", () => {
    expect(headerSearchQuery(catalog("q=%20Apex%20"))).toBe("Apex");
    expect(headerSearchQuery({ pathname: "/categories/running", search: "q=Apex" })).toBe("");
  });
});

describe("planHeaderSearch", () => {
  it("pushes to the catalog from other pages", () => {
    expect(planHeaderSearch(home, " Apex ", "debounce")).toEqual({
      href: "/catalog?q=Apex",
      mode: "push",
    });
    expect(
      planHeaderSearch({ pathname: "/categories/running", search: "size=42" }, "Apex", "debounce"),
    ).toEqual({ href: "/catalog?q=Apex", mode: "push" });
  });

  it("stays put on a blank live search but still opens the catalog on submit", () => {
    expect(planHeaderSearch(home, "   ", "debounce")).toBeNull();
    expect(planHeaderSearch(home, "", "submit")).toEqual({ href: "/catalog", mode: "push" });
  });

  it("replaces the catalog URL, keeps other filters, and restarts paging", () => {
    expect(
      planHeaderSearch(catalog("q=a&brand=Apex%20Lab&size=42&in_stock=true&sort=price_asc&page=3"), "apex", "debounce"),
    ).toEqual({ href: "/catalog?q=apex&brand=Apex+Lab&size=42&in_stock=true&sort=price_asc", mode: "replace" });
    expect(planHeaderSearch(catalog("q=apex&size=42"), "", "debounce")).toEqual({
      href: "/catalog?size=42",
      mode: "replace",
    });
  });

  it("skips searches that would not change the results", () => {
    expect(planHeaderSearch(catalog("q=apex"), "apex  ", "debounce")).toBeNull();
    expect(planHeaderSearch(catalog("q=apex"), "apex", "submit")).toBeNull();
    expect(planHeaderSearch(home, "apex", "submit", ["apex"])).toBeNull();
  });

  it("compares against the latest in-flight search", () => {
    expect(planHeaderSearch(catalog(), "", "debounce", ["ap"])).toEqual({
      href: "/catalog",
      mode: "replace",
    });
    expect(planHeaderSearch(home, "", "debounce", ["ap"])).toEqual({
      href: "/catalog",
      mode: "push",
    });
  });

  it("encodes the query and ignores unknown params", () => {
    expect(planHeaderSearch(catalog("next=//evil.example&__proto__=x"), "a&size=1", "debounce")).toEqual({
      href: "/catalog?q=a%26size%3D1",
      mode: "replace",
    });
  });
});

describe("createHeaderSearchController", () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  const setup = (location = home) => {
    const navigate = vi.fn();
    const reset = vi.fn();
    const controller = createHeaderSearchController({ location, navigate, reset });
    return { controller, navigate, reset };
  };
  const wait = () => vi.advanceTimersByTime(HEADER_SEARCH_DEBOUNCE_MS);

  it("searches once after typing pauses", () => {
    const { controller, navigate } = setup();
    controller.edit("a");
    vi.advanceTimersByTime(HEADER_SEARCH_DEBOUNCE_MS - 1);
    controller.edit("apex");
    vi.advanceTimersByTime(HEADER_SEARCH_DEBOUNCE_MS - 1);
    expect(navigate).not.toHaveBeenCalled();
    vi.advanceTimersByTime(1);
    expect(navigate).toHaveBeenCalledTimes(1);
    expect(navigate).toHaveBeenCalledWith({ href: "/catalog?q=apex", mode: "push" });
  });

  it("submits immediately without a second debounced search", () => {
    const { controller, navigate } = setup();
    controller.edit("apex");
    controller.submit("apex");
    wait();
    expect(navigate).toHaveBeenCalledTimes(1);
  });

  it("does not navigate on its own when the URL changes", () => {
    const { controller, navigate, reset } = setup();
    controller.sync(catalog("q=forge"));
    controller.sync(home);
    wait();
    expect(navigate).not.toHaveBeenCalled();
    expect(reset.mock.calls).toEqual([["forge"], [""]]);
  });

  it("keeps newer typing when an earlier search lands", () => {
    const { controller, navigate, reset } = setup();
    controller.edit("ap");
    wait();
    controller.edit("apex");
    controller.sync(catalog("q=ap"));
    controller.settle();
    expect(reset).not.toHaveBeenCalled();
    wait();
    expect(navigate).toHaveBeenLastCalledWith({ href: "/catalog?q=apex", mode: "replace" });
  });

  it("drops superseded searches once the latest one lands", () => {
    const { controller, reset } = setup(catalog());
    controller.submit("a");
    controller.submit("ab");
    controller.sync(catalog("q=ab"));
    controller.sync(catalog("q=a"));
    expect(reset).toHaveBeenCalledWith("a");
  });

  it("applies a pending search on top of filters changed meanwhile", () => {
    const { controller, navigate, reset } = setup(catalog());
    controller.edit("apex");
    controller.sync(catalog("size=42"));
    wait();
    expect(reset).not.toHaveBeenCalled();
    expect(navigate).toHaveBeenCalledWith({ href: "/catalog?q=apex&size=42", mode: "replace" });
  });

  it("cancels a pending search on outside navigation", () => {
    const { controller, navigate, reset } = setup(catalog("q=apex"));
    controller.edit("forge");
    controller.sync(catalog());
    wait();
    expect(navigate).not.toHaveBeenCalled();
    expect(reset).toHaveBeenCalledWith("");
  });

  it("restores the committed query when a pending search is abandoned", () => {
    const { controller, navigate, reset } = setup(catalog("q=apex"));
    controller.abandon();
    expect(reset).not.toHaveBeenCalled();
    controller.edit("forge");
    controller.abandon();
    wait();
    expect(navigate).not.toHaveBeenCalled();
    expect(reset).toHaveBeenCalledWith("apex");
  });

  it("clears immediately on the catalog only", () => {
    const away = setup();
    away.controller.clear();
    expect(away.navigate).not.toHaveBeenCalled();

    const inside = setup(catalog("q=apex"));
    inside.controller.clear();
    expect(inside.navigate).toHaveBeenCalledWith({ href: "/catalog", mode: "replace" });
  });

  it("recovers when a navigation ends without landing", () => {
    const { controller, navigate, reset } = setup(catalog("q=a"));
    controller.submit("b");
    controller.submit("a");
    controller.settle();
    expect(reset).toHaveBeenCalledWith("a");
    controller.submit("b");
    expect(navigate).toHaveBeenCalledTimes(3);
  });

  it("never fires after cancel", () => {
    const { controller, navigate } = setup();
    controller.edit("apex");
    controller.cancel();
    wait();
    expect(navigate).not.toHaveBeenCalled();
  });
});
