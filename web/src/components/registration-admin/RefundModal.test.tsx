import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { createSignal, flush } from "solid-js";
import { describe, expect, it, vi } from "vitest";
import { Method } from "~/utils";
import { RefundModal } from "./RefundModal";
import { STAFF_REG } from "./testdata";

const PAID = {
  ...STAFF_REG,
  status: "PAID" as const,
  paidCents: 22000,
  balanceCents: 0,
};

function renderModal() {
  const onSave = vi.fn(() => Promise.resolve());
  render(() => (
    <RefundModal reg={PAID} open onClose={() => undefined} onSave={onSave} />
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

const submit = () =>
  userEvent.click(screen.getByRole("button", { name: "Registrar reembolso" }));

describe("RefundModal", () => {
  it.each([
    {
      name: "a zero refund",
      amount: "0",
      note: "Duplicado",
      field: /Monto/,
      want: "Debe ser mayor a 0",
    },
    {
      name: "one cent above what was received",
      amount: "220.01",
      note: "Duplicado",
      field: /Monto/,
      want: "No puede superar lo recibido (S/ 220.00)",
    },
    {
      name: "no reason",
      amount: "10",
      note: "",
      field: /Motivo/,
      want: "Este campo es requerido",
    },
    {
      name: "a reason too short",
      amount: "10",
      note: " ab ",
      field: /Motivo/,
      want: "El motivo debe tener al menos 3 caracteres",
    },
    {
      name: "a reason too long",
      amount: "10",
      note: "x".repeat(501),
      field: /Motivo/,
      want: "Máximo 500 caracteres",
    },
  ])("validates in Spanish: $name", async ({ amount, note, field, want }) => {
    const onSave = renderModal();

    await replace(/Monto/, amount);
    await replace(/Motivo/, note);
    await submit();

    expect(screen.getByLabelText(field)).toHaveAccessibleErrorMessage(want);
    expect(onSave).not.toHaveBeenCalled();
  });

  it("counts characters, not UTF-16 units, in the reason", async () => {
    const onSave = renderModal();

    await replace(/Motivo/, "ñ😀é");
    await submit();

    expect(onSave).toHaveBeenCalledWith("/refunds", Method.POST, {
      amountCents: 22000,
      note: "ñ😀é",
      expectedPaidCents: 22000,
    });
  });

  it("sends what was received by default with the trimmed reason", async () => {
    const onSave = renderModal();

    expect(screen.getByLabelText(/Monto/)).toHaveValue("220.00");
    await replace(/Monto/, "50");
    await replace(/Motivo/, "  Pago duplicado  ");
    await submit();

    expect(onSave).toHaveBeenCalledWith("/refunds", Method.POST, {
      amountCents: 5000,
      note: "Pago duplicado",
      expectedPaidCents: 22000,
    });
  });

  it("keeps what was typed when the registration is re-fetched", async () => {
    const [reg, setReg] = createSignal(PAID);
    render(() => (
      <RefundModal
        reg={reg()}
        open
        onClose={() => undefined}
        onSave={() => Promise.resolve()}
      />
    ));

    await replace(/Monto/, "50");
    await replace(/Motivo/, "Pago duplicado");
    setReg({ ...PAID, paidCents: 30000 });
    flush();

    expect(screen.getByLabelText(/Monto/)).toHaveValue("50");
    expect(screen.getByLabelText(/Motivo/)).toHaveValue("Pago duplicado");
  });

  it("sends the paid amount it opened with, even after a re-fetch", async () => {
    const [reg, setReg] = createSignal(PAID);
    const onSave = vi.fn(() => Promise.resolve());
    render(() => (
      <RefundModal reg={reg()} open onClose={() => undefined} onSave={onSave} />
    ));

    await replace(/Monto/, "50");
    await replace(/Motivo/, "Pago duplicado");
    setReg({ ...PAID, paidCents: 30000 });
    flush();
    await submit();

    expect(onSave).toHaveBeenCalledWith("/refunds", Method.POST, {
      amountCents: 5000,
      note: "Pago duplicado",
      expectedPaidCents: 22000,
    });
  });
});
