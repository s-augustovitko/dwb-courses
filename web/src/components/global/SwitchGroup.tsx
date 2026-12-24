import { type Component, For, omit, Show } from "solid-js";
import "./Switch.css";
import { type Color, colorClass } from "~/utils";
import {
  type FieldElementProps,
  type FieldErrorProps,
  fieldAria,
  fieldId,
  shownError,
} from "./fieldError";
import type { SelectOption } from "./Select";

export type SwitchGroupOption = SelectOption & {
  subtitle?: string;
  disabled?: boolean;
};

type Props = FieldElementProps<HTMLInputElement> &
  FieldErrorProps & {
    options: SwitchGroupOption[];
    label?: string;
    hint?: string;
    color?: Color;
    required?: boolean;
    value?: string[];
    disabled?: boolean;
  };

export const SwitchGroup: Component<Props> = (props) => {
  const inputProps = omit(
    props,
    "options",
    "label",
    "hint",
    "error",
    "edited",
    "submitted",
    "color",
    "value",
    "required",
    "disabled",
  );
  const error = () => shownError(props);
  const id = () => fieldId(props.name);

  return (
    <fieldset class="field" {...fieldAria(id(), error(), props.hint)}>
      <legend class="label">
        {props.label} {props.required ? <span>*</span> : ""}
      </legend>

      <For each={props.options} keyed={(option) => option.value}>
        {(option) => {
          // The subtitle sits inside the label for layout; it describes the option, not names it.
          const optionId = () => `${id()}-${option().value}`;
          return (
            <div class="control mb-2">
              <label
                class={[
                  "switch",
                  colorClass({ color: props.color, error: error() }),
                ]}
              >
                <input
                  {...inputProps}
                  type="checkbox"
                  value={option().value}
                  checked={props.value?.includes(option().value) ?? false}
                  disabled={props.disabled || option().disabled}
                  aria-labelledby={`${optionId()}-label`}
                  aria-describedby={
                    option().subtitle ? `${optionId()}-subtitle` : undefined
                  }
                />

                <span class="switch-slider" aria-hidden="true" />
                <span class="switch-label">
                  <span id={`${optionId()}-label`}>{option().label}</span>
                  <Show when={option().subtitle}>
                    <small
                      class="help is-block has-text-grey mt-0"
                      id={`${optionId()}-subtitle`}
                    >
                      {option().subtitle}
                    </small>
                  </Show>
                </span>
              </label>
            </div>
          );
        }}
      </For>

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
