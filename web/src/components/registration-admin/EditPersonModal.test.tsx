import { render, screen, within } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import type { Form, IdType, StaffRegistration } from "~/models";
import { NotificationProvider } from "~/stores";
import { ApiError, errorMessageMapping, Method, request } from "~/utils/api";
import { EditPersonModal } from "./EditPersonModal";
import { STAFF_REG } from "./testdata";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

const BASE = `form/${STAFF_REG.formId}`;
const FORM: Form = {
  id: STAFF_REG.formId,
  title: STAFF_REG.formTitle,
  description: "",
  showArrivalAndDeparture: true,
  showInsurance: false,
  showEmergencyContact: false,
  disableSessionSelection: false,
  disableMealSelection: false,
  disableDonation: false,
  isEnabled: true,
  currencies: [{ code: "PEN", displayName: "Soles", isDefault: true }],
};
const ID_TYPES: IdType[] = [
  { id: "dni", label: "DNI", sortOrder: 1, allowLetters: false, maxLen: 8 },
];
const COUNTRIES = [{ name: "Perú", dialCode: "+51", code: "PE" }];

function renderModal(
  reg: StaffRegistration = STAFF_REG,
  form: () => Promise<Form> = () => Promise.resolve(FORM),
) {
  vi.mocked(request).mockImplementation((path) => {
    if (path === BASE) return form();
    if (path === "id-type") return Promise.resolve(ID_TYPES);
    if (path === "public/country") return Promise.resolve(COUNTRIES);
    return Promise.resolve([]);
  });
  const onSave = vi.fn(() => Promise.resolve());
  render(() => (
    <NotificationProvider>
      <EditPersonModal
        reg={reg}
        open
        onClose={() => undefined}
        onSave={onSave}
      />
    </NotificationProvider>
  ));
  return onSave;
}

// The date pickers have a "Guardar" button too; the modal's own comes last.
const save = () =>
  userEvent.click(
    screen.getAllByRole("button", { name: "Guardar" }).at(-1) as HTMLElement,
  );

const PAYLOAD = {
  idTypeId: "dni",
  documentNumber: "12345678",
  firstName: "Ana María",
  lastName: "Quispe Ñahui",
  countryCode: "+51",
  phoneNumber: "987654321",
  email: "ana@example.com",
  arrivalDate: null,
  departureDate: null,
  insuranceProvider: null,
  insurancePolicyNumber: null,
  emergencyContactName: null,
  emergencyContactPhone: null,
  emergencyContactCountryCode: null,
  emergencyContactEmail: null,
};

describe("EditPersonModal", () => {
  it("starts from the person's saved data", async () => {
    renderModal();

    expect(await screen.findByLabelText(/Nombres/)).toHaveValue("Ana María");
    expect(screen.getByLabelText(/Apellidos/)).toHaveValue("Quispe Ñahui");
    expect(screen.getByLabelText(/Número de documento/)).toHaveValue(
      "12345678",
    );
    expect(screen.getByLabelText(/Correo electrónico/)).toHaveValue(
      "ana@example.com",
    );
  });

  it.each([
    {
      name: "no first name",
      label: /Nombres/,
      text: "",
      want: "Este campo es requerido",
    },
    {
      name: "a document of the wrong length",
      label: /Número de documento/,
      text: "123",
      want: "Exactamente 8 dígitos",
    },
    {
      name: "an invalid email",
      label: /Correo electrónico/,
      text: "ana",
      want: "Correo inválido",
    },
  ])("validates in Spanish: $name", async ({ label, text, want }) => {
    const onSave = renderModal();
    const input = await screen.findByLabelText(label);

    await userEvent.clear(input);
    if (text) await userEvent.type(input, text);
    await save();

    expect(input).toHaveAccessibleErrorMessage(want);
    expect(onSave).not.toHaveBeenCalled();
  });

  it("keeps the browser from filling in the staff member's own data", async () => {
    renderModal();

    expect(await screen.findByLabelText(/Nombres/)).toHaveAttribute(
      "autocomplete",
      "off",
    );
    expect(screen.getByLabelText(/Correo electrónico/)).toHaveAttribute(
      "autocomplete",
      "off",
    );
  });

  it("sends the edited person, trimmed and lowercased", async () => {
    const onSave = renderModal();
    const email = await screen.findByLabelText(/Correo electrónico/);

    await userEvent.clear(email);
    await userEvent.type(email, " ANA.Q@Example.com ");
    await save();

    expect(onSave).toHaveBeenCalledWith("", Method.PATCH, {
      ...PAYLOAD,
      email: "ana.q@example.com",
    });
  });

  it("keeps a saved travel date outside today's window", async () => {
    const onSave = renderModal({
      ...STAFF_REG,
      arrivalDate: "2020-01-10T00:00:00Z",
    });
    await screen.findByLabelText(/Nombres/);

    await save();

    expect(onSave).toHaveBeenCalledWith("", Method.PATCH, {
      ...PAYLOAD,
      arrivalDate: Date.UTC(2020, 0, 10) / 1000,
    });
  });

  it("explains a form that could not load", async () => {
    const onSave = renderModal(STAFF_REG, () =>
      Promise.reject(new ApiError("UNEXPECTED")),
    );

    // The error replaces the loading modal with its own.
    await screen.findByText(errorMessageMapping.UNEXPECTED);
    const dialog = screen.getByRole("dialog");
    expect(
      within(dialog).getByText(errorMessageMapping.UNEXPECTED),
    ).toBeVisible();
    expect(
      within(dialog).getByRole("button", { name: "Guardar" }),
    ).toBeDisabled();
    expect(onSave).not.toHaveBeenCalled();
  });
});
