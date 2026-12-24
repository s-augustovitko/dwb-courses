import { render, screen, within } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Toast } from "~/components/layout";
import type { Discount } from "~/models";
import { NotificationProvider } from "~/stores";
import { ApiError, errorMessageMapping, Method, request } from "~/utils/api";
import { DiscountModal } from "./DiscountModal";
import { STAFF_REG } from "./testdata";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

const SCHOLARSHIP: Discount = {
  id: "d1",
  discountType: "OTHER",
  name: "Beca",
  hintText: "",
  sortOrder: 1,
  isActive: true,
  prices: [{ currencyCode: "PEN", amountCents: 3000 }],
};
const STAFF: Discount = {
  ...SCHOLARSHIP,
  id: "d2",
  name: "Voluntario",
  prices: [],
};
const AUTOMATIC: Discount = {
  ...SCHOLARSHIP,
  id: "d3",
  discountType: "ALL_SESSIONS",
  name: "Todas las sesiones",
};

function renderModal(
  discounts: () => Promise<Discount[]> = () =>
    Promise.resolve([SCHOLARSHIP, STAFF, AUTOMATIC]),
) {
  vi.mocked(request).mockImplementation(() => discounts());
  const onSave = vi.fn(() => Promise.resolve());
  render(() => (
    <NotificationProvider>
      <Toast />
      <DiscountModal
        reg={STAFF_REG}
        open
        onClose={() => undefined}
        onSave={onSave}
      />
    </NotificationProvider>
  ));
  return onSave;
}

// The select shows once the discounts load.
const loadedSelect = async () =>
  (await screen.findByRole("combobox", {
    name: /Descuento/,
  })) as HTMLSelectElement;

async function fill(discountId: string, amount: string) {
  const select = await loadedSelect();
  await userEvent.selectOptions(select, discountId);
  if (amount) {
    await userEvent.click(screen.getByLabelText(/Monto/));
    await userEvent.paste(amount);
  }
  await userEvent.click(screen.getByRole("button", { name: "Agregar" }));
}

describe("DiscountModal", () => {
  it("offers only the form's manual discounts", async () => {
    renderModal();

    const select = await loadedSelect();
    expect([...select.options].map((o) => o.text)).toEqual([
      "Selecciona un descuento manual",
      "Beca",
      "Voluntario",
    ]);
    expect(request).toHaveBeenCalledWith(
      `form/${STAFF_REG.formId}/discount`,
      Method.GET,
    );
  });

  it.each([
    {
      name: "no discount chosen",
      discountId: "",
      amount: "",
      field: /Descuento/,
      want: "Selecciona un descuento",
    },
    {
      name: "no catalog price and no amount",
      discountId: "d2",
      amount: "",
      field: /Monto/,
      want: "Este descuento no tiene precio en PEN; escribe el monto",
    },
    {
      name: "one cent above sessions and meals",
      discountId: "d1",
      amount: "200.01",
      field: /Monto/,
      want: "No puede superar lo que queda por descontar de sesiones y comidas (S/ 200.00)",
    },
    {
      name: "a zero amount",
      discountId: "d1",
      amount: "0",
      field: /Monto/,
      want: "Debe ser mayor a 0",
    },
  ])(
    "validates in Spanish: $name",
    async ({ discountId, amount, field, want }) => {
      const onSave = renderModal();
      await fill(discountId, amount);

      expect(screen.getByLabelText(field)).toHaveAccessibleErrorMessage(want);
      expect(onSave).not.toHaveBeenCalled();
    },
  );

  it("checks the amount only once a discount is chosen", async () => {
    renderModal();
    await fill("", "");

    expect(screen.getByLabelText(/Monto/)).not.toHaveAccessibleErrorMessage();
  });

  it.each([
    {
      name: "the catalog price",
      discountId: "d1",
      amount: "",
      want: { discountId: "d1" },
    },
    {
      name: "an overridden amount",
      discountId: "d2",
      amount: "12.5",
      want: { discountId: "d2", amountCents: 1250 },
    },
    {
      name: "the whole subtotal",
      discountId: "d1",
      amount: "200",
      want: { discountId: "d1", amountCents: 20000 },
    },
  ])("adds the discount with $name", async ({ discountId, amount, want }) => {
    const onSave = renderModal();
    await fill(discountId, amount);

    expect(onSave).toHaveBeenCalledWith("/discounts", Method.POST, want);
  });

  it("hints the catalog price of the chosen discount", async () => {
    renderModal();
    const select = await loadedSelect();
    const amount = screen.getByLabelText(/Monto/);

    expect(amount).toHaveAccessibleDescription(
      "Déjalo vacío para usar el precio del catálogo",
    );
    await userEvent.selectOptions(select, "d1");
    expect(amount).toHaveAccessibleDescription(
      /^Si lo dejas vacío se usa S\/\s30\.00$/,
    );
    await userEvent.selectOptions(select, "d2");
    expect(amount).toHaveAccessibleDescription("Sin precio de catálogo en PEN");
  });

  it("shows the loading lines until the discounts load", async () => {
    renderModal(() => new Promise(() => undefined));

    expect(
      await screen.findByRole("status", { name: "Cargando" }),
    ).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Agregar" })).toBeDisabled();
  });

  it("shows the error in the modal when the discounts fail to load", async () => {
    renderModal(() => Promise.reject(new ApiError("UNEXPECTED")));

    // The error replaces the loading modal with its own.
    await screen.findByText(errorMessageMapping.UNEXPECTED);
    const dialog = screen.getByRole("dialog");
    expect(
      within(dialog).getByText(errorMessageMapping.UNEXPECTED),
    ).toBeVisible();
    expect(
      within(dialog).getByRole("button", { name: "Agregar" }),
    ).toBeDisabled();
    expect(screen.queryByRole("combobox")).not.toBeInTheDocument();
  });
});
