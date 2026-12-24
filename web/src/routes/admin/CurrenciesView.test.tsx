import { createRouter, memoryHistory } from "@solidjs/router";
import { render, screen, waitFor, within } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { Loading } from "solid-js";
import { describe, expect, it, vi } from "vitest";
import { Toast } from "~/components/layout";
import type { Currency } from "~/models";
import { NotificationProvider, SessionProvider } from "~/stores";
import { captureArtifact } from "~/test/diagnostics";
import { ApiError, Method, request } from "~/utils/api";
import AdminCurrenciesView from "./CurrenciesView";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

const PEN: Currency = {
  code: "PEN",
  displayName: "Soles",
  sortOrder: 1,
  isDefault: true,
};
const USD: Currency = {
  code: "USD",
  displayName: "Dólares",
  sortOrder: 2,
  isDefault: false,
};
const EUR: Currency = {
  code: "EUR",
  displayName: "Euros",
  sortOrder: 1,
  isDefault: false,
};

type Handler = (
  method: Method,
  body?: Record<string, unknown>,
) => Promise<unknown>;

const ALL = ["READ", "WRITE", "ADMIN"];

function renderView(
  handlers: Record<string, Handler> = {},
  permissions = ALL,
  path = "/admin/currencies",
) {
  vi.mocked(request).mockImplementation(
    (path, method, { query, body } = {}) => {
      if (path === "auth/validate") {
        return Promise.resolve({ id: "u1", permissions });
      }
      const handler = handlers[`${method} ${path}`];
      if (handler) return handler(method, body ?? query);
      if (path === "currency" && method === Method.GET) {
        return Promise.resolve(query?.active === "false" ? [EUR] : [PEN, USD]);
      }
      return Promise.resolve(null);
    },
  );

  const Router = createRouter({
    routes: [{ path: "/admin/currencies", component: AdminCurrenciesView }],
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

async function openCreateModal() {
  await userEvent.click(
    await screen.findByRole("button", { name: "Agregar moneda" }),
  );
  return screen.getByRole("dialog");
}

async function submitCreate(code: string, displayName: string) {
  const dialog = await openCreateModal();
  await userEvent.type(within(dialog).getByLabelText(/Código/), code);
  await userEvent.type(within(dialog).getByLabelText(/Nombre/), displayName);
  await userEvent.click(within(dialog).getByRole("button", { name: "Crear" }));
  return dialog;
}

describe("AdminCurrenciesView", () => {
  it("lists the enabled currencies with the default starred", async () => {
    renderView();

    expect(await screen.findByText("Soles")).toBeInTheDocument();
    expect(screen.getByText("Dólares")).toBeInTheDocument();
    expect(screen.getByLabelText("Moneda predeterminada")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("currency", Method.GET, {
      query: {
        active: "true",
      },
    });
  });

  it.each([
    {
      name: "enabled",
      path: "/admin/currencies",
      want: "No hay monedas habilitadas",
    },
    {
      name: "disabled",
      path: "/admin/currencies?active=false",
      want: "No hay monedas deshabilitadas",
    },
  ])("shows the $name tab's empty text", async ({ path, want }) => {
    renderView({ "GET currency": () => Promise.resolve([]) }, ALL, path);

    expect(await screen.findByText(want)).toBeInTheDocument();
  });

  it("keeps the page on screen while the other tab loads", async () => {
    let finish: (value: unknown) => void = () => undefined;
    renderView({
      "GET currency": (_method, query) =>
        query?.active === "false"
          ? new Promise((resolve) => {
              finish = resolve;
            })
          : Promise.resolve([PEN, USD]),
    });
    await screen.findByText("Soles");
    // Links resolve against the document URL, which the memory history doesn't move.
    window.history.replaceState(null, "", "/admin/currencies");

    await userEvent.click(screen.getByRole("link", { name: "Deshabilitados" }));

    await waitFor(() =>
      expect(request).toHaveBeenCalledWith("currency", Method.GET, {
        query: { active: "false" },
      }),
    );
    // The page stays (and keeps its scroll) until the other list lands.
    expect(screen.queryByLabelText("Cargando")).not.toBeInTheDocument();
    expect(screen.getByText("Soles")).toBeInTheDocument();

    finish([EUR]);
    expect(await screen.findByText("Euros")).toBeInTheDocument();
    expect(screen.queryByText("Soles")).not.toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Habilitar Euros" }),
    ).toBeInTheDocument();
  });

  it.each([
    {
      name: "admin",
      permissions: ALL,
      want: { create: true, edit: true, toggle: true, star: true },
    },
    {
      name: "writer",
      permissions: ["READ", "WRITE"],
      want: { create: true, edit: true, toggle: false, star: false },
    },
    {
      name: "reader",
      permissions: ["READ"],
      want: { create: false, edit: false, toggle: false, star: false },
    },
  ])("shows the actions a $name can use", async ({ permissions, want }) => {
    renderView({}, permissions);
    await screen.findByText("Dólares");

    const shown = (name: string) => screen.queryByRole("button", { name });
    expect(Boolean(shown("Agregar moneda"))).toBe(want.create);
    expect(Boolean(shown("Editar Dólares"))).toBe(want.edit);
    expect(Boolean(shown("Deshabilitar Dólares"))).toBe(want.toggle);
    expect(Boolean(shown("Hacer Dólares la moneda predeterminada"))).toBe(
      want.star,
    );
    // The default currency can never be disabled.
    expect(shown("Deshabilitar Soles")).not.toBeInTheDocument();
  });

  it.each([
    { name: "empty code", code: "", want: "Este campo es requerido" },
    {
      name: "short code",
      code: "US",
      want: "Debe ser un código ISO 4217 de 3 letras mayúsculas, ej. USD",
    },
    {
      name: "code outside ISO 4217",
      code: "ABC",
      want: "Debe ser un código ISO 4217 de 3 letras mayúsculas, ej. USD",
    },
  ])("validates the create form in Spanish: $name", async ({ code, want }) => {
    renderView();
    const dialog = await openCreateModal();

    if (code) {
      await userEvent.type(within(dialog).getByLabelText(/Código/), code);
    }
    await userEvent.type(within(dialog).getByLabelText(/Nombre/), "Algo");
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Crear" }),
    );

    expect(await within(dialog).findByText(want)).toBeInTheDocument();
    expect(request).not.toHaveBeenCalledWith("currency", Method.POST, {
      body: expect.anything(),
    });
  });

  it("creates a currency, upper-casing its code", async () => {
    renderView();

    await submitCreate("gbp", "Libras");

    await waitFor(() =>
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument(),
    );
    expect(await screen.findByText("Moneda creada")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("currency", Method.POST, {
      body: {
        code: "GBP",
        displayName: "Libras",
      },
    });
  });

  it.each([
    {
      name: "enabled",
      code: "USD",
      want: "Ya existe la moneda USD",
    },
    {
      name: "disabled",
      code: "EUR",
      want: "La moneda EUR está deshabilitada, habilítala desde Deshabilitados",
    },
  ])("refuses to create an existing $name code", async ({ code, want }) => {
    renderView();

    await submitCreate(code, "Otra");

    expect(await screen.findByText(want)).toBeInTheDocument();
    expect(request).not.toHaveBeenCalledWith("currency", Method.POST, {
      body: expect.anything(),
    });
    await waitFor(() =>
      expect(screen.queryByText("Otra")).not.toBeInTheDocument(),
    );
  });

  it("edits a currency without changing its code", async () => {
    renderView();
    await userEvent.click(
      await screen.findByRole("button", { name: "Editar Dólares" }),
    );
    const dialog = screen.getByRole("dialog");
    expect(within(dialog).getByLabelText(/Código/)).toBeDisabled();
    expect(within(dialog).getByLabelText(/Código/)).toHaveValue("USD");

    const name = within(dialog).getByLabelText(/Nombre/);
    await userEvent.clear(name);
    await userEvent.type(name, "Dólar americano");
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Guardar" }),
    );

    expect(await screen.findByText("Moneda actualizada")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("currency", Method.POST, {
      body: {
        code: "USD",
        displayName: "Dólar americano",
      },
    });
  });

  it("makes a currency the default", async () => {
    renderView();
    await userEvent.click(
      await screen.findByRole("button", {
        name: "Hacer Dólares la moneda predeterminada",
      }),
    );

    expect(
      await screen.findByText("Dólares es ahora la moneda predeterminada"),
    ).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("currency/USD/default", Method.PATCH);
  });

  it("rolls back a failed default change", async () => {
    renderView({
      "PATCH currency/USD/default": () =>
        Promise.reject(new ApiError("UNEXPECTED")),
    });
    await userEvent.click(
      await screen.findByRole("button", {
        name: "Hacer Dólares la moneda predeterminada",
      }),
    );

    await waitFor(() =>
      expect(
        screen.getByRole("button", {
          name: "Hacer Dólares la moneda predeterminada",
        }),
      ).toBeInTheDocument(),
    );
    expect(await screen.findByText(/error inesperado/)).toBeInTheDocument();
    expect(screen.getByLabelText("Moneda predeterminada")).toBeInTheDocument();
  });

  it("disables a currency after a warning", async () => {
    renderView();
    await userEvent.click(
      await screen.findByRole("button", { name: "Deshabilitar Dólares" }),
    );
    const dialog = screen.getByRole("dialog");
    expect(dialog).toHaveTextContent(
      "¿Seguro que deseas deshabilitar Dólares? Se quitará de todos los formularios que la usan.",
    );

    await userEvent.click(
      within(dialog).getByRole("button", { name: "Deshabilitar" }),
    );

    expect(await screen.findByText("Moneda deshabilitada")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("currency/USD/active", Method.PATCH, {
      body: { active: false },
    });
  });

  it("loads, creates and edits without reactivity diagnostics", async () => {
    const saved = [PEN, USD];
    const { artifact } = await captureArtifact(
      async () => {
        renderView({
          "GET currency": (_method, query) =>
            Promise.resolve(query?.active === "false" ? [] : [...saved]),
          "POST currency": (_method, body) => {
            saved.push({ ...USD, ...body, sortOrder: 3 });
            return Promise.resolve(saved[2]);
          },
        });
        await submitCreate("GBP", "Libras");
        await screen.findByText("Moneda creada");
        await userEvent.click(
          screen.getByRole("button", { name: "Editar Dólares" }),
        );
      },
      { scenario: "currencies-create-edit" },
    );

    expect(artifact).toHaveNoDiagnostics({
      // The intended create: the optimistic row shows at
      // once, then the refreshed list (a new array, compared by identity) replaces it.
      allow: ["OPTIMISTIC_REVERTED"],
    });
  });
});
