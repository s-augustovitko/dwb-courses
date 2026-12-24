import { type Component, For, omit, Show } from "solid-js";
import {
  type FieldElementProps,
  type FieldErrorProps,
  fieldAria,
  fieldId,
  shownError,
} from "./fieldError";

export type SelectOption = {
  value: string;
  label: string;
  disabled?: boolean;
};

type Props = FieldElementProps<HTMLSelectElement> &
  FieldErrorProps & {
    options: SelectOption[];
    label?: string;
    hint?: string;
    required?: boolean;
    value?: string;
    autocomplete?: string;
    disabled?: boolean;
  };

export const Select: Component<Props> = (props) => {
  const selectProps = omit(
    props,
    "label",
    "hint",
    "error",
    "edited",
    "submitted",
    "options",
  );
  const error = () => shownError(props);
  const id = () => fieldId(props.name);

  return (
    <div class="field">
      <label class="label" for={id()}>
        {props.label} {props.required ? <span>*</span> : ""}
      </label>

      <div class="control">
        <div class={["select is-fullwidth", { "is-danger": Boolean(error()) }]}>
          <select
            {...selectProps}
            id={id()}
            value={props.value ?? ""}
            {...fieldAria(id(), error(), props.hint)}
          >
            <For each={props.options}>
              {(option) => (
                <option
                  value={option.value}
                  disabled={option.disabled}
                  selected={option.value === (props.value ?? "")}
                >
                  {option.label}
                </option>
              )}
            </For>
          </select>
        </div>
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
