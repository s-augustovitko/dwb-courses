import {
  type Component,
  createMemo,
  For,
  type ParentComponent,
  Show,
} from "solid-js";

type Props = {
  page: number;
  totalPages: number;
  onPageChange: (page: number) => void;
};

/** Page numbers and ellipsis markers: plain values, so <For> keeps each item's node across pages. */
type PageItem = number | "start-ellipsis" | "end-ellipsis";

/** aria-disabled, not disabled: the button keeps focus when its click reaches the last page. */
const StepButton: ParentComponent<{
  class: string;
  disabled: boolean;
  onClick: () => void;
}> = (props) => (
  <button
    type="button"
    class={[props.class, { "is-disabled": props.disabled }]}
    aria-disabled={props.disabled ? "true" : undefined}
    onClick={() => {
      if (!props.disabled) props.onClick();
    }}
  >
    {props.children}
  </button>
);

export const Pagination: Component<Props> = (props) => {
  const pageItems = createMemo((): PageItem[] => {
    if (props.totalPages <= 0) {
      return [];
    }

    const items: PageItem[] = [];
    const delta = 2;
    const left = Math.max(2, props.page - delta);
    const right = Math.min(props.totalPages - 1, props.page + delta);

    items.push(1);

    if (left > 2) {
      items.push("start-ellipsis");
    }

    for (let i = left; i <= right; i++) {
      items.push(i);
    }

    if (right < props.totalPages - 1) {
      items.push("end-ellipsis");
    }

    if (props.totalPages > 1) {
      items.push(props.totalPages);
    }

    return items;
  });

  return (
    <Show when={props.totalPages > 1}>
      <nav class="pagination is-centered" aria-label="Paginación">
        <StepButton
          class="pagination-previous"
          disabled={props.page <= 1}
          onClick={() => props.onPageChange(props.page - 1)}
        >
          Anterior
        </StepButton>

        <StepButton
          class="pagination-next"
          disabled={props.page >= props.totalPages}
          onClick={() => props.onPageChange(props.page + 1)}
        >
          Siguiente
        </StepButton>

        <ul class="pagination-list">
          <For each={pageItems()}>
            {(item) => (
              <li>
                {typeof item === "number" ? (
                  <button
                    type="button"
                    class={[
                      "pagination-link",
                      { "is-current": item === props.page },
                    ]}
                    aria-label={`Página ${item}`}
                    aria-current={item === props.page ? "page" : undefined}
                    onClick={() => props.onPageChange(item)}
                  >
                    {item}
                  </button>
                ) : (
                  <span class="pagination-ellipsis">&hellip;</span>
                )}
              </li>
            )}
          </For>
        </ul>
      </nav>
    </Show>
  );
};
