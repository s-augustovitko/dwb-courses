import type { Component } from "solid-js";
import { useSearch } from "~/utils";

/** Reads a boolean tab query param; anything but "false" means enabled. */
export function useActiveParam(param: string): () => boolean {
  const [search] = useSearch();
  return () => search().get(param) !== "false";
}

/** `label` names the tab set after its section, so several on one page tell apart. */
export const ActiveTabs: Component<{ param: string; label: string }> = (
  props,
) => {
  const [search] = useSearch();
  const isActive = () => search().get(props.param) !== "false";

  const href = (active: boolean) => {
    const params = new URLSearchParams(search());
    params.set(props.param, String(active));
    return `?${params.toString()}`;
  };

  return (
    <nav class="tabs is-boxed" aria-label={props.label}>
      <ul>
        <li class={{ "is-active": isActive() }}>
          <a
            href={href(true)}
            noscroll
            aria-current={isActive() ? "page" : undefined}
          >
            Habilitados
          </a>
        </li>
        <li class={{ "is-active": !isActive() }}>
          <a
            href={href(false)}
            noscroll
            aria-current={isActive() ? undefined : "page"}
          >
            Deshabilitados
          </a>
        </li>
      </ul>
    </nav>
  );
};
