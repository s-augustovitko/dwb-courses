import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import type { StaffRegistration } from "~/models";
import { Method } from "~/utils";
import { CancelModal } from "./CancelModal";
import { STAFF_REG } from "./testdata";

function renderModal(reg: StaffRegistration) {
  const onSave = vi.fn(() => Promise.resolve());
  render(() => (
    <CancelModal reg={reg} open onClose={() => undefined} onSave={onSave} />
  ));
  return onSave;
}

const submit = () =>
  userEvent.click(screen.getByRole("button", { name: "Cancelar inscripción" }));

describe("CancelModal", () => {
  it("cancels an order without money right away", async () => {
    const onSave = renderModal(STAFF_REG);

    expect(screen.getByRole("dialog")).toHaveTextContent(
      "¿Cancelar la inscripción de Ana María Quispe Ñahui? Su enlace público dejará de funcionar y podrá inscribirse de nuevo.",
    );
    expect(screen.queryByRole("checkbox")).not.toBeInTheDocument();
    await submit();

    expect(onSave).toHaveBeenCalledWith("/cancel", Method.POST, {
      confirmReceivedMoney: false,
    });
  });

  it("asks to confirm the money an order received", async () => {
    const onSave = renderModal({ ...STAFF_REG, paidCents: 5000 });

    expect(screen.getByRole("dialog")).toHaveTextContent(
      "Esta inscripción recibió S/ 50.00. Registra primero un reembolso si corresponde.",
    );
    await submit();
    const confirm = screen.getByRole("checkbox", {
      name: "Entiendo que se recibió dinero",
    });
    expect(confirm).toHaveAccessibleErrorMessage(
      "Confirma que se recibió dinero",
    );
    expect(onSave).not.toHaveBeenCalled();

    await userEvent.click(confirm);
    await submit();

    expect(onSave).toHaveBeenCalledWith("/cancel", Method.POST, {
      confirmReceivedMoney: true,
    });
  });
});
