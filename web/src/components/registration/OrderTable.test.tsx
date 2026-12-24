import { render, screen, within } from "@solidjs/testing-library";
import { describe, expect, it } from "vitest";
import { formatCents } from "~/utils";
import { OrderTable } from "./OrderTable";
import { TEST_CART } from "./testdata";

describe("OrderTable", () => {
  it("heads each total row with its label", () => {
    render(() => <OrderTable order={TEST_CART} paidCents={5000} />);

    const totals = ["Total", "Saldo pendiente"].map((label) => {
      const row = screen.getByRole("rowheader", { name: label }).closest("tr");
      return within(row as HTMLElement).getAllByRole("cell")[0].textContent;
    });
    expect(totals).toEqual([
      formatCents("PEN", 14500),
      formatCents("PEN", 9500),
    ]);
  });
});
