import { render, screen, within } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Toast } from "~/components/layout";
import type { Form, StaffRegistration } from "~/models";
import { NotificationProvider } from "~/stores";
import { ApiError, errorMessageMapping, Method, request } from "~/utils/api";
import { EditItemsModal } from "./EditItemsModal";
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
  showArrivalAndDeparture: false,
  showInsurance: false,
  showEmergencyContact: false,
  disableSessionSelection: false,
  disableMealSelection: false,
  disableDonation: false,
  isEnabled: true,
  currencies: [{ code: "PEN", displayName: "Soles", isDefault: true }],
};
const price = (amountCents: number) => [{ currencyCode: "PEN", amountCents }];
const SESSIONS = [
  {
    id: "s1",
    name: "Sesión de apertura",
    hintText: "",
    prices: price(10000),
    sessionDate: "2026-07-10T15:00:00Z",
  },
  {
    id: "s2",
    name: "Sesión de cierre",
    hintText: "",
    prices: price(6000),
    sessionDate: "2026-07-11T15:00:00Z",
  },
];
const MEALS = [
  {
    id: "m1",
    name: "Almuerzo",
    hintText: "",
    prices: price(2500),
    mealDate: "2026-07-10T00:00:00Z",
  },
];

function renderModal(
  reg: StaffRegistration = STAFF_REG,
  form: () => Promise<Form> = () => Promise.resolve(FORM),
) {
  vi.mocked(request).mockImplementation((path) => {
    if (path === BASE) return form();
    if (path === `${BASE}/session`) return Promise.resolve(SESSIONS);
    if (path === `${BASE}/meal`) return Promise.resolve(MEALS);
    return Promise.resolve(null);
  });
  const onSave = vi.fn(() => Promise.resolve());
  render(() => (
    <NotificationProvider>
      <Toast />
      <EditItemsModal
        reg={reg}
        open
        onClose={() => undefined}
        onSave={onSave}
      />
    </NotificationProvider>
  ));
  return onSave;
}

async function toggle(group: string, option: RegExp) {
  await userEvent.click(
    await screen.findByRole("button", { name: new RegExp(group) }),
  );
  await userEvent.click(screen.getByRole("checkbox", { name: option }));
}

const save = () =>
  userEvent.click(screen.getByRole("button", { name: "Guardar" }));

