import type { JSX } from "@solidjs/web";
import { type Component, children, omit, Show } from "solid-js";
import "./Switch.css";
import { type Color, colorClass } from "~/utils";
import {
  type FieldElementProps,
  type FieldErrorProps,
  fieldAria,
  fieldId,
  shownError,
} from "./fieldError";

type Props = FieldElementProps<HTMLInputElement> &
  FieldErrorProps & {
    label?: JSX.Element;
    hint?: string;
    color?: Color;
    disabled?: boolean;
    required?: boolean;
    checked?: boolean;
  };

export const Switch: Component<Props> = (props) => {
  const inputProps = omit(
    props,
    "label",
    "error",
    "hint",
    "color",
    "edited",
    "submitted",
  );
  const error = () => shownError(props);
  const id = () => fieldId(props.name);
  // Resolved once: the label may be JSX (e.g. a link), which each read would create again.
  const label = children(() => props.label);

  return (
    <div class="field">
      <div class="control">
        <label
          class={["switch", colorClass({ color: props.color, error: error() })]}
        >
          <input
            {...inputProps}
            type="checkbox"
            id={id()}
            checked={props.checked ?? false}
            aria-labelledby={label() ? `${id()}-label` : undefined}
            {...fieldAria(id(), error(), props.hint)}
          />

          <span class="switch-slider" aria-hidden="true" />

          <Show when={label()}>
            <span class="switch-label" id={`${id()}-label`}>
              {label()} {props.required ? <span>*</span> : ""}
            </span>
          </Show>
        </label>
      </div>

      <Show when={error()}>
        <small class="help is-danger" id={`${id()}-error`}>
          {error()}
        </small>
      </Show>
      <Show when={props.hint && !error()}>
        <small class="help" id={`${id()}-hint`}>
          {props.hint}
        </small>
      </Show>
    </div>
  );
};
