import { type Component, For, omit, Show } from "solid-js";
import {
  type FieldElementProps,
  type FieldErrorProps,
  fieldAria,
  fieldId,
  shownError,
} from "./fieldError";
import type { SelectOption } from "./Select";

type Props = FieldElementProps<HTMLInputElement> &
  FieldErrorProps & {
    options: SelectOption[];
    label?: string;
    hint?: string;
    required?: boolean;
    value?: string;
    disabled?: boolean;
  };

export const RadioGroup: Component<Props> = (props) => {
  const inputProps = omit(
    props,
    "options",
    "label",
    "hint",
    "error",
    "edited",
    "submitted",
    "value",
    "required",
  );
  const error = () => shownError(props);
  const id = () => fieldId(props.name);

  return (
    <fieldset class="field" {...fieldAria(id(), error(), props.hint)}>
      <legend class="label">
        {props.label} {props.required ? <span>*</span> : ""}
      </legend>

      <div class="control">
        <For each={props.options}>
          {(option) => (
            <label class="radio mr-4">
              <input
                {...inputProps}
                type="radio"
                value={option.value}
                checked={props.value === option.value}
              />{" "}
              {option.label}
            </label>
          )}
        </For>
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
    </fieldset>
  );
};