describe("EditItemsModal", () => {
  it("starts from the order's items, priced as the order holds them", async () => {
    renderModal({
      ...STAFF_REG,
      sessions: [
        ...STAFF_REG.sessions,
        {
          manual: false,
          lineId: "l3",
          itemId: "gone",
          name: "Sesión retirada",
          amountCents: 4000,
        },
      ],
    });

    expect(
      await screen.findByRole("checkbox", {
        name: /^Sesión de apertura.*S\/\s150\.00$/,
      }),
    ).toBeChecked();
    expect(
      screen.getByRole("checkbox", { name: /^Sesión de cierre.*S\/\s60\.00$/ }),
    ).not.toBeChecked();
    expect(
      screen.getByRole("checkbox", {
        name: /^Sesión retirada \(ya incluida\).*S\/\s40\.00$/,
      }),
    ).toBeChecked();
    expect(
      screen.getByRole("checkbox", { name: /^Almuerzo.*S\/\s50\.00$/ }),
    ).toBeChecked();
    expect(screen.getByRole("radio", { name: "Regular" })).toBeChecked();
  });

  it.each([
    {
      name: "no session in a form with session selection",
      form: FORM,
      field: "Sesiones",
      want: "Selecciona al menos una sesión",
    },
    {
      name: "nothing at all in a form without session selection",
      form: { ...FORM, disableSessionSelection: true },
      field: "Sesiones",
      want: "Selecciona al menos una sesión o comida",
    },
  ])("validates in Spanish: $name", async ({ form, field, want }) => {
    const onSave = renderModal(STAFF_REG, () => Promise.resolve(form));

    await toggle("Sesiones", /^Sesión de apertura/);
    await toggle("Comidas", /^Almuerzo/);
    await save();

    expect(
      screen.getByRole("button", { name: new RegExp(field) }),
    ).toHaveAccessibleErrorMessage(want);
    expect(onSave).not.toHaveBeenCalled();
  });

  it("takes out every session of a form without session selection", async () => {
    const onSave = renderModal(STAFF_REG, () =>
      Promise.resolve({ ...FORM, disableSessionSelection: true }),
    );

    await toggle("Sesiones", /^Sesión de apertura/);
    await save();

    expect(onSave).toHaveBeenCalledWith("/items", Method.PUT, {
      sessionIds: [],
      mealIds: ["m1"],
      dietaryPreference: "REGULAR",
      overrides: [],
    });
  });

  it("saves a meals-only registration but not an empty one", async () => {
    const onSave = renderModal({ ...STAFF_REG, sessions: [] });

    await toggle("Comidas", /^Almuerzo/);
    await save();

    expect(
      screen.getByRole("button", { name: /Sesiones/ }),
    ).toHaveAccessibleErrorMessage("Selecciona al menos una sesión o comida");
    expect(onSave).not.toHaveBeenCalled();

    await userEvent.click(screen.getByRole("checkbox", { name: /^Almuerzo/ }));
    await save();

    expect(onSave).toHaveBeenCalledWith("/items", Method.PUT, {
      sessionIds: [],
      mealIds: ["m1"],
      dietaryPreference: "REGULAR",
      overrides: [],
    });
  });

  it("asks for the dietary preference when a meal is added", async () => {
    const onSave = renderModal({
      ...STAFF_REG,
      meals: [],
      dietaryPreference: "",
    });

    expect(
      await screen.findByRole("button", { name: /Sesiones/ }),
    ).toBeInTheDocument();
    expect(
      screen.queryByRole("radio", { name: "Regular" }),
    ).not.toBeInTheDocument();
    await toggle("Comidas", /^Almuerzo/);
    await save();

    expect(
      screen.getByRole("group", { name: /Preferencia de comida/ }),
    ).toHaveAccessibleErrorMessage("Selecciona la preferencia de comida");
    expect(onSave).not.toHaveBeenCalled();
  });

  it("sends the new items with the price typed for an added one", async () => {
    const onSave = renderModal();

    await toggle("Sesiones", /^Sesión de cierre/);
    const override = screen.getByLabelText(
      "Precio de Sesión de cierre (opcional)",
    );
    await userEvent.type(override, "80");
    await save();

    expect(onSave).toHaveBeenCalledWith("/items", Method.PUT, {
      sessionIds: ["s1", "s2"],
      mealIds: ["m1"],
      dietaryPreference: "REGULAR",
      overrides: [{ itemId: "s2", priceCents: 8000 }],
    });
  });

  it("drops the price of an item unselected again and the diet without meals", async () => {
    const onSave = renderModal();

    await toggle("Sesiones", /^Sesión de cierre/);
    await userEvent.type(
      screen.getByLabelText("Precio de Sesión de cierre (opcional)"),
      "80",
    );
    await userEvent.click(
      screen.getByRole("checkbox", { name: /^Sesión de cierre/ }),
    );
    await toggle("Comidas", /^Almuerzo/);
    await save();

    expect(screen.queryByLabelText(/Precio de/)).not.toBeInTheDocument();
    expect(onSave).toHaveBeenCalledWith("/items", Method.PUT, {
      sessionIds: ["s1"],
      mealIds: [],
      dietaryPreference: "",
      overrides: [],
    });
  });

  it("saves when an invalid price was typed for an item unselected again", async () => {
    const onSave = renderModal();

    await toggle("Sesiones", /^Sesión de cierre/);
    await userEvent.type(
      screen.getByLabelText("Precio de Sesión de cierre (opcional)"),
      "9999999",
    );
    await userEvent.click(
      screen.getByRole("checkbox", { name: /^Sesión de cierre/ }),
    );
    await save();

    expect(onSave).toHaveBeenCalledWith("/items", Method.PUT, {
      sessionIds: ["s1"],
      mealIds: ["m1"],
      dietaryPreference: "REGULAR",
      overrides: [],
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

  it("shows the loading lines until the form loads", async () => {
    renderModal(STAFF_REG, () => new Promise(() => undefined));

    expect(
      await screen.findByRole("status", { name: "Cargando" }),
    ).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Guardar" })).toBeDisabled();
  });
});
