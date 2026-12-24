import { createRouter, memoryHistory } from "@solidjs/router";
import { render, screen, waitFor, within } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { Loading } from "solid-js";
import { describe, expect, it, vi } from "vitest";
import { Toast } from "~/components/layout";
import type { Currency, FormListItem } from "~/models";
import { NotificationProvider, SessionProvider } from "~/stores";
import { captureArtifact } from "~/test/diagnostics";
import { ApiError, Method, request, toSearchParams } from "~/utils/api";
import AdminFormsView from "./FormsView";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

const SUMMER: FormListItem = {
  id: "summer",
  title: "Curso de Verano",
  isEnabled: true,
  sessionCount: 1,
  mealCount: 2,
  currenciesCount: 2,
  mainCurrency: "PEN",
  updatedAt: "2026-12-01T15:00:00Z",
};
const WINTER: FormListItem = {
  ...SUMMER,
  id: "winter",
  title: "Retiro de Invierno",
  sessionCount: 3,
  mealCount: 1,
  currenciesCount: 1,
};
const PEN: Currency = {
  code: "PEN",
  displayName: "Soles",
  isDefault: true,
  sortOrder: 1,
} as Currency;

type Handler = (
  method: Method,
  body?: Record<string, unknown>,
) => Promise<unknown>;

function renderView(
  handlers: Record<string, Handler> = {},
  path = "/admin/forms",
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
    if (url === "form") return Promise.resolve([SUMMER, WINTER]);
    if (url === "currency") return Promise.resolve([PEN]);
    return Promise.resolve(null);
  });

  const Router = createRouter({
    routes: [
      { path: "/admin/forms", component: AdminFormsView },
      {
        path: "/admin/forms/:id",
        component: () => <p>Página del formulario</p>,
      },
    ],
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
    await screen.findByRole("button", { name: "Crear formulario" }),
  );
  return screen.getByRole("dialog");
}

