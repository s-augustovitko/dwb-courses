import dayjs, { type Dayjs, type OpUnitType } from "dayjs";
import { type Accessor, createMemo, createSignal } from "solid-js";

type View = "day" | "month" | "year";

export const WEEKDAY_LABELS = Array.from({ length: 7 }, (_, day) =>
  dayjs().day(day).format("dd"),
);

const YEARS_PER_PAGE = 12;

// 6 full weeks (42 days) always covers a month, including its leading and
// trailing days from the adjacent months.
function buildDays(date: Dayjs): Dayjs[] {
  const firstOfMonth = date.startOf("month");
  const gridStart = firstOfMonth.subtract(firstOfMonth.day(), "day");
  return Array.from({ length: 42 }, (_, i) => gridStart.add(i, "day"));
}

export function clampTimeUnit(value: number, max: number): number {
  return Math.min(max, Math.max(0, Math.trunc(value)));
}

export function defaultTime(): Dayjs {
  return dayjs().minute(0).second(0).millisecond(0);
}

/** The calendar's shown month and view, its grids, and the limits that disable them. */
export function createCalendar(
  minDate: Accessor<Dayjs | undefined>,
  maxDate: Accessor<Dayjs | undefined>,
) {
  const [view, setView] = createSignal<View>("day");
  const [viewMonth, setViewMonth] = createSignal(dayjs());

  const days = createMemo(() => buildDays(viewMonth()));
  const months = createMemo(() =>
    Array.from({ length: 12 }, (_, i) => viewMonth().month(i)),
  );
  const yearPageStart = createMemo(
    () => Math.floor(viewMonth().year() / YEARS_PER_PAGE) * YEARS_PER_PAGE,
  );
  const years = createMemo(() =>
    Array.from({ length: YEARS_PER_PAGE }, (_, i) => yearPageStart() + i),
  );

  const isDayDisabled = (day: Dayjs) => {
    const min = minDate();
    const max = maxDate();
    return (
      (Boolean(min) && day.isBefore(min, "day")) ||
      (Boolean(max) && day.isAfter(max, "day"))
    );
  };

  const isMonthDisabled = (month: Dayjs) => {
    const min = minDate();
    const max = maxDate();
    return (
      (Boolean(min) && month.isBefore(min, "month")) ||
      (Boolean(max) && month.isAfter(max, "month"))
    );
  };

  const isYearDisabled = (year: number) => {
    const min = minDate();
    const max = maxDate();
    const anchor = viewMonth().year(year);
    return (
      (Boolean(min) && anchor.isBefore(min, "year")) ||
      (Boolean(max) && anchor.isAfter(max, "year"))
    );
  };

  const stepUnit = (): OpUnitType => (view() === "month" ? "year" : "month");

  const isPrevDisabled = () => {
    const min = minDate();
    if (!min) return false;
    if (view() === "year") return yearPageStart() - 1 < min.year();
    return !viewMonth().isAfter(min, stepUnit());
  };

  const isNextDisabled = () => {
    const max = maxDate();
    if (!max) return false;
    if (view() === "year") {
      return yearPageStart() + YEARS_PER_PAGE > max.year();
    }
    return !viewMonth().isBefore(max, stepUnit());
  };

  const goPrev = () => {
    if (view() === "day") setViewMonth((m) => m.subtract(1, "month"));
    else if (view() === "month") setViewMonth((m) => m.subtract(1, "year"));
    else setViewMonth((m) => m.subtract(YEARS_PER_PAGE, "year"));
  };

  const goNext = () => {
    if (view() === "day") setViewMonth((m) => m.add(1, "month"));
    else if (view() === "month") setViewMonth((m) => m.add(1, "year"));
    else setViewMonth((m) => m.add(YEARS_PER_PAGE, "year"));
  };

  const headerLabel = () => {
    if (view() === "day") return viewMonth().format("MMM [de] YYYY");
    if (view() === "month") return viewMonth().format("YYYY");
    return `${yearPageStart()} - ${yearPageStart() + YEARS_PER_PAGE - 1}`;
  };

  const drillUp = () => {
    if (view() === "day") setView("month");
    else if (view() === "month") setView("year");
  };

  return {
    view,
    setView,
    viewMonth,
    setViewMonth,
    days,
    months,
    years,
    isDayDisabled,
    isMonthDisabled,
    isYearDisabled,
    isPrevDisabled,
    isNextDisabled,
    goPrev,
    goNext,
    headerLabel,
    drillUp,
  };
}

export type Calendar = ReturnType<typeof createCalendar>;
