import { createRouter, memoryHistory } from "@solidjs/router";
import { render, screen, waitFor, within } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { Loading } from "solid-js";
import { describe, expect, it, vi } from "vitest";
import { Toast } from "~/components/layout";
import type { Discount, Form } from "~/models";
import { NotificationProvider, SessionProvider } from "~/stores";
import { captureArtifact } from "~/test/diagnostics";
import {
  ApiError,
  errorMessageMapping,
  Method,
  request,
  toSearchParams,
} from "~/utils/api";
import AdminFormsEditView from "./FormsEditView";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

const FORM: Form = {
  id: "f1",
  title: "Curso de Verano",
  description: "Tres días\nen la playa",
  showArrivalAndDeparture: true,
  showInsurance: false,
  showEmergencyContact: false,
  disableSessionSelection: false,
  disableMealSelection: false,
  disableDonation: true,
  isEnabled: true,
  currencies: [
    { code: "PEN", displayName: "Soles" },
    { code: "USD", displayName: "Dólares" },
  ],
};
const CURRENCIES = [
  { code: "PEN", displayName: "Soles", sortOrder: 1, isDefault: true },
  { code: "USD", displayName: "Dólares", sortOrder: 2, isDefault: false },
  { code: "EUR", displayName: "Euros", sortOrder: 3, isDefault: false },
];
const SESSION = {
  id: "s1",
  name: "Sábado",
  hintText: "",
  sortOrder: 1,
  isActive: true,
  sessionDate: "2026-12-20T15:00:00Z",
  prices: [{ currencyCode: "PEN", amountCents: 5000 }],
};
const DISCOUNT: Discount = {
  id: "d1",
  discountType: "OTHER",
  name: "Becado",
  hintText: "",
  sortOrder: 1,
  isActive: true,
  prices: [
    { currencyCode: "PEN", amountCents: 1000 },
    { currencyCode: "USD", amountCents: 300 },
  ],
};

type Handler = (
  method: Method,
  body?: Record<string, unknown>,
) => Promise<unknown>;

