import { render, screen } from "@solidjs/testing-library";
import { describe, expect, it } from "vitest";
import type { DashboardEarning } from "~/models";
import { columnClass, EarningsBoxes } from "./EarningsBoxes";

const PEN: DashboardEarning = {
  currencyCode: "PEN",
  totalCents: 123_450,
  paidCents: 22_000,
};
const USD: DashboardEarning = {
  currencyCode: "USD",
  totalCents: 5_000,
  paidCents: 0,
};

describe("EarningsBoxes", () => {
  it("shows the total and paid amounts of each currency", () => {
    render(() => <EarningsBoxes earnings={[PEN, USD]} />);

    expect(
      screen.getByRole("region", { name: "Ingresos en PEN" }),
    ).toHaveTextContent(
      /^Ingresos totales\s*S\/\s1,234\.50\s*Ingresos actuales\s*S\/\s220\.00$/,
    );
    expect(
      screen.getByRole("region", { name: "Ingresos en USD" }),
    ).toHaveTextContent(
      /^Ingresos totales\s*USD\s50\.00\s*Ingresos actuales\s*USD\s0\.00$/,
    );
  });

  it.each([
    { name: "one currency", input: 1, want: "is-full" },
    { name: "two currencies", input: 2, want: "is-half" },
    { name: "three currencies", input: 3, want: "is-one-third" },
    { name: "four currencies", input: 4, want: "is-one-third" },
  ])("sizes the boxes for $name", ({ input, want }) => {
    expect(columnClass(input)).toBe(want);
  });

  it("says when there are no earnings", () => {
    render(() => <EarningsBoxes earnings={[]} />);

    expect(screen.getByText("Sin ingresos registrados")).toBeInTheDocument();
    expect(screen.queryByRole("region")).not.toBeInTheDocument();
  });
});
