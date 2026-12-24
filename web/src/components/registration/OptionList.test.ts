import { describe, expect, it, vi } from "vitest";
import type { PublicOption } from "~/models";
import { dayOptions, idsForMode } from "./OptionList";
import { TEST_FORM } from "./testdata";

const OPTIONS: PublicOption[] = [
  ...TEST_FORM.sessions,
  {
    ...TEST_FORM.sessions[0],
    id: "s3",
    date: "2026-07-11T20:00:00Z",
  },
];

describe("idsForMode", () => {
  it.each([
    { name: "no mode yet", mode: "", days: [], currency: "PEN", want: [] },
    { name: "none", mode: "NONE", days: [], currency: "PEN", want: [] },
    {
      name: "all",
      mode: "ALL",
      days: [],
      currency: "PEN",
      want: ["s1", "s2", "s3"],
    },
    {
      name: "all, skipping the unpriced",
      mode: "ALL",
      days: [],
      currency: "USD",
      want: ["s1", "s3"],
    },
    {
      name: "one day",
      mode: "DAY",
      days: ["2026-07-11"],
      currency: "PEN",
      want: ["s2", "s3"],
    },
    {
      name: "one day, skipping the unpriced",
      mode: "DAY",
      days: ["2026-07-11"],
      currency: "USD",
      want: ["s3"],
    },
    { name: "no day", mode: "DAY", days: [], currency: "PEN", want: [] },
    {
      name: "one by one",
      mode: "EACH",
      days: [],
      currency: "PEN",
      want: undefined,
    },
  ])("selects for $name", ({ mode, days, currency, want }) => {
    // Days are local calendar days; Lima puts each test session on its stated date.
    vi.stubEnv("TZ", "America/Lima");

    expect(idsForMode(mode, days, OPTIONS, currency)).toEqual(want);
  });
});

describe("dayOptions", () => {
  it.each([
    {
      name: "admin order is not calendar order",
      options: [OPTIONS[1], OPTIONS[0], OPTIONS[2]],
      currency: "PEN",
      want: ["2026-07-10", "2026-07-11"],
    },
    {
      name: "a day without a price in the currency is left out",
      options: [OPTIONS[1]],
      currency: "USD",
      want: [],
    },
    { name: "no options", options: [], currency: "PEN", want: [] },
  ])(
    "lists the days in calendar order: $name",
    ({ options, currency, want }) => {
      vi.stubEnv("TZ", "America/Lima");

      expect(dayOptions(options, currency).map((day) => day.value)).toEqual(
        want,
      );
    },
  );
});
