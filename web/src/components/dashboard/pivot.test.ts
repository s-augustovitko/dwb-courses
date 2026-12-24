import { describe, expect, it } from "vitest";
import { DIETARY_SERIES, itemLabel, pivot, STATUS_SERIES } from "./pivot";

type Row = {
  item: string;
  currency?: string;
  status: string;
  people: number;
};

const config = {
  labelKey: (row: Row) => row.item,
  label: (row: Row) => `Item ${row.item}`,
  seriesKey: (row: Row) => row.status,
  value: (row: Row) => row.people,
  categories: [
    { key: "PAID", name: "Pagado", color: "success" as const },
    { key: "PENDING", name: "Pendiente", color: "warning" as const },
  ],
};

const values = (rows: Row[], grouped = false) =>
  pivot(
    rows,
    grouped
      ? {
          ...config,
          groupKey: (row) => row.currency ?? "",
          groupName: (row) => `Moneda ${row.currency}`,
        }
      : config,
  );

describe("pivot", () => {
  it.each([
    {
      name: "no rows",
      rows: [],
      want: { labels: [], groups: [] },
    },
    {
      name: "one row",
      rows: [{ item: "a", status: "PAID", people: 3 }],
      want: {
        labels: ["Item a"],
        groups: [
          {
            key: "",
            name: "",
            series: [
              { name: "Pagado", color: "success", values: [3] },
              { name: "Pendiente", color: "warning", values: [0] },
            ],
          },
        ],
      },
    },
    {
      name: "labels in row order, repeated rows summed",
      rows: [
        { item: "b", status: "PENDING", people: 1 },
        { item: "a", status: "PAID", people: 2 },
        { item: "b", status: "PENDING", people: 4 },
        { item: "a", status: "PENDING", people: 5 },
      ],
      want: {
        labels: ["Item b", "Item a"],
        groups: [
          {
            key: "",
            name: "",
            series: [
              { name: "Pagado", color: "success", values: [0, 2] },
              { name: "Pendiente", color: "warning", values: [5, 5] },
            ],
          },
        ],
      },
    },
    {
      name: "unknown category left out",
      rows: [
        { item: "a", status: "DRAFT", people: 9 },
        { item: "a", status: "PAID", people: 1 },
      ],
      want: {
        labels: ["Item a"],
        groups: [
          {
            key: "",
            name: "",
            series: [
              { name: "Pagado", color: "success", values: [1] },
              { name: "Pendiente", color: "warning", values: [0] },
            ],
          },
        ],
      },
    },
  ])("$name", ({ rows, want }) => {
    expect(values(rows)).toEqual(want);
  });

  it("splits each label into groups in row order", () => {
    const data = values(
      [
        { item: "a", currency: "USD", status: "PAID", people: 10 },
        { item: "a", currency: "PEN", status: "PENDING", people: 20 },
        { item: "b", currency: "USD", status: "PENDING", people: 30 },
      ],
      true,
    );

    expect(data.labels).toEqual(["Item a", "Item b"]);
    expect(data.groups).toEqual([
      {
        key: "USD",
        name: "Moneda USD",
        series: [
          { name: "Pagado", color: "success", values: [10, 0] },
          { name: "Pendiente", color: "warning", values: [0, 30] },
        ],
      },
      {
        key: "PEN",
        name: "Moneda PEN",
        series: [
          { name: "Pagado", color: "success", values: [0, 0] },
          { name: "Pendiente", color: "warning", values: [20, 0] },
        ],
      },
    ]);
  });
});

describe("series", () => {
  it("counts every status but drafts and cancellations", () => {
    expect(STATUS_SERIES.map((status) => [status.key, status.name])).toEqual([
      ["PENDING", "Pendiente"],
      ["PARTIALLY_PAID", "Pago parcial"],
      ["PAID", "Pagado"],
      ["PARTIALLY_REFUNDED", "Reembolso parcial"],
      ["REFUNDED", "Reembolsado"],
    ]);
  });

  it("names people without meals", () => {
    expect(DIETARY_SERIES.map((diet) => diet.name)).toEqual([
      "Regular",
      "Vegetariano",
      "Sin comidas",
    ]);
  });
});

describe("itemLabel", () => {
  const date = (row: { date: string }) => row.date;

  it.each([
    {
      name: "one form",
      rows: [
        { date: "lun 1", name: "Mañana", formTitle: "Verano" },
        { date: "mar 2", name: "Tarde", formTitle: "Verano" },
      ],
      want: ["lun 1 | Mañana", "mar 2 | Tarde"],
    },
    {
      name: "several forms add the form title",
      rows: [
        { date: "lun 1", name: "Mañana", formTitle: "Verano" },
        { date: "mar 2", name: "Tarde", formTitle: "Otoño" },
      ],
      want: ["lun 1 | Mañana | Verano", "mar 2 | Tarde | Otoño"],
    },
    {
      name: "empty parts skipped",
      rows: [{ date: "", name: "Mañana", formTitle: "Verano" }],
      want: ["Mañana"],
    },
  ])("$name", ({ rows, want }) => {
    expect(rows.map(itemLabel(rows, date))).toEqual(want);
  });
});
