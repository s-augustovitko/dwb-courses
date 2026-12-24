import dayjs, { type Dayjs } from "dayjs";
import { type Component, createMemo, createSignal, omit, Show } from "solid-js";
import "./DatePicker.css";
import { calendarDateToLocal, toBackendDate, toBackendDateTime } from "~/utils";
import {
  CalendarFooter,
  CalendarHeader,
  DayGrid,
  MonthGrid,
  YearGrid,
} from "./DatePickerGrids";
import { TimeInputs } from "./DatePickerTime";
import { createCalendar, defaultTime } from "./datePickerCalendar";
import { createMenuPlacement } from "./datePickerMenu";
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
    withTime?: boolean;
    minDate?: dayjs.ConfigType;
    maxDate?: dayjs.ConfigType;
    value?: string;
    disabled?: boolean;
    required?: boolean;
  };

function toFieldEvent<E extends Event>(input: HTMLInputElement) {
  return { currentTarget: input, target: input } as unknown as E & {
    currentTarget: HTMLInputElement;
    target: Element;
  };
}

export const DatePicker: Component<Props> = (props) => {
  const inputProps = omit(
    props,
    "label",
    "hint",
    "error",
    "edited",
    "submitted",
    "value",
    "withTime",
    "minDate",
    "maxDate",
    "ref",
    "onBlur",
  );
  const error = () => shownError(props);
  const id = () => fieldId(props.name);

  let inputRef: HTMLInputElement | undefined;
  let container: HTMLDivElement | undefined;
  let menu: HTMLFieldSetElement | undefined;

  const [open, setOpen] = createSignal(false);

  const selected = createMemo(() => {
    if (!props.value) return undefined;
    const parsed = props.withTime
      ? dayjs(props.value)
      : calendarDateToLocal(props.value);
    return parsed.isValid() ? parsed : undefined;
  });

  const minDate = createMemo(() =>
    props.minDate ? dayjs(props.minDate) : undefined,
  );
  const maxDate = createMemo(() =>
    props.maxDate ? dayjs(props.maxDate) : undefined,
  );

  const calendar = createCalendar(minDate, maxDate);

  const selectDate = (next: Dayjs) => {
    if (!inputRef) return;
    inputRef.value = props.withTime
      ? toBackendDateTime(next)
      : toBackendDate(next);
    props.onInput?.(toFieldEvent(inputRef));
    props.onChange?.(toFieldEvent(inputRef));
    inputRef.value = next.format(props.withTime ? "LLL" : "LL");
  };

  const openPicker = () => {
    if (props.disabled) return;
    calendar.setViewMonth(selected() ?? dayjs());
    calendar.setView("day");
    setOpen(true);
    menuPlacement.update();
    // Measured again once shown: its size decides where it fits.
    requestAnimationFrame(menuPlacement.update);
  };

  const closePicker = () => {
    if (!open()) return;
    setOpen(false);
    props.onBlur?.();
  };

  // The closed calendar hides the focused button; keep focus on the input.
  const closeToInput = () => {
    closePicker();
    if (menu?.contains(document.activeElement)) inputRef?.focus();
  };

  const menuPlacement = createMenuPlacement(
    () => ({ container, input: inputRef, menu }),
    { isOpen: open, onOutsideClick: closePicker, onEscape: closeToInput },
  );

  // Date-only values are stored as UTC midnight of the picked day, so every zone shows that day.
  const selectDay = (day: Dayjs) => {
    if (calendar.isDayDisabled(day)) return;
    const base = selected() ?? defaultTime();
    selectDate(
      props.withTime
        ? day.hour(base.hour()).minute(base.minute()).second(0).millisecond(0)
        : day.startOf("day"),
    );
    calendar.setViewMonth(day);
    if (!props.withTime) closeToInput();
  };

  const selectMonth = (month: Dayjs) => {
    if (calendar.isMonthDisabled(month)) return;
    calendar.setViewMonth(month);
    calendar.setView("day");
  };

  const selectYear = (year: number) => {
    if (calendar.isYearDisabled(year)) return;
    calendar.setViewMonth((m) => m.year(year));
    calendar.setView("month");
  };

  const goToday = () => {
    const now = props.withTime ? defaultTime() : dayjs().startOf("day");
    if (calendar.isDayDisabled(now)) return;
    selectDate(now);
    calendar.setViewMonth(now);
    calendar.setView("day");
    if (!props.withTime) closeToInput();
  };

  const clearDate = () => {
    if (!inputRef) return;
    inputRef.value = "";
    props.onInput?.(toFieldEvent(inputRef));
    props.onChange?.(toFieldEvent(inputRef));
    closeToInput();
  };

  const displayValue = () => {
    const value = selected();
    if (!value) return "";
    return value.format(props.withTime ? "LLL" : "LL");
  };

  return (
    <div class="field">
      <label class="label" for={id()}>
        {props.label} {props.required ? <span>*</span> : ""}
      </label>

      <div class="control">
        <div
          class={["dropdown w-full", { "is-active": open() }]}
          ref={container}
          onFocusOut={(e) => {
            const next = e.relatedTarget;
            if (next instanceof Node && !container?.contains(next)) {
              closePicker();
            }
          }}
        >
          <div class="dropdown-trigger w-full">
            <input
              {...inputProps}
              ref={(element) => {
                inputRef = element;
                props.ref?.(element);
              }}
              id={id()}
              type="text"
              readonly
              class={[
                "input is-clickable w-full",
                { "is-danger": Boolean(error()) },
              ]}
              value={displayValue()}
              placeholder={props.label}
              {...fieldAria(id(), error(), props.hint)}
              onClick={openPicker}
              onKeyDown={(e) => {
                if (e.key !== "ArrowDown" && e.key !== "Enter") return;
                e.preventDefault();
                openPicker();
              }}
            />
          </div>

          {/* Focusable, so a click inside doesn't move the focus out and close it. */}
          <fieldset
            ref={menu}
            tabindex="-1"
            class="dropdown-menu date-picker-menu"
            aria-label="Calendario"
            hidden={!open()}
            style={{
              top: `${menuPlacement.place().top}px`,
              left: `${menuPlacement.place().left}px`,
              "max-height":
                menuPlacement.place().maxHeight === undefined
                  ? undefined
                  : `${menuPlacement.place().maxHeight}px`,
            }}
          >
            <div class="dropdown-content">
              <CalendarHeader calendar={calendar} />

              <Show when={calendar.view() === "day"}>
                <DayGrid
                  calendar={calendar}
                  selected={selected()}
                  onSelect={selectDay}
                />
              </Show>

              <Show when={calendar.view() === "month"}>
                <MonthGrid
                  calendar={calendar}
                  selected={selected()}
                  onSelect={selectMonth}
                />
              </Show>

              <Show when={calendar.view() === "year"}>
                <YearGrid
                  calendar={calendar}
                  selected={selected()}
                  onSelect={selectYear}
                />
              </Show>

              <Show when={props.withTime}>
                <TimeInputs selected={selected()} onSelect={selectDate} />
              </Show>

              <CalendarFooter
                todayDisabled={calendar.isDayDisabled(dayjs())}
                onToday={goToday}
                onSave={closeToInput}
                onClear={clearDate}
              />
            </div>
          </fieldset>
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
