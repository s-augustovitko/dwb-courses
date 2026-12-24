import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import type { StaffRegistration } from "~/models";
import { Method } from "~/utils";
import { DonationModal } from "./DonationModal";
import { STAFF_REG } from "./testdata";

function renderModal(reg: StaffRegistration = STAFF_REG) {
  const onSave = vi.fn(() => Promise.resolve());
  render(() => (
    <DonationModal reg={reg} open onClose={() => undefined} onSave={onSave} />
  ));
  return onSave;
}

async function typeAmount(text: string) {
  const input = screen.getByLabelText(/Monto/);
  await userEvent.clear(input);
  if (text) {
    await userEvent.click(input);
    await userEvent.paste(text);
  }
  await userEvent.click(screen.getByRole("button", { name: "Guardar" }));
}

describe("DonationModal", () => {
  it.each([
    { name: "a new amount", text: "15", want: 1500 },
    { name: "the maximum", text: "10000", want: 1_000_000 },
    { name: "empty removes it", text: "", want: 0 },
    { name: "zero removes it", text: "0", want: 0 },
  ])("sends the donation in cents: $name", async ({ text, want }) => {
    const onSave = renderModal();

    await typeAmount(text);

    expect(onSave).toHaveBeenCalledWith("/donation", Method.PUT, {
      donationCents: want,
    });
  });

  it.each([
    {
      name: "the default maximum",
      maxDonationCents: 1_000_000,
      text: "10000.01",
      want: "Monto inválido. Máximo 10000.00, hasta 2 decimales",
    },
    {
      name: "a lower server maximum",
      maxDonationCents: 5000,
      text: "50.01",
      want: "Monto inválido. Máximo 50.00, hasta 2 decimales",
    },
  ])(
    "rejects one cent above $name",
    async ({ maxDonationCents, text, want }) => {
      const onSave = renderModal({ ...STAFF_REG, maxDonationCents });

      await typeAmount(text);

      expect(screen.getByLabelText(/Monto/)).toHaveAccessibleErrorMessage(want);
      expect(onSave).not.toHaveBeenCalled();
    },
  );

  it.each([
    { name: "keeping the donation", text: "20", want: 0 },
    { name: "removing it", text: "", want: 1 },
  ])(
    "only removes the donation of a form without donations: $name",
    async ({ text, want }) => {
      const onSave = renderModal({ ...STAFF_REG, disableDonation: true });

      await typeAmount(text);

      expect(onSave).toHaveBeenCalledTimes(want);
      expect(
        Boolean(screen.queryByText("Este formulario no acepta donaciones")),
      ).toBe(want === 0);
    },
  );

  it.each([
    {
      name: "starts from the current donation",
      reg: STAFF_REG,
      wantValue: "20.00",
      wantHint: "Déjalo vacío para quitar la donación",
    },
    {
      name: "explains a form without donations",
      reg: { ...STAFF_REG, donationCents: 0, disableDonation: true },
      wantValue: "",
      wantHint:
        "Este formulario no acepta donaciones; déjalo vacío para quitarla",
    },
  ])("$name", ({ reg, wantValue, wantHint }) => {
    renderModal(reg);

    const amount = screen.getByLabelText(/Monto/);
    expect(amount).toHaveValue(wantValue);
    expect(amount).toHaveAccessibleDescription(wantHint);
  });
});