function renderView(
  handlers: Record<string, Handler> = {},
  permissions = ["READ", "WRITE", "ADMIN"],
) {
  vi.mocked(request).mockImplementation((url, method, { query, body } = {}) => {
    if (url === "auth/validate") {
      return Promise.resolve({ id: "u1", permissions });
    }
    const handler =
      handlers[`${method} ${url}?${toSearchParams(query)}`] ??
      handlers[`${method} ${url}`];
    if (handler) return handler(method, body);
    if (url === "form/f1") return Promise.resolve(FORM);
    if (url === "currency") return Promise.resolve(CURRENCIES);
    if (url === "form/f1/session") return Promise.resolve([SESSION]);
    if (url === "form/f1/discount") return Promise.resolve([DISCOUNT]);
    if (method === Method.GET) return Promise.resolve([]);
    return Promise.resolve(null);
  });

  const Router = createRouter({
    routes: [{ path: "/admin/forms/:id", component: AdminFormsEditView }],
    history: memoryHistory("/admin/forms/f1"),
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

const confirmDialog = async (button: string) =>
  userEvent.click(
    within(screen.getByRole("dialog")).getByRole("button", { name: button }),
  );

describe("AdminFormsEditView", () => {
  it("loads the active currencies once", async () => {
    renderView();
    await userEvent.click(
      await screen.findByRole("button", { name: "Agregar moneda" }),
    );
    await within(screen.getByRole("dialog")).findByRole("combobox");

    expect(
      vi.mocked(request).mock.calls.filter(([url]) => url === "currency"),
    ).toEqual([["currency", Method.GET, { query: { active: "true" } }]]);
  });

  it("shows the form's details and currencies", async () => {
    renderView();

    expect(
      await screen.findByRole("heading", { name: "Curso de Verano" }),
    ).toBeInTheDocument();
    expect(screen.getByText(/Tres días/)).toBeInTheDocument();
    expect(screen.getByText("Llegada/partida")).toBeInTheDocument();
    expect(screen.getByText("Donaciones deshabilitadas")).toBeInTheDocument();
    expect(screen.queryByText("Seguro")).not.toBeInTheDocument();
    expect(screen.getByRole("cell", { name: "Dólares" })).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Quitar Soles" }),
    ).toBeInTheDocument();
  });

  it("warns about active items without a price in every currency", async () => {
    renderView();

    expect(
      await screen.findByText('Sesión "Sábado": falta precio en Dólares'),
    ).toBeInTheDocument();
    expect(screen.queryByText(/Descuento "Becado"/)).not.toBeInTheDocument();
  });

  it("hides the write actions from read-only users", async () => {
    renderView({}, ["READ"]);

    await screen.findByRole("heading", { name: "Curso de Verano" });
    expect(
      screen.queryByRole("button", { name: "Editar" }),
    ).not.toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: "Agregar moneda" }),
    ).not.toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: "Quitar Soles" }),
    ).not.toBeInTheDocument();
  });

  it("edits the form, updating the page before the API answers", async () => {
    let finish: (value: unknown) => void = () => undefined;
    renderView({
      "PUT form/f1": () =>
        new Promise((resolve) => {
          finish = resolve;
        }),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Editar" }),
    );
    const dialog = screen.getByRole("dialog");
    expect(within(dialog).getByLabelText(/Título/)).toHaveValue(
      "Curso de Verano",
    );
    expect(
      within(dialog).queryByRole("checkbox", { name: "Soles" }),
    ).not.toBeInTheDocument();

    await userEvent.clear(within(dialog).getByLabelText(/Título/));
    await userEvent.type(
      within(dialog).getByLabelText(/Título/),
      "Curso de Invierno",
    );
    await userEvent.click(
      within(dialog).getByRole("checkbox", {
        name: "Mostrar campos de seguro",
      }),
    );
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Guardar" }),
    );

    expect(
      await screen.findByRole("heading", { name: "Curso de Invierno" }),
    ).toBeInTheDocument();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("form/f1", Method.PUT, {
      body: {
        title: "Curso de Invierno",
        description: "Tres días\nen la playa",
        showArrivalAndDeparture: true,
        showInsurance: true,
        showEmergencyContact: false,
        disableSessionSelection: false,
        disableMealSelection: false,
        disableDonation: true,
      },
    });

    finish(null);
    expect(
      await screen.findByText("Formulario actualizado"),
    ).toBeInTheDocument();
  });

  it("edits a form left without currencies", async () => {
    renderView({
      "GET form/f1": () => Promise.resolve({ ...FORM, currencies: [] }),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Editar" }),
    );

    await confirmDialog("Guardar");

    expect(
      await screen.findByText("Formulario actualizado"),
    ).toBeInTheDocument();
  });

  it("says so when the form does not exist", async () => {
    renderView({
      "GET form/f1": () => Promise.reject(new ApiError("NOT_FOUND")),
    });

    expect(
      await screen.findByText("No se encontró el formulario."),
    ).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Volver" })).toHaveAttribute(
      "href",
      "/admin/forms",
    );
    expect(document.title).toMatch(/^Formulario \|/);
  });

  it("disables the form after confirming", async () => {
    renderView();
    await userEvent.click(
      await screen.findByRole("button", { name: "Deshabilitar" }),
    );
    expect(screen.getByRole("dialog")).toHaveTextContent(
      "¿Seguro que deseas deshabilitar Curso de Verano?",
    );

    await confirmDialog("Deshabilitar");

    expect(
      await screen.findByText("Formulario deshabilitado"),
    ).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("form/f1/enabled", Method.PATCH, {
      body: { enabled: false },
    });
  });

  it("keeps the text typed while an earlier change finishes", async () => {
    let finish: (value: unknown) => void = () => undefined;
    let loads = 0;
    renderView({
      "GET form/f1": () => {
        loads += 1;
        return Promise.resolve(structuredClone(FORM));
      },
      "PATCH form/f1/enabled": () =>
        new Promise((resolve) => {
          finish = resolve;
        }),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Deshabilitar" }),
    );
    await confirmDialog("Deshabilitar");
    await userEvent.click(screen.getByRole("button", { name: "Editar" }));
    const title = () =>
      within(screen.getByRole("dialog")).getByLabelText(/Título/);
    await userEvent.clear(title());
    await userEvent.type(title(), "Texto nuevo");

    finish(null);
    await screen.findByText("Formulario deshabilitado");

    await waitFor(() => expect(loads).toBe(2));
    expect(title()).toHaveValue("Texto nuevo");
  });

  it("adds a currency the form does not have yet", async () => {
    // The API keeps the added currency, so the reloaded form still shows it.
    let saved = FORM;
    renderView({
      "GET form/f1": () => Promise.resolve(saved),
      "PUT form/f1/currencies/EUR": () => {
        saved = {
          ...FORM,
          currencies: [
            ...FORM.currencies,
            { code: "EUR", displayName: "Euros" },
          ],
        };
        return Promise.resolve(null);
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Agregar moneda" }),
    );
    const dialog = screen.getByRole("dialog");
    expect(
      within(dialog)
        .getAllByRole("option")
        .map((option) => option.textContent),
    ).toEqual(["Euros"]);

    await userEvent.click(
      within(dialog).getByRole("button", { name: "Agregar" }),
    );

    expect(await screen.findByText("Moneda agregada")).toBeInTheDocument();
    expect(screen.getByRole("cell", { name: "Euros" })).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("form/f1/currencies/EUR", Method.PUT);
  });

  it.each([
    {
      name: "the form has every active currency",
      active: CURRENCIES.slice(0, 2),
      wantDisabled: true,
    },
    { name: "no currency is active", active: [], wantDisabled: true },
    {
      name: "one active currency is missing",
      active: CURRENCIES,
      wantDisabled: false,
    },
  ])(
    "disables adding a currency when $name",
    async ({ active, wantDisabled }) => {
      renderView({
        "GET currency?active=true": () => Promise.resolve(active),
      });

      const button = await screen.findByRole("button", {
        name: "Agregar moneda",
      });
      if (wantDisabled) {
        expect(button).toBeDisabled();
      } else {
        expect(button).toBeEnabled();
      }
    },
  );

  it("shows the error in the modal when the currencies fail to load", async () => {
    renderView({
      "GET currency?active=true": () =>
        Promise.reject(new ApiError("UNEXPECTED")),
    });

    await userEvent.click(
      await screen.findByRole("button", { name: "Agregar moneda" }),
    );

    expect(
      await screen.findByText(errorMessageMapping.UNEXPECTED),
    ).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Agregar" })).toBeDisabled();
  });

  it("puts a removed currency back when the API rejects it", async () => {
    renderView({
      "DELETE form/f1/currencies/USD": () =>
        Promise.reject(new ApiError("CONFLICT")),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Quitar Dólares" }),
    );
    expect(screen.getByRole("dialog")).toHaveTextContent(
      "¿Seguro que deseas quitar Dólares? Sus precios se conservan y volverán si la agregas de nuevo, salvo en las sesiones, comidas y descuentos que edites mientras tanto.",
    );

    await confirmDialog("Quitar");

    expect(
      await screen.findByText(
        "No se puede realizar la acción en el estado actual. Actualiza la página e inténtalo de nuevo.",
      ),
    ).toBeInTheDocument();
    await waitFor(() =>
      expect(screen.getByRole("cell", { name: "Dólares" })).toBeInTheDocument(),
    );
  });

  it("keeps the last currency", async () => {
    renderView({
      "GET form/f1": () =>
        Promise.resolve({ ...FORM, currencies: FORM.currencies.slice(0, 1) }),
    });

    expect(
      await screen.findByText("Un formulario necesita al menos una moneda"),
    ).toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: "Quitar Soles" }),
    ).not.toBeInTheDocument();
  });

  it("keeps the page and its open section while a section's other tab loads", async () => {
    let finish: (value: unknown) => void = () => undefined;
    renderView({
      "GET form/f1/session?active=false": () =>
        new Promise((resolve) => {
          finish = resolve;
        }),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: /Sesiones/ }),
    );
    // Links resolve against the document URL, which the memory history doesn't move.
    window.history.replaceState(null, "", "/admin/forms/f1");

    // Only the open section's tabs are visible.
    await userEvent.click(screen.getByRole("link", { name: "Deshabilitados" }));

    await waitFor(() =>
      expect(request).toHaveBeenCalledWith("form/f1/session", Method.GET, {
        query: { active: "false" },
      }),
    );
    // The page stays (and keeps its scroll) until the other list lands.
    expect(screen.queryByLabelText("Cargando")).not.toBeInTheDocument();
    expect(screen.getByText("Sábado")).toBeVisible();

    finish([{ ...SESSION, id: "s2", name: "Domingo", isActive: false }]);
    expect(await screen.findByText("Domingo")).toBeVisible();
    expect(screen.queryByText("Sábado")).not.toBeInTheDocument();
  });

  it("loads and edits without reactivity diagnostics", async () => {
    const { artifact } = await captureArtifact(
      async () => {
        renderView();
        await userEvent.click(
          await screen.findByRole("button", { name: "Editar" }),
        );
        await userEvent.click(
          within(screen.getByRole("dialog")).getByRole("button", {
            name: "Guardar",
          }),
        );
        await screen.findByText("Formulario actualizado");
      },
      { scenario: "form-edit" },
    );

    expect(artifact).toHaveNoDiagnostics();
  });
});
