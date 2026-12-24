import { useLocation, useSearchParams } from "@solidjs/router";
import { createMemo } from "solid-js";

type SetSearch = ReturnType<typeof useSearchParams>[1];

/**
 * The URL's query, parsed in the caller's scope (the router's query object creates its memos on
 * the router: RUN_WITH_ANCESTOR_OWNER). The setter writes a list as one key per value.
 */
export function useSearch(): [() => URLSearchParams, SetSearch] {
  const location = useLocation();
  const [, setSearch] = useSearchParams();
  const search = createMemo(() => new URLSearchParams(location.search));
  return [search, setSearch];
}