describe("AdminFormsView", () => {
  it("loads the active currencies once", async () => {
    renderView();
    await openCreateModal();

    expect(
      vi.mocked(request).mock.calls.filter(([url]) => url === "currency"),
    ).toEqual([["currency", Method.GET, { query: { active: "true" } }]]);
  });

  it("lists the enabled forms with their counts", async () => {
    renderView();

    const row = await screen.findByRole("row", { name: /Curso de Verano/ });
    expect(row).toHaveTextContent("1 sesión");
    expect(row).toHaveTextContent("2 comidas");
    expect(row).toHaveTextContent("PEN (2 monedas)");
    expect(screen.getByText("3 sesiones")).toBeInTheDocument();
    expect(screen.getByText("PEN (1 moneda)")).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "Editar Curso de Verano" }),
    ).toHaveAttribute("href", "/admin/forms/summer");
    expect(request).toHaveBeenCalledWith("form", Method.GET, {
      query: {
        enabled: "true",
      },
    });
  });

  it("shows read-only state tags and view links without write permission", async () => {
    renderView({}, "/admin/forms", ["READ"]);

    expect(await screen.findAllByText("Habilitado")).toHaveLength(2);
    expect(
      screen.queryByRole("button", { name: "Crear formulario" }),
    ).not.toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "Ver Curso de Verano" }),
    ).toBeInTheDocument();
  });

  it.each([
    {
      name: "enabled",
      path: "/admin/forms",
      want: "No hay formularios habilitados",
    },
    {
      name: "disabled",
      path: "/admin/forms?enabled=false",
      want: "No hay formularios deshabilitados",
    },
  ])("shows the $name tab's empty text", async ({ path, want }) => {
    renderView({ "GET form": () => Promise.resolve([]) }, path);

    expect(await screen.findByText(want)).toBeInTheDocument();
  });

  it("names each row's state button and the tabs after what they act on", async () => {
    renderView();

    expect(
      await screen.findByRole("button", {
        name: "Deshabilitar Retiro de Invierno",
      }),
    ).toBeInTheDocument();
    expect(
      within(
        screen.getByRole("navigation", { name: "Formularios" }),
      ).getAllByRole("link"),
    ).toHaveLength(2);
  });

  it.each([
    {
      name: "enabled tab",
      path: "/admin/forms",
      input: "otoño",
      want: 'No hay resultados para "otoño"',
    },
    {
      name: "disabled tab",
      path: "/admin/forms?enabled=false",
      input: " otoño ",
      want: 'No hay resultados para "otoño"',
    },
  ])(
    "says when a search matches nothing: $name",
    async ({ path, input, want }) => {
      renderView({}, path);
      await screen.findByText("Curso de Verano");

      await userEvent.type(screen.getByLabelText("Buscar"), input);

      expect(screen.getByText(want)).toBeInTheDocument();
    },
  );

  it.each([
    { name: "by title", input: "invierno", want: ["Retiro de Invierno"] },
    { name: "no match", input: "otoño", want: [] },
  ])("filters the list while typing: $name", async ({ input, want }) => {
    renderView();
    await screen.findByText("Curso de Verano");

    await userEvent.type(screen.getByLabelText("Buscar"), input);

    const titles = screen
      .queryAllByRole("link", { name: /^Editar / })
      .map((link) => link.getAttribute("aria-label")?.replace("Editar ", ""));
    expect(titles).toEqual(want);
  });

  it("keeps the page on screen while the other tab loads", async () => {
    let finish: (value: unknown) => void = () => undefined;
    renderView({
      "GET form?enabled=false": () =>
        new Promise((resolve) => {
          finish = resolve;
        }),
    });
    await screen.findByText("Curso de Verano");
    // Links resolve against the document URL, which the memory history doesn't move.
    window.history.replaceState(null, "", "/admin/forms");

    await userEvent.click(screen.getByRole("link", { name: "Deshabilitados" }));

    await waitFor(() =>
      expect(request).toHaveBeenCalledWith("form", Method.GET, {
        query: { enabled: "false" },
      }),
    );
    // The page stays (and keeps its scroll) until the other list lands.
    expect(screen.queryByLabelText("Cargando")).not.toBeInTheDocument();
    expect(screen.getByText("Curso de Verano")).toBeInTheDocument();

    finish([{ ...WINTER, isEnabled: false }]);
    expect(await screen.findByText("Retiro de Invierno")).toBeInTheDocument();
    expect(screen.queryByText("Curso de Verano")).not.toBeInTheDocument();
  });

  it.each([
    {
      name: "empty title",
      input: { title: "", currency: true },
      want: "Este campo es requerido",
    },
    {
      name: "title too long",
      input: { title: "a".repeat(201), currency: true },
      want: "Máximo 200 caracteres",
    },
    {
      name: "no currency",
      input: { title: "Curso", currency: false },
      want: "Selecciona al menos una moneda",
    },
  ])("validates the create form in Spanish: $name", async ({ input, want }) => {
    renderView();
    const dialog = await openCreateModal();

    if (input.title) {
      await userEvent.click(within(dialog).getByLabelText(/Título/));
      await userEvent.paste(input.title);
    }
    if (input.currency) {
      await userEvent.click(
        within(dialog).getByRole("checkbox", { name: "Soles" }),
      );
    }
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Crear" }),
    );

    expect(await within(dialog).findByText(want)).toBeInTheDocument();
    expect(request).not.toHaveBeenCalledWith("form", Method.POST, {
      body: expect.anything(),
    });
  });

  it("creates a form and opens its page", async () => {
    renderView({
      "POST form": () => Promise.resolve({ ...SUMMER, id: "autumn" }),
    });
    const dialog = await openCreateModal();

    await userEvent.type(
      within(dialog).getByLabelText(/Título/),
      "Curso de Otoño",
    );
    await userEvent.type(
      within(dialog).getByLabelText("Descripción"),
      "Tres días",
    );
    await userEvent.click(
      within(dialog).getByRole("checkbox", { name: "Soles" }),
    );
    await userEvent.click(
      within(dialog).getByRole("checkbox", {
        name: "Deshabilitar donaciones",
      }),
    );
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Crear" }),
    );

    expect(
      await screen.findByText("Página del formulario"),
    ).toBeInTheDocument();
    expect(screen.getByText("Formulario creado")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("form", Method.POST, {
      body: {
        title: "Curso de Otoño",
        description: "Tres días",
        isEnabled: true,
        currencies: ["PEN"],
        showArrivalAndDeparture: false,
        showInsurance: false,
        showEmergencyContact: false,
        disableSessionSelection: false,
        disableMealSelection: false,
        disableDonation: true,
      },
    });
  });

  it("keeps the create modal open and shows the API error", async () => {
    renderView({
      "POST form": () => Promise.reject(new ApiError("BAD_REQUEST")),
    });
    const dialog = await openCreateModal();

    await userEvent.type(within(dialog).getByLabelText(/Título/), "Curso");
    await userEvent.click(
      within(dialog).getByRole("checkbox", { name: "Soles" }),
    );
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Crear" }),
    );

    expect(
      await screen.findByText(
        "Datos del formulario inválidos, por favor revisa los campos",
      ),
    ).toBeInTheDocument();
    expect(screen.getByRole("dialog")).toBeInTheDocument();
  });

  it("disables a form optimistically, then reloads the list", async () => {
    let finish: (value: unknown) => void = () => undefined;
    renderView({
      "PATCH form/summer/enabled": () =>
        new Promise((resolve) => {
          finish = resolve;
        }),
    });
    await userEvent.click(
      await screen.findByRole("button", {
        name: "Deshabilitar Curso de Verano",
      }),
    );
    const dialog = screen.getByRole("dialog");
    expect(dialog).toHaveTextContent(
      "¿Seguro que deseas deshabilitar Curso de Verano?",
    );

    await userEvent.click(
      within(dialog).getByRole("button", { name: "Deshabilitar" }),
    );

    await waitFor(() =>
      expect(screen.queryByText("Curso de Verano")).not.toBeInTheDocument(),
    );
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("form/summer/enabled", Method.PATCH, {
      body: { enabled: false },
    });
    vi.mocked(request).mockClear();

    finish(null);
    expect(
      await screen.findByText("Formulario deshabilitado"),
    ).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("form", Method.GET, {
      query: {
        enabled: "true",
      },
    });
  });

  it("puts a form back when disabling it fails", async () => {
    renderView({
      "PATCH form/summer/enabled": () =>
        Promise.reject(new ApiError("CONFLICT")),
    });
    await userEvent.click(
      await screen.findByRole("button", {
        name: "Deshabilitar Curso de Verano",
      }),
    );
    await userEvent.click(
      within(screen.getByRole("dialog")).getByRole("button", {
        name: "Deshabilitar",
      }),
    );

    expect(
      await screen.findByText(
        "No se puede realizar la acción en el estado actual. Actualiza la página e inténtalo de nuevo.",
      ),
    ).toBeInTheDocument();
    expect(await screen.findByText("Curso de Verano")).toBeInTheDocument();
  });

  it("loads, searches and creates without reactivity diagnostics", async () => {
    const { artifact } = await captureArtifact(
      async () => {
        renderView({
          "POST form": () => Promise.resolve({ ...SUMMER, id: "autumn" }),
        });
        await screen.findByText("Curso de Verano");
        await userEvent.type(screen.getByLabelText("Buscar"), "verano");
        const dialog = await openCreateModal();
        await userEvent.type(within(dialog).getByLabelText(/Título/), "Otoño");
        await userEvent.click(
          within(dialog).getByRole("checkbox", { name: "Soles" }),
        );
        await userEvent.click(
          within(dialog).getByRole("button", { name: "Crear" }),
        );
        await screen.findByText("Página del formulario");
      },
      { scenario: "forms-search-create" },
    );

    expect(artifact).toHaveNoDiagnostics();
  });
});
