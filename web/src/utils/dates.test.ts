import dayjs from "dayjs";
import { describe, expect, it } from "vitest";
import {
  dateInputToUnix,
  dateToDateInput,
  formatCalendarDate,
  formatDateTime,
  formatShortDate,
  toBackendDate,
} from "./dates";

describe("dates", () => {
  it.each([
    { name: "missing", input: undefined, want: "" },
    { name: "Go zero time", input: "0001-01-01T00:00:00Z", want: "" },
    { name: "invalid", input: "no es fecha", want: "" },
  ])("formatDateTime is empty for $name", ({ input, want }) => {
    expect(formatDateTime(input)).toBe(want);
  });

  it.each([
    {
      name: "a calendar date",
      input: "2026-03-05T00:00:00Z",
      want: "5 de mar del 2026",
    },
    { name: "missing", input: undefined, want: "" },
  ])("formatCalendarDate: $name", ({ input, want }) => {
    expect(formatCalendarDate(input)).toBe(want);
  });

  it("formats a short UTC date", () => {
    expect(formatShortDate("2026-03-05T00:00:00Z", true)).toBe("05/03/2026");
    expect(formatShortDate(undefined)).toBe("");
  });

  it("converts calendar days for the API", () => {
    expect(toBackendDate(dayjs("2026-03-05"))).toBe("2026-03-05T00:00:00Z");
    expect(dateToDateInput("2026-03-05T00:00:00Z")).toBe(
      "2026-03-05T00:00:00Z",
    );
    expect(dateToDateInput(null)).toBe("");
  });

  it.each([
    { name: "a date", input: "2026-03-05T00:00:00Z", want: 1772668800 },
    { name: "empty", input: "", want: null },
  ])("dateInputToUnix: $name", ({ input, want }) => {
    expect(dateInputToUnix(input)).toBe(want);
  });
});
