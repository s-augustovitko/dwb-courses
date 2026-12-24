import { type Component, Show } from "solid-js";

/** What a table without rows says, below its head. Always mounted, so filtering announces it. */
export const EmptyTableText: Component<{ empty: boolean; text: string }> = (
  props,
) => (
  <div role="status">
    <Show when={props.empty}>
      <p class="px-3 py-2">{props.text}</p>
    </Show>
  </div>
);
