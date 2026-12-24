import type { JSX } from "@solidjs/web";
import type { Dayjs } from "dayjs";
import type { Component } from "solid-js";
import { clampTimeUnit, defaultTime } from "./datePickerCalendar";

type Props = {
  selected: Dayjs | undefined;
  onSelect: (next: Dayjs) => void;
};

const digitsOnly: JSX.EventHandler<HTMLInputElement, KeyboardEvent> = (e) => {
  if (e.ctrlKey || e.metaKey || e.altKey) return;
  const allowedKeys = [
    "Backspace",
    "Delete",
    "Tab",
    "Escape",
    "Enter",
    "ArrowLeft",
    "ArrowRight",
    "ArrowUp",
    "ArrowDown",
    "Home",
    "End",
  ];
  if (allowedKeys.includes(e.key)) return;
  if (!/^\d$/.test(e.key)) e.preventDefault();
};

export const TimeInputs: Component<Props> = (props) => {
  // Number inputs still accept -, +, . and e (and any pasted text); snap invalid input back.
  const commitTimeUnit = (
    e: InputEvent & { currentTarget: HTMLInputElement; target: Element },
    max: number,
    apply: (base: Dayjs, value: number) => Dayjs,
    format: string,
  ) => {
    const raw = e.currentTarget.valueAsNumber;
    const base = props.selected ?? defaultTime();
    if (Number.isNaN(raw)) {
      if (e.currentTarget.value) e.currentTarget.value = base.format(format);
      return;
    }

    const clamped = clampTimeUnit(raw, max);
    e.currentTarget.value = String(clamped).padStart(2, "0");
    props.onSelect(apply(base, clamped));
  };

  const commitHour = (
    e: InputEvent & { currentTarget: HTMLInputElement; target: Element },
  ) => commitTimeUnit(e, 23, (base, value) => base.hour(value), "HH");

  const commitMinute = (
    e: InputEvent & { currentTarget: HTMLInputElement; target: Element },
  ) => commitTimeUnit(e, 59, (base, value) => base.minute(value), "mm");

  return (
    <div class="is-flex is-align-items-center is-justify-content-center is-gap-1 mt-3">
      <input
        type="number"
        inputmode="numeric"
        class="input is-small has-text-centered date-picker-time-input"
        min="0"
        max="23"
        step="1"
        aria-label="Hora"
        value={(props.selected ?? defaultTime()).format("HH")}
        onInput={commitHour}
        onKeyDown={digitsOnly}
        onFocus={(e) => e.currentTarget.select()}
        onClick={(e) => e.currentTarget.select()}
      />
      <span class="has-text-weight-semibold">:</span>
      <input
        type="number"
        inputmode="numeric"
        class="input is-small has-text-centered date-picker-time-input"
        min="0"
        max="59"
        step="1"
        aria-label="Minutos"
        value={(props.selected ?? defaultTime()).format("mm")}
        onInput={commitMinute}
        onKeyDown={digitsOnly}
        onFocus={(e) => e.currentTarget.select()}
        onClick={(e) => e.currentTarget.select()}
      />
    </div>
  );
};
