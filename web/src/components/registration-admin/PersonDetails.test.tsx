import { render, screen, within } from "@solidjs/testing-library";
import { describe, expect, it } from "vitest";
import { PersonDetails } from "./PersonDetails";
import { STAFF_REG } from "./testdata";

const rows = () =>
  screen
    .getAllByRole("row")
    .map((row) => [
      within(row).getByRole("rowheader").textContent,
      within(row).getByRole("cell").textContent,
    ]);

describe("PersonDetails", () => {
  it.each([
    {
      name: "only the filled-in rows",
      reg: STAFF_REG,
      want: [
        ["Documento", "DNI 12345678"],
        ["Correo", "ana@example.com"],
        ["Teléfono", "+51 987654321"],
        ["Público", "Local"],
        ["Preferencia de comida", "Regular"],
      ],
    },
    {
      name: "travel, insurance and emergency contact when given",
      reg: {
        ...STAFF_REG,
        audience: "FOREIGNER" as const,
        dietaryPreference: "" as const,
        arrivalDate: "2026-07-09T00:00:00Z",
        departureDate: "2026-07-12T00:00:00Z",
        insuranceProvider: "Rimac",
        insurancePolicyNumber: "P-1",
        emergencyContactName: "Luis",
        emergencyContactCountryCode: "+51",
        emergencyContactPhone: "999888777",
        emergencyContactEmail: "",
      },
      want: [
        ["Documento", "DNI 12345678"],
        ["Correo", "ana@example.com"],
        ["Teléfono", "+51 987654321"],
        ["Público", "Extranjero"],
        ["Llegada", "09/07/2026"],
        ["Salida", "12/07/2026"],
        ["Seguro", "Rimac P-1"],
        ["Contacto de emergencia", "Luis - +51 999888777"],
      ],
    },
  ])("shows $name", ({ reg, want }) => {
    render(() => <PersonDetails reg={reg} />);

    expect(rows()).toEqual(want);
  });
});
