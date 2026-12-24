import { render, screen, within } from "@solidjs/testing-library";
import { describe, expect, it } from "vitest";
import { ChartDataTable } from "./ChartDataTable";
import type { ChartData } from "./pivot";

const DATA: ChartData = {
  labels: ["Almuerzo", "Cena"],
  groups: [
    {
      key: "PEN",
      name: "Soles",
      series: [
        { name: "Pagado", color: "success", values: [3, 0] },
        { name: "Pendiente", color: "warning", values: [1, 2] },
      ],
      formatValue: (value) => `S/ ${value}`,
    },
  ],
};

describe("ChartDataTable", () => {
  it("lists the chart's values per label, with the column total", () => {
    render(() => <ChartDataTable title="Ingresos" data={DATA} />);

    const table = screen.getByRole("table", { name: "Ingresos · Soles" });
    expect(
      within(table)
        .getAllByRole("columnheader")
        .map((header) => header.textContent),
    ).toEqual(["Categoría", "Pagado", "Pendiente", "Total"]);
    expect(
      within(table)
        .getAllByRole("row")
        .slice(1)
        .map((row) => row.textContent),
    ).toEqual(["AlmuerzoS/ 3S/ 1S/ 4", "CenaS/ 0S/ 2S/ 2"]);
  });

  it("names a table without group by the chart title", () => {
    render(() => (
      <ChartDataTable
        title="Personas"
        data={{ ...DATA, groups: [{ ...DATA.groups[0], name: "" }] }}
      />
    ));

    expect(screen.getByRole("table", { name: "Personas" })).toBeInTheDocument();
  });
});
