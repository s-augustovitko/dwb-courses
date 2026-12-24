import type { Component } from "solid-js";
import { Show } from "solid-js";
import { IconEdit, IconTrash, IconTrashRestore } from "~/components/icons";

/** `title` is the hover text, "Editar" by default. */
export const EditButton: Component<{
  name: string;
  title?: string;
  onClick: () => void;
}> = (props) => (
  <button
    type="button"
    aria-label={`Editar ${props.name}`}
    onClick={() => props.onClick()}
  >
    <IconEdit
      title={props.title ?? "Editar"}
      class="is-size-5 has-text-info-on-scheme"
    />
  </button>
);

export const ActiveToggleButton: Component<{
  name: string;
  isActive: boolean;
  onClick: () => void;
}> = (props) => (
  <button
    type="button"
    aria-label={`${props.isActive ? "Deshabilitar" : "Habilitar"} ${props.name}`}
    onClick={() => props.onClick()}
  >
    <Show
      when={props.isActive}
      fallback={
        <IconTrashRestore
          title="Habilitar"
          class="is-size-5 has-text-success-on-scheme"
        />
      }
    >
      <IconTrash title="Deshabilitar" class="is-size-5 has-text-danger" />
    </Show>
  </button>
);

/** `verb` names the action, e.g. "Eliminar"; `title`, the hover text, defaults to it. */
export const RemoveButton: Component<{
  verb: string;
  name: string;
  title?: string;
  onClick: () => void;
}> = (props) => (
  <button
    type="button"
    aria-label={`${props.verb} ${props.name}`}
    onClick={() => props.onClick()}
  >
    <IconTrash
      title={props.title ?? props.verb}
      class="is-size-5 has-text-danger"
    />
  </button>
);
