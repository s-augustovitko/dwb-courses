import { Accessibility, DragDropManager } from "@dnd-kit/dom";
import { isSortable, Sortable } from "@dnd-kit/dom/sortable";
import { type JSX, Portal } from "@solidjs/web";
import {
  createEffect,
  createSignal,
  createUniqueId,
  For,
  onSettled,
  type ParentComponent,
  Show,
} from "solid-js";
import { IconDraggable } from "~/components/icons";
import { announceSorting, SORT_INSTRUCTIONS } from "./sortableAccessibility";

type Props<T> = {
  items: T[];
  getId: (item: T) => string;
  /** Names the row's drag handle: "Mover <name>". */
  getName: (item: T) => string;
  canSort: boolean;
  colSpan: number;
  emptyText: string;
  onReorder: (items: T[]) => void;
  children: (item: T) => JSX.Element;
};

type SavedPosition = {
  element: Element;
  previous: Element | null;
  next: Element | null;
  parent: Element | null;
};

// dnd-kit moves the dragged row in the DOM while sorting; put it back before Solid renders the
// new order, so Solid's own bookkeeping of the rows stays right.
function savePosition(element: Element): SavedPosition {
  return {
    element,
    previous: element.previousElementSibling,
    next: element.nextElementSibling,
    parent: element.parentElement,
  };
}

function restorePosition(saved: SavedPosition) {
  const { element, previous, next, parent } = saved;
  if (previous && element.previousElementSibling !== previous) {
    previous.insertAdjacentElement("afterend", element);
  } else if (next && element.nextElementSibling !== next) {
    next.insertAdjacentElement("beforebegin", element);
  } else if (!previous && !next && parent) {
    parent.appendChild(element);
  }
}

/** Rows reordered by dragging (pointer, touch or keyboard); renders inside a tbody. */
export function SortableRows<T>(props: Props<T>): JSX.Element {
  const nameOf = (id: string | number) => {
    const item = props.items.find((each) => props.getId(each) === String(id));
    return item ? props.getName(item) : String(id);
  };
  const manager = new DragDropManager({
    plugins: (defaults) =>
      defaults.filter((plugin) => plugin !== Accessibility),
  });
  const [draggingId, setDraggingId] = createSignal<string | null>(null);
  const [announcement, setAnnouncement] = createSignal("");
  const descriptionId = createUniqueId();

  onSettled(() => {
    let saved: SavedPosition | null = null;
    const { monitor } = manager;
    const listeners = [
      monitor.addEventListener("beforedragstart", (event) => {
        const { source } = event.operation;
        if (isSortable(source) && source.element) {
          saved = savePosition(source.element);
        }
      }),
      monitor.addEventListener("dragstart", (event) => {
        setDraggingId(String(event.operation.source?.id));
      }),
      monitor.addEventListener("dragend", (event) => {
        setDraggingId(null);
        if (saved) restorePosition(saved);
        saved = null;

        const { source } = event.operation;
        if (event.canceled || !isSortable(source)) return;
        if (source.initialIndex === source.index) return;

        const next = [...props.items];
        const [moved] = next.splice(source.initialIndex, 1);
        next.splice(source.index, 0, moved);
        props.onReorder(next);
      }),
      announceSorting(
        manager,
        { nameOf, count: () => props.items.length },
        setAnnouncement,
      ),
    ];

    return () => {
      for (const removeListener of listeners) removeListener();
      manager.destroy();
    };
  });

  return (
    <>
      <For
        each={props.items}
        fallback={
          <tr>
            <td colspan={props.colSpan + (props.canSort ? 1 : 0)}>
              {props.emptyText}
            </td>
          </tr>
        }
      >
        {(item, index) => (
          <SortableRow
            manager={manager}
            id={props.getId(item)}
            name={props.getName(item)}
            descriptionId={descriptionId}
            index={index()}
            canSort={props.canSort}
            dragging={draggingId() === props.getId(item)}
          >
            {props.children(item)}
          </SortableRow>
        )}
      </For>

      <Show when={props.canSort}>
        <Portal>
          <div class="is-sr-only">
            <p id={descriptionId}>{SORT_INSTRUCTIONS}</p>
            <p role="status" aria-atomic="true">
              {announcement()}
            </p>
          </div>
        </Portal>
      </Show>
    </>
  );
}

const SortableRow: ParentComponent<{
  manager: DragDropManager;
  id: string;
  name: string;
  descriptionId: string;
  index: number;
  canSort: boolean;
  dragging: boolean;
}> = (props) => {
  let row: HTMLTableRowElement | undefined;
  let handle: HTMLButtonElement | undefined;
  let sortable: Sortable | undefined;

  // Props are read in the tracked half: the first run creates the sortable, later runs update it.
  createEffect(
    () => ({ id: props.id, index: props.index, disabled: !props.canSort }),
    (next) => {
      if (!sortable) {
        sortable = new Sortable(
          { ...next, element: row, handle },
          props.manager,
        );
        return;
      }
      sortable.handle = handle;
      sortable.id = next.id;
      sortable.disabled = next.disabled;
      if (sortable.index === next.index) return;
      sortable.index = next.index;
      if (props.manager.dragOperation.status.idle) sortable.refreshShape();
    },
  );

  onSettled(() => () => {
    sortable?.destroy();
    sortable = undefined;
  });

  return (
    <tr ref={row} class={{ "has-background-light": props.dragging }}>
      <Show when={props.canSort}>
        <td>
          <button
            type="button"
            ref={handle}
            aria-label={`Mover ${props.name}`}
            aria-roledescription="arrastrable"
            aria-describedby={props.descriptionId}
          >
            <IconDraggable title="Arrastrable" class="is-size-5 is-clickable" />
          </button>
        </td>
      </Show>
      {props.children}
    </tr>
  );
};
