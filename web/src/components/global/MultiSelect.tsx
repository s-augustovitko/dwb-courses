import {
  type Component,
  createSignal,
  For,
  omit,
  onSettled,
  Show,
} from "solid-js";
import { IconChevronDown } from "~/components/icons";
import { type Color, colorClass } from "~/utils";
import "./MultiSelect.css";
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
    color?: Color;
    required?: boolean;
    value?: string[];
    disabled?: boolean;
    placeholder?: string;
    /** Most options that can be checked; the rest disable at the limit. */
    max?: number;
  };

export const MultiSelect: Component<Props> = (props) => {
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
    "placeholder",
    "max",
  );
  const error = () => shownError(props);
  const id = () => fieldId(props.name);
  const color = () => colorClass({ color: props.color, error: error() });

  const [open, setOpen] = createSignal(false);
  let container: HTMLDivElement | undefined;
  let trigger: HTMLButtonElement | undefined;

  onSettled(() => {
    const handleDocumentClick = (e: MouseEvent) => {
      if (container && !e.composedPath().includes(container)) {
        setOpen(false);
      }
    };
    // Capture phase, so an enclosing Modal sees the Escape as handled.
    const handleKeydown = (e: KeyboardEvent) => {
      if (e.key !== "Escape" || !open()) return;
      e.preventDefault();
      setOpen(false);
      // The closed menu hides the focused option; keep focus on the button.
      if (container?.contains(document.activeElement)) trigger?.focus();
    };

    document.addEventListener("click", handleDocumentClick);
    document.addEventListener("keydown", handleKeydown, true);

    return () => {
      document.removeEventListener("click", handleDocumentClick);
      document.removeEventListener("keydown", handleKeydown, true);
    };
  });

  const atMax = () =>
    props.max !== undefined && (props.value?.length ?? 0) >= props.max;

  const selectedOptions = () =>
    props.options.filter((option) => props.value?.includes(option.value));

  return (
    <div class="field">
      <label class="label" for={id()} id={`${id()}-label`}>
        {props.label} {props.required ? <span>*</span> : ""}
      </label>

      <div class="control">
        <div
          class={["dropdown multi-select", color(), { "is-active": open() }]}
          ref={container}
          onFocusOut={(e) => {
            const next = e.relatedTarget;
            if (next instanceof Node && !container?.contains(next)) {
              setOpen(false);
            }
          }}
        >
          <div class="dropdown-trigger">
            <button
              ref={trigger}
              type="button"
              class={["input", color()]}
              id={id()}
              disabled={props.disabled}
              aria-labelledby={`${id()}-label ${id()}-value`}
              aria-controls={`${id()}-menu`}
              aria-expanded={open() ? "true" : "false"}
              {...fieldAria(id(), error(), props.hint)}
              onClick={() => setOpen((v) => !v)}
            >
              <span class="tags multi-select-tags" id={`${id()}-value`}>
                <Show
                  when={selectedOptions().length > 0}
                  fallback={
                    <span class="has-text-grey has-text-weight-normal">
                      {props.placeholder ?? "Seleccionar"}
                    </span>
                  }
                >
                  <For
                    each={selectedOptions()}
                    keyed={(option) => option.value}
                  >
                    {(option) => (
                      <span class={["tag is-light", color()]}>
                        {option().label}
                      </span>
                    )}
                  </For>
                </Show>
              </span>

              <IconChevronDown
                title="Abrir opciones"
                class="is-small"
                decorative
              />
            </button>
          </div>

          {/* Focusable, so a click inside doesn't move the focus out and close it. */}
          <div id={`${id()}-menu`} class="dropdown-menu" tabindex="-1">
            <div class="dropdown-content multi-select-options">
              <For each={props.options} keyed={(option) => option.value}>
                {(option) => {
                  const checked = () =>
                    props.value?.includes(option().value) ?? false;

                  return (
                    <label
                      class={[
                        "dropdown-item multi-select-option",
                        { "is-selected": checked() },
                      ]}
                    >
                      <input
                        {...inputProps}
                        type="checkbox"
                        value={option().value}
                        checked={checked()}
                        disabled={props.disabled || (atMax() && !checked())}
                      />

                      <span>{option().label}</span>
                    </label>
                  );
                }}
              </For>
            </div>
          </div>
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
