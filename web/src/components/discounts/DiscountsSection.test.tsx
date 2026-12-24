import { createRouter, memoryHistory } from "@solidjs/router";
import { render, screen, waitFor, within } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import dayjs from "dayjs";
import { Loading } from "solid-js";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Toast } from "~/components/layout";
import type { Discount, Form } from "~/models";
import AdminFormsEditView from "~/routes/admin/forms/FormsEditView";
import { NotificationProvider, SessionProvider } from "~/stores";
import { captureArtifact } from "~/test/diagnostics";
import { ApiError, Method, request, toSearchParams } from "~/utils/api";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

afterEach(() => {
  vi.unstubAllEnvs();
});

const FORM: Form = {
  id: "f1",
  title: "Curso de Verano",
  description: "",
  showArrivalAndDeparture: false,
  showInsurance: false,
  showEmergencyContact: false,
  disableSessionSelection: false,
  disableMealSelection: false,
  disableDonation: false,
  isEnabled: true,
  currencies: [
    { code: "PEN", displayName: "Soles" },
    { code: "USD", displayName: "Dólares" },
  ],
};
const SCHOLARSHIP: Discount = {
  id: "d1",
  discountType: "OTHER",
  name: "Becado",
  hintText: "Solo con carta",
  sortOrder: 1,
  isActive: true,
  prices: [
    { currencyCode: "PEN", amountCents: 1000 },
    { currencyCode: "USD", amountCents: 300 },
  ],
};
const MEALS: Discount = {
  ...SCHOLARSHIP,
  id: "d2",
  discountType: "MEALS_INCLUDED",
  name: "Comidas gratis",
  sortOrder: 2,
  prices: [
    { currencyCode: "PEN", amountCents: 0 },
    { currencyCode: "USD", amountCents: 0 },
  ],
};

type Handler = (
  method: Method,
  body?: Record<string, unknown>,
) => Promise<unknown>;

function renderView(
  handlers: Record<string, Handler> = {},
  path = "/admin/forms/f1",
) {
  vi.mocked(request).mockImplementation((url, method, { query, body } = {}) => {
    if (url === "auth/validate") {
      return Promise.resolve({
        id: "u1",
        permissions: ["READ", "WRITE", "ADMIN"],
      });
    }
    const handler =
      handlers[`${method} ${url}?${toSearchParams(query)}`] ??
      handlers[`${method} ${url}`];
    if (handler) return handler(method, body);
    if (url === "form/f1") return Promise.resolve(FORM);
    if (url === "form/f1/discount")
      return Promise.resolve([SCHOLARSHIP, MEALS]);
    if (method === Method.GET) return Promise.resolve([]);
    return Promise.resolve(null);
  });

  const Router = createRouter({
    routes: [{ path: "/admin/forms/:id", component: AdminFormsEditView }],
    history: memoryHistory(path),
  });
  render(() => (
    <NotificationProvider>
      <SessionProvider>
        <Toast />
        <Loading fallback={<p>Cargando</p>}>
          <Router />
        </Loading>
      </SessionProvider>
    </NotificationProvider>
  ));
}

async function openSection() {
  await userEvent.click(
    await screen.findByRole("button", { name: /Descuentos/ }),
  );
}

async function openCreateModal() {
  await openSection();
  await userEvent.click(
    screen.getByRole("button", { name: "Agregar descuento" }),
  );
  return screen.getByRole("dialog");
}

// The date picker has its own "Guardar" button; the modal's submit button comes last.
const submitButton = (dialog: HTMLElement, name: string) =>
  within(dialog).getAllByRole("button", { name }).at(-1) as HTMLElement;

// Writers can sort, so each row starts with its drag handle's icon.
const sortableRow = (name: string) =>
  screen.findByRole("row", { name: new RegExp(`^Arrastrable ${name}`) });

