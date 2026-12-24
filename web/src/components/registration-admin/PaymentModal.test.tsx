import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Method } from "~/utils";
import { PaymentModal } from "./PaymentModal";
import { STAFF_REG } from "./testdata";

function renderModal() {
  const onSave = vi.fn(() => Promise.resolve());
  render(() => (
    <PaymentModal
      reg={STAFF_REG}
      open
      onClose={() => undefined}
      onSave={onSave}
    />
  ));
  return onSave;
}

async function replace(label: RegExp, text: string) {
  const input = screen.getByLabelText(label);
  await userEvent.clear(input);
  if (text) {
    await userEvent.click(input);
    await userEvent.paste(text);
  }
}

describe("PaymentModal", () => {
  it.each([
    {
      name: "empty amount",
      label: /Monto/,
      text: "",
      want: "Este campo es requerido",
    },
    {
      name: "zero amount",
      label: /Monto/,
      text: "0",
      want: "Debe ser mayor a 0",
    },
    {
      name: "amount over the balance",
      label: /Monto/,
      text: "220.01",
      want: "No puede superar el saldo (S/ 220.00)",
    },
    {
      name: "reference too long",
      label: /Referencia/,
      text: "r".repeat(101),
      want: "Máximo 100 caracteres",
    },
    {
      name: "reference with a line break",
      label: /Referencia/,
      text: "a\u0007b",
      want: "No puede contener saltos de línea ni caracteres especiales",
    },
    {
      name: "note too long",
      label: /Nota/,
      text: "n".repeat(501),
      want: "Máximo 500 caracteres",
    },
  ])("validates in Spanish: $name", async ({ label, text, want }) => {
    const onSave = renderModal();

    await replace(label, text);
    await userEvent.click(screen.getByRole("button", { name: "Registrar" }));

    expect(screen.getByLabelText(label)).toHaveAccessibleErrorMessage(want);
    expect(onSave).not.toHaveBeenCalled();
  });

  it.each([
    {
      name: "defaults pay the whole balance in cash",
      input: {},
      want: {
        method: "CASH",
        amountCents: 22000,
        note: null,
        providerReference: null,
        expectedPaidCents: 0,
      },
    },
    {
      name: "a partial transfer with trimmed reference and note",
      input: {
        method: "BANK_TRANSFER",
        amount: "50,5",
        reference: "  OP-123  ",
        note: " Pagó en ventanilla\nsegunda línea ",
      },
      want: {
        method: "BANK_TRANSFER",
        amountCents: 5050,
        note: "Pagó en ventanilla\nsegunda línea",
        providerReference: "OP-123",
        expectedPaidCents: 0,
      },
    },
  ])("sends the payment: $name", async ({ input, want }) => {
    const onSave = renderModal();

    if (input.method) {
      await userEvent.selectOptions(
        screen.getByLabelText(/Método/),
        input.method,
      );
    }
    if (input.amount) await replace(/Monto/, input.amount);
    if (input.reference) await replace(/Referencia/, input.reference);
    if (input.note) await replace(/Nota/, input.note);
    await userEvent.click(screen.getByRole("button", { name: "Registrar" }));

    expect(onSave).toHaveBeenCalledWith("/payments", Method.POST, want);
  });

  it("starts from the balance of the registration it opens for", () => {
    renderModal();

    expect(screen.getByLabelText(/Monto/)).toHaveValue("220.00");
    expect(screen.getByLabelText(/Método/)).toHaveValue("CASH");
  });
});
