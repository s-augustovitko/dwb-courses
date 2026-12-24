import dayjs, { type Dayjs } from "dayjs";
import { type Component, For, Show } from "solid-js";
import { IconChevronLeft, IconChevronRight } from "~/components/icons";
import { type Calendar, WEEKDAY_LABELS } from "./datePickerCalendar";

type GridProps<T> = {
  calendar: Calendar;
  selected: Dayjs | undefined;
  onSelect: (value: T) => void;
};

/** Previous and next buttons around the shown period, which drills up to months and years. */
export const CalendarHeader: Component<{ calendar: Calendar }> = (props) => (
  <div class="is-flex is-align-items-center is-justify-content-space-between mb-2">
    <button
      type="button"
      class="button is-small is-text"
      disabled={props.calendar.isPrevDisabled()}
      onClick={() => props.calendar.goPrev()}
    >
      <IconChevronLeft title="Anterior" class="is-size-5" />
    </button>

    <Show
      when={props.calendar.view() !== "year"}
      fallback={
        <span class="has-text-weight-semibold">
          {props.calendar.headerLabel()}
        </span>
      }
    >
      <button
        type="button"
        class="button is-small is-text is-capitalized has-text-weight-semibold"
        onClick={() => props.calendar.drillUp()}
      >
        {props.calendar.headerLabel()}
      </button>
    </Show>

    <button
      type="button"
      class="button is-small is-text"
      disabled={props.calendar.isNextDisabled()}
      onClick={() => props.calendar.goNext()}
    >
      <IconChevronRight title="Siguiente" class="is-size-5" />
    </button>
  </div>
);

export const DayGrid: Component<GridProps<Dayjs>> = (props) => {
  const today = dayjs();

  return (
    <div class="fixed-grid has-7-cols mb-3">
      <div class="grid is-gap-0.5 mb-0">
        <For each={WEEKDAY_LABELS}>
          {(label) => (
            <span class="has-text-grey has-text-centered is-uppercase is-size-7">
              {label}
            </span>
          )}
        </For>
        {/* The 42 cells stay; a new month only updates what each one shows. */}
        <For each={props.calendar.days()} keyed={false}>
          {(day) => (
            <button
              type="button"
              class={[
                "date-picker-day",
                {
                  "is-muted": !day().isSame(
                    props.calendar.viewMonth(),
                    "month",
                  ),
                  "is-selected":
                    Boolean(props.selected) &&
                    day().isSame(props.selected, "day"),
                  "is-today": day().isSame(today, "day"),
                },
              ]}
              disabled={props.calendar.isDayDisabled(day())}
              aria-label={day().format("LL")}
              aria-current={day().isSame(today, "day") ? "date" : undefined}
              aria-pressed={
                props.selected && day().isSame(props.selected, "day")
                  ? "true"
                  : "false"
              }
              onClick={() => props.onSelect(day())}
            >
              {day().format("D")}
            </button>
          )}
        </For>
      </div>
    </div>
  );
};

export const MonthGrid: Component<GridProps<Dayjs>> = (props) => (
  <div class="fixed-grid has-3-cols mb-3">
    <div class="grid mb-0">
      <For each={props.calendar.months()}>
        {(month) => (
          <button
            type="button"
            class={[
              "date-picker-day is-capitalized",
              {
                "is-selected":
                  Boolean(props.selected) &&
                  month.isSame(props.selected, "month"),
                "is-today": month.isSame(dayjs(), "month"),
              },
            ]}
            disabled={props.calendar.isMonthDisabled(month)}
            aria-label={month.format("MMMM [de] YYYY")}
            aria-pressed={
              props.selected && month.isSame(props.selected, "month")
                ? "true"
                : "false"
            }
            onClick={() => props.onSelect(month)}
          >
            {month.format("MMM")}
          </button>
        )}
      </For>
    </div>
  </div>
);

export const YearGrid: Component<GridProps<number>> = (props) => (
  <div class="fixed-grid has-3-cols mb-3">
    <div class="grid mb-0">
      <For each={props.calendar.years()}>
        {(year) => (
          <button
            type="button"
            class={[
              "date-picker-day",
              {
                "is-selected":
                  Boolean(props.selected) && year === props.selected?.year(),
                "is-today": year === dayjs().year(),
              },
            ]}
            disabled={props.calendar.isYearDisabled(year)}
            aria-label={String(year)}
            aria-pressed={
              props.selected && year === props.selected?.year()
                ? "true"
                : "false"
            }
            onClick={() => props.onSelect(year)}
          >
            {year}
          </button>
        )}
      </For>
    </div>
  </div>
);

export const CalendarFooter: Component<{
  todayDisabled: boolean;
  onToday: () => void;
  onSave: () => void;
  onClear: () => void;
}> = (props) => (
  <div class="date-picker-footer is-flex is-justify-content-space-between mt-3 pt-2">
    <button
      type="button"
      class="button is-small is-text has-text-primary-on-scheme"
      disabled={props.todayDisabled}
      onClick={() => props.onToday()}
    >
      Hoy
    </button>
    <button
      type="button"
      class="button is-small is-text has-text-success-on-scheme"
      onClick={() => props.onSave()}
    >
      Guardar
    </button>
    <button
      type="button"
      class="button is-small is-text has-text-danger"
      onClick={() => props.onClear()}
    >
      Limpiar
    </button>
  </div>
);
