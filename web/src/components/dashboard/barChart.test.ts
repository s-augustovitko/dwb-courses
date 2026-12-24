import { describe, expect, it } from "vitest";
import {
  chartStyle,
  columnTotal,
  fitLabel,
  formatValue,
  totalLabelSpace,
} from "./barChart";
import type { ChartData, ChartGroup } from "./pivot";

const group: ChartGroup = {
  key: "PEN",
  name: "Soles",
  series: [
    { name: "Pagado", color: "success", values: [3, 0] },
    { name: "Pendiente", color: "warning", values: [2, 0] },
  ],
};

describe("fitLabel", () => {
  it.each([
    { name: "fits", label: "lun 1", width: 100, want: "lun 1" },
    {
      name: "cut to the column",
      label: "lun 1 | Meditación",
      width: 70,
      want: "lun 1 | M…",
    },
    {
      name: "never under six characters",
      label: "lun 1 | Meditación",
      width: 10,
      want: "lun 1…",
    },
  ])("$name", ({ label, width, want }) => {
    expect(fitLabel(label, width)).toBe(want);
  });
});

describe("totals", () => {
  it.each([
    { name: "sums the stack", labelIndex: 0, want: 5 },
    { name: "empty column", labelIndex: 1, want: 0 },
  ])("$name", ({ labelIndex, want }) => {
    expect(columnTotal(group, labelIndex)).toBe(want);
  });

  it.each([
    { name: "plain number", formatter: undefined, want: "1.5" },
    {
      name: "group format",
      formatter: (v: number) => `S/ ${v}`,
      want: "S/ 1.5",
    },
  ])("formats a value: $name", ({ formatter, want }) => {
    expect(formatValue({ ...group, formatValue: formatter }, 1.5)).toBe(want);
  });

  it.each([
    { name: "no groups", input: 0, want: 20 },
    { name: "one group", input: 1, want: 20 },
    { name: "three groups", input: 3, want: 48 },
  ])("leaves room for the total lines: $name", ({ input, want }) => {
    expect(totalLabelSpace(input)).toBe(want);
  });
});

describe("chartStyle", () => {
  it.each([
    {
      name: "single group",
      groups: [group],
      want: {
        "--ct-bar-width": "28px",
        "--ct-series-a": "var(--bulma-success)",
        "--ct-series-b": "var(--bulma-warning)",
      },
    },
    {
      name: "grouped columns are narrower",
      groups: [group, { ...group, key: "USD" }],
      want: {
        "--ct-bar-width": "20px",
        "--ct-series-a": "var(--bulma-success)",
        "--ct-series-b": "var(--bulma-warning)",
      },
    },
    { name: "no groups", groups: [], want: { "--ct-bar-width": "28px" } },
  ])("$name", ({ groups, want }) => {
    const data: ChartData = { labels: ["a", "b"], groups };
    expect(chartStyle(data)).toEqual(want);
  });
});