describe("DiscountsSection", () => {
  it.each([
    {
      name: "enabled",
      path: "/admin/forms/f1",
      want: "No hay descuentos habilitados",
    },
    {
      name: "disabled",
      path: "/admin/forms/f1?discountsActive=false",
      want: "No hay descuentos deshabilitados",
    },
  ])("shows the $name tab's empty text", async ({ path, want }) => {
    renderView({ "GET form/f1/discount": () => Promise.resolve([]) }, path);
    await openSection();

    expect(screen.getByText(want)).toBeVisible();
  });

  it("lists the discounts with their type and amounts", async () => {
    renderView();
    await openSection();

    const scholarship = await sortableRow("Becado");
    expect(scholarship).toHaveTextContent("Manual");
    expect(scholarship).toHaveTextContent("-");
    expect(scholarship).toHaveTextContent(/S\/\s10\.00, USD\s3\.00/);
    const meals = await sortableRow("Comidas gratis");
    expect(meals).toHaveTextContent("Comidas incluidas");
    expect(meals).toHaveTextContent("Total de comidas");
  });

  // Cutoffs are UTC instants: 2026-12-31 00:00 UTC is 30 Dec 19:00 in Lima (UTC-5).
  it("formats the cutoff instant in the local time zone", async () => {
    vi.stubEnv("TZ", "America/Lima");
    renderView({
      "GET form/f1/discount": () =>
        Promise.resolve([
          {
            ...SCHOLARSHIP,
            discountType: "EARLY_BIRD",
            name: "Inscripción temprana",
            cutoffDate: "2026-12-31T00:00:00Z",
          },
        ]),
    });
    await openSection();

    const row = await sortableRow("Inscripción temprana");
    expect(row).toHaveTextContent("30 de dic del 2026 a las 19:00");
  });

  it.each([
    {
      name: "early bird without cutoff",
      input: { type: "EARLY_BIRD", amount: "5" },
      want: "Este campo es requerido",
    },
    {
      name: "zero amount",
      input: { type: "ALL_SESSIONS", amount: "0" },
      want: "El descuento debe ser mayor a 0",
    },
    {
      name: "empty amount",
      input: { type: "OTHER", amount: "" },
      want: "Este campo es requerido",
    },
  ])("validates the create form in Spanish: $name", async ({ input, want }) => {
    renderView();
    const dialog = await openCreateModal();

    await userEvent.selectOptions(
      within(dialog).getByLabelText(/Tipo de descuento/),
      input.type,
    );
    await userEvent.type(within(dialog).getByLabelText(/Nombre/), "Promo");
    await userEvent.clear(within(dialog).getByLabelText(/Monto \(Soles\)/));
    await userEvent.paste(input.amount);
    await userEvent.clear(within(dialog).getByLabelText(/Monto \(Dólares\)/));
    await userEvent.paste(input.amount);
    await userEvent.click(submitButton(dialog, "Crear"));

    expect((await within(dialog).findAllByText(want)).length).toBeGreaterThan(
      0,
    );
    expect(request).not.toHaveBeenCalledWith("form/f1/discount", Method.POST, {
      body: expect.anything(),
    });
  });

  it("creates an early bird discount with its cutoff", async () => {
    renderView();
    const dialog = await openCreateModal();
    const tomorrow = dayjs().add(1, "day");

    await userEvent.selectOptions(
      within(dialog).getByLabelText(/Tipo de descuento/),
      "EARLY_BIRD",
    );
    await userEvent.type(within(dialog).getByLabelText(/Nombre/), "Preventa");
    await userEvent.click(within(dialog).getByLabelText(/Fecha límite/));
    await userEvent.click(
      within(dialog).getByRole("button", { name: tomorrow.format("LL") }),
    );
    await userEvent.clear(within(dialog).getByLabelText(/Monto \(Soles\)/));
    await userEvent.paste("15");
    await userEvent.clear(within(dialog).getByLabelText(/Monto \(Dólares\)/));
    await userEvent.paste("15");
    await userEvent.click(submitButton(dialog, "Crear"));

    expect(await screen.findByText("Descuento creado")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("form/f1/discount", Method.POST, {
      body: {
        discountType: "EARLY_BIRD",
        name: "Preventa",
        hintText: "",
        cutoffDate: expect.stringMatching(
          new RegExp(`^${tomorrow.format("YYYY-MM-DD")}T\\d{2}:00:00`),
        ),
        prices: [
          { currencyCode: "PEN", amountCents: 1500 },
          { currencyCode: "USD", amountCents: 1500 },
        ],
      },
    });
  });

  it("hides the amounts of a meals included discount and sends them as 0", async () => {
    renderView();
    const dialog = await openCreateModal();

    await userEvent.selectOptions(
      within(dialog).getByLabelText(/Tipo de descuento/),
      "MEALS_INCLUDED",
    );
    await userEvent.type(within(dialog).getByLabelText(/Nombre/), "Comidas");

    expect(within(dialog).queryByLabelText(/Monto/)).not.toBeInTheDocument();
    expect(
      within(dialog).queryByText("Monto a descontar"),
    ).not.toBeInTheDocument();
    await userEvent.click(submitButton(dialog, "Crear"));

    expect(await screen.findByText("Descuento creado")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("form/f1/discount", Method.POST, {
      body: {
        discountType: "MEALS_INCLUDED",
        name: "Comidas",
        hintText: "",
        cutoffDate: undefined,
        prices: [
          { currencyCode: "PEN", amountCents: 0 },
          { currencyCode: "USD", amountCents: 0 },
        ],
      },
    });
  });

  it("puts the discount back and shows the error when the API rejects an edit", async () => {
    renderView({
      "PUT form/f1/discount/d1": () =>
        Promise.reject(new ApiError("BAD_REQUEST")),
    });
    await openSection();
    await userEvent.click(
      screen.getByRole("button", { name: "Editar Becado" }),
    );
    const dialog = screen.getByRole("dialog");
    expect(within(dialog).getByLabelText(/Monto \(Dólares\)/)).toHaveValue(
      "3.00",
    );

    const name = within(dialog).getByLabelText(/Nombre/);
    await userEvent.clear(name);
    await userEvent.type(name, "Beca completa");
    await userEvent.click(submitButton(dialog, "Guardar"));

    expect(
      await screen.findByText(
        "Datos del formulario inválidos, por favor revisa los campos",
      ),
    ).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("form/f1/discount/d1", Method.PUT, {
      body: {
        discountType: "OTHER",
        name: "Beca completa",
        hintText: "Solo con carta",
        cutoffDate: undefined,
        prices: [
          { currencyCode: "PEN", amountCents: 1000 },
          { currencyCode: "USD", amountCents: 300 },
        ],
      },
    });
    await waitFor(() => expect(screen.getByText("Becado")).toBeVisible());
  });

  it("enables a disabled discount optimistically, then reloads the list", async () => {
    let finish: (value: unknown) => void = () => undefined;
    renderView(
      {
        "PATCH form/f1/discount/d1/active": () =>
          new Promise((resolve) => {
            finish = resolve;
          }),
      },
      "/admin/forms/f1?discountsActive=false",
    );
    await openSection();
    expect(
      screen.queryByRole("button", { name: "Agregar descuento" }),
    ).not.toBeInTheDocument();

    await userEvent.click(
      screen.getByRole("button", { name: "Habilitar Becado" }),
    );
    await userEvent.click(
      within(screen.getByRole("dialog")).getByRole("button", {
        name: "Habilitar",
      }),
    );

    await waitFor(() =>
      expect(screen.queryByText("Becado")).not.toBeInTheDocument(),
    );
    expect(request).toHaveBeenCalledWith(
      "form/f1/discount/d1/active",
      Method.PATCH,
      { body: { active: true } },
    );
    vi.mocked(request).mockClear();

    finish(null);
    expect(await screen.findByText("Descuento habilitado")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("form/f1/discount", Method.GET, {
      query: {
        active: "false",
      },
    });
  });

  it("creates and edits a discount without reactivity diagnostics", async () => {
    // The API keeps what was created, so the optimistic row matches the refreshed list.
    const saved = [SCHOLARSHIP];
    const { artifact } = await captureArtifact(
      async () => {
        renderView({
          "GET form/f1/discount": () => Promise.resolve([...saved]),
          "POST form/f1/discount": (_method, body) => {
            saved.push({ ...SCHOLARSHIP, ...body, id: "d3", sortOrder: 2 });
            return Promise.resolve(saved[1]);
          },
        });
        const dialog = await openCreateModal();
        await userEvent.type(within(dialog).getByLabelText(/Nombre/), "Promo");
        await userEvent.clear(within(dialog).getByLabelText(/Monto \(Soles\)/));
        await userEvent.paste("5");
        await userEvent.clear(
          within(dialog).getByLabelText(/Monto \(Dólares\)/),
        );
        await userEvent.paste("5");
        await userEvent.click(submitButton(dialog, "Crear"));
        await screen.findByText("Descuento creado");
        await userEvent.click(
          screen.getByRole("button", { name: "Editar Becado" }),
        );
      },
      { scenario: "discounts-create-edit" },
    );

    expect(artifact).toHaveNoDiagnostics({
      // The intended create: the optimistic row shows at
      // once, then the refreshed list (a new array, compared by identity) replaces it.
      allow: ["OPTIMISTIC_REVERTED"],
    });
  });
});
