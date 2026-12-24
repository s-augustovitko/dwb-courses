import { render, screen } from "@solidjs/testing-library";
import { describe, expect, it, vi } from "vitest";
import { PaymentDetailsModal } from "./PaymentDetailsModal";

describe("PaymentDetailsModal", () => {
  it("heads each detail with its label", () => {
    render(() => (
      <PaymentDetailsModal
        payment={{
          method: "CASH",
          amountCents: 5000,
          providerReference: "REF-1",
          note: "Pago en recepción",
          createdAt: "2026-03-10T15:00:00Z",
        }}
        onClose={vi.fn()}
      />
    ));

    expect(
      screen.getAllByRole("rowheader").map((header) => header.textContent),
    ).toEqual(["Fecha", "Método", "Referencia", "Nota"]);
  });
});
