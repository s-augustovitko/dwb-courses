import { type Component, omit, Show } from "solid-js";
import {
  type FieldElementProps,
  type FieldErrorProps,
  fieldAria,
  fieldId,
  shownError,
} from "./fieldError";

type Props = FieldElementProps<HTMLInputElement> &
  FieldErrorProps & {
    label?: string;
    hint?: string;
    type?: "email" | "number" | "password" | "tel" | "text";
    inputmode?:
      | "decimal"
      | "email"
      | "none"
      | "numeric"
      | "search"
      | "tel"
      | "text"
      | "url";
    autocomplete?: string;
    value?: string;
    min?: string;
    max?: string;
    step?: string;
    disabled?: boolean;
    required?: boolean;
  };

export const Input: Component<Props> = (props) => {
  const inputProps = omit(
    props,
    "label",
    "error",
    "hint",
    "edited",
    "submitted",
  );
  const error = () => shownError(props);
  const id = () => fieldId(props.name);

  return (
    <div class="field">
      <label class="label" for={id()}>
        {props.label} {props.required ? <span>*</span> : ""}
      </label>

      <div class="control">
        <input
          {...inputProps}
          class={["input", { "is-danger": Boolean(error()) }]}
          id={id()}
          value={props.value ?? ""}
          placeholder={props.label}
          {...fieldAria(id(), error(), props.hint)}
        />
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
