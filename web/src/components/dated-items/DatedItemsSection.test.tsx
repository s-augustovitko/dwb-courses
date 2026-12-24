import { createRouter, memoryHistory } from "@solidjs/router";
import { render, screen, waitFor, within } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import dayjs from "dayjs";
import { Loading } from "solid-js";
import { describe, expect, it, vi } from "vitest";
import { Toast } from "~/components/layout";
import type { Form } from "~/models";
import AdminFormsEditView from "~/routes/admin/forms/FormsEditView";
import { NotificationProvider, SessionProvider } from "~/stores";
import { captureArtifact } from "~/test/diagnostics";
import { ApiError, Method, request, toSearchParams } from "~/utils/api";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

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
const SATURDAY = {
  id: "s1",
  name: "Sábado",
  hintText: "Mañana",
  sortOrder: 1,
  isActive: true,
  sessionDate: "2026-12-19T14:30:00Z",
  prices: [
    { currencyCode: "PEN", amountCents: 5000 },
    { currencyCode: "USD", amountCents: 1500 },
  ],
};
const SUNDAY = { ...SATURDAY, id: "s2", name: "Domingo", sortOrder: 2 };
const LUNCH = {
  id: "m1",
  name: "Almuerzo",
  hintText: "",
  sortOrder: 1,
  isActive: true,
  mealDate: "2026-12-20T00:00:00Z",
  prices: [{ currencyCode: "PEN", amountCents: 2000 }],
};

type Handler = (
  method: Method,
  body?: Record<string, unknown>,
) => Promise<unknown>;

function renderView(
  handlers: Record<string, Handler> = {},
  permissions = ["READ", "WRITE", "ADMIN"],
  path = "/admin/forms/f1",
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
    if (url === "form/f1/session") return Promise.resolve([SATURDAY, SUNDAY]);
    if (url === "form/f1/meal") return Promise.resolve([LUNCH]);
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

// Opens a section's accordion; the other sections stay hidden.
async function openSection(title: "Sesiones" | "Comidas") {
  await userEvent.click(
    await screen.findByRole("button", { name: new RegExp(title) }),
  );
}

async function openCreateModal(title: "Sesiones" | "Comidas") {
  await openSection(title);
  const noun = title === "Sesiones" ? "sesión" : "comida";
  await userEvent.click(
    screen.getByRole("button", { name: `Agregar ${noun}` }),
  );
  return screen.getByRole("dialog");
}

// The date picker has its own "Guardar" button; the modal's submit button comes last.
const submitButton = (dialog: HTMLElement, name: string) =>
  within(dialog).getAllByRole("button", { name }).at(-1) as HTMLElement;

async function pickToday(dialog: HTMLElement) {
  await userEvent.click(within(dialog).getByLabelText(/Fecha/));
  await userEvent.click(within(dialog).getByRole("button", { name: "Hoy" }));
}

// Writers can sort, so each row starts with its drag handle's icon.
const sortableRow = (name: string) =>
  screen.findByRole("row", { name: new RegExp(`^Arrastrable ${name}`) });

describe("DatedItemsSection", () => {
  it("lists the sessions with their date and prices", async () => {
    renderView();
    await openSection("Sesiones");
    const row = await sortableRow("Sábado");
    expect(row).toHaveTextContent(dayjs(SATURDAY.sessionDate).format("LLL"));
    expect(row).toHaveTextContent(/S\/\s50\.00, USD\s15\.00/);
  });

  it("shows a meal's calendar day and its missing prices", async () => {
    renderView();
    await openSection("Comidas");

    const row = await sortableRow("Almuerzo");
    expect(row).toHaveTextContent("20 de dic del 2026");
    expect(row).toHaveTextContent("USD: falta precio");
  });

  it.each([
    {
      name: "disabled sessions",
      title: "Sesiones" as const,
      path: "/admin/forms/f1?sessionsActive=false",
      want: "No hay sesiones deshabilitadas",
    },
    {
      name: "disabled meals",
      title: "Comidas" as const,
      path: "/admin/forms/f1?mealsActive=false",
      want: "No hay comidas deshabilitadas",
    },
  ])("shows the empty text of $name", async ({ title, path, want }) => {
    renderView(
      {
        "GET form/f1/session": () => Promise.resolve([]),
        "GET form/f1/meal": () => Promise.resolve([]),
      },
      undefined,
      path,
    );
    await openSection(title);

    expect(screen.getByText(want)).toBeVisible();
  });

  it("shows the empty text and no actions to read-only users", async () => {
    renderView({ "GET form/f1/meal": () => Promise.resolve([]) }, ["READ"]);
    await openSection("Comidas");

    expect(screen.getByText("No hay comidas habilitadas")).toBeVisible();
    expect(
      screen.queryByRole("button", { name: "Agregar comida" }),
    ).not.toBeInTheDocument();
  });

  it.each([
    {
      name: "empty name",
      input: { name: "" },
      want: "Este campo es requerido",
    },
    {
      name: "name too long",
      input: { name: "a".repeat(101) },
      want: "Máximo 100 caracteres",
    },
    {
      name: "hint too long",
      input: { hint: "a".repeat(65) },
      want: "Máximo 64 caracteres",
    },
    {
      name: "empty price",
      input: { price: "" },
      want: "Este campo es requerido",
    },
    {
      name: "price past the limit",
      input: { price: "1000000.01" },
      want: "Monto inválido. Máximo 1000000.00, hasta 2 decimales",
    },
  ])("validates the create form in Spanish: $name", async ({ input, want }) => {
    renderView();
    const dialog = await openCreateModal("Comidas");

    await userEvent.click(within(dialog).getByLabelText(/Nombre/));
    await userEvent.paste(input.name ?? "Cena");
    if (input.hint) {
      await userEvent.click(within(dialog).getByLabelText("Texto de ayuda"));
      await userEvent.paste(input.hint);
    }
    await pickToday(dialog);
    const price = within(dialog).getByLabelText(/Precio \(Soles\)/);
    await userEvent.clear(price);
    if (input.price !== "") await userEvent.type(price, input.price ?? "10");
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Crear" }),
    );

    expect(await within(dialog).findByText(want)).toBeInTheDocument();
    expect(request).not.toHaveBeenCalledWith("form/f1/meal", Method.POST, {
      body: expect.anything(),
    });
  });

  it("asks for the date", async () => {
    renderView();
    const dialog = await openCreateModal("Comidas");

    await userEvent.type(within(dialog).getByLabelText(/Nombre/), "Cena");
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Crear" }),
    );

    expect(
      await within(dialog).findByText("Este campo es requerido"),
    ).toBeInTheDocument();
  });

  it("creates a meal, showing it before the API answers", async () => {
    let finish: (value: unknown) => void = () => undefined;
    renderView({
      "POST form/f1/meal": () =>
        new Promise((resolve) => {
          finish = resolve;
        }),
    });
    const dialog = await openCreateModal("Comidas");

    await userEvent.type(within(dialog).getByLabelText(/Nombre/), "Cena");
    await userEvent.type(
      within(dialog).getByLabelText("Texto de ayuda"),
      "Vegana",
    );
    await pickToday(dialog);
    const pen = within(dialog).getByLabelText(/Precio \(Soles\)/);
    await userEvent.clear(pen);
    await userEvent.type(pen, "25,5");
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Crear" }),
    );

    await waitFor(() =>
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument(),
    );
    expect(screen.getByText("Cena")).toBeVisible();
    expect(request).toHaveBeenCalledWith("form/f1/meal", Method.POST, {
      body: {
        name: "Cena",
        hintText: "Vegana",
        mealDate: `${dayjs().format("YYYY-MM-DD")}T00:00:00Z`,
        prices: [
          { currencyCode: "PEN", amountCents: 2550 },
          { currencyCode: "USD", amountCents: 0 },
        ],
      },
    });
    vi.mocked(request).mockClear();

    finish({ ...LUNCH, id: "m2", name: "Cena" });
    expect(await screen.findByText("Comida creada")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("form/f1/meal", Method.GET, {
      query: {
        active: "true",
      },
    });
  });

  it("removes the new session and shows the error when prices don't match the currencies", async () => {
    renderView({
      "POST form/f1/session": () => Promise.reject(new ApiError("BAD_REQUEST")),
    });
    const dialog = await openCreateModal("Sesiones");

    await userEvent.type(within(dialog).getByLabelText(/Nombre/), "Lunes");
    await pickToday(dialog);
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Crear" }),
    );

    expect(
      await screen.findByText(
        "Datos del formulario inválidos, por favor revisa los campos",
      ),
    ).toBeInTheDocument();
    await waitFor(() =>
      expect(screen.queryByText("Lunes")).not.toBeInTheDocument(),
    );
  });

  it("edits a session with its current values", async () => {
    renderView();
    await openSection("Sesiones");
    await userEvent.click(
      screen.getByRole("button", { name: "Editar Sábado" }),
    );
    const dialog = screen.getByRole("dialog");

    expect(within(dialog).getByLabelText(/Nombre/)).toHaveValue("Sábado");
    expect(within(dialog).getByLabelText(/Precio \(Dólares\)/)).toHaveValue(
      "15.00",
    );
    const usd = within(dialog).getByLabelText(/Precio \(Dólares\)/);
    await userEvent.clear(usd);
    await userEvent.type(usd, "20");
    await userEvent.click(submitButton(dialog, "Guardar"));

    expect(await screen.findByText("Sesión actualizada")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("form/f1/session/s1", Method.PUT, {
      body: {
        name: "Sábado",
        hintText: "Mañana",
        sessionDate: SATURDAY.sessionDate,
        prices: [
          { currencyCode: "PEN", amountCents: 5000 },
          { currencyCode: "USD", amountCents: 2000 },
        ],
      },
    });
  });

  it("edits an old session without changing its date", async () => {
    const old = { ...SATURDAY, sessionDate: "2020-01-04T14:30:00Z" };
    renderView({ "GET form/f1/session": () => Promise.resolve([old]) });
    await openSection("Sesiones");
    await userEvent.click(
      screen.getByRole("button", { name: "Editar Sábado" }),
    );
    const dialog = screen.getByRole("dialog");
    const name = within(dialog).getByLabelText(/Nombre/);
    await userEvent.clear(name);
    await userEvent.type(name, "Retiro");
    await userEvent.click(submitButton(dialog, "Guardar"));

    expect(await screen.findByText("Sesión actualizada")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("form/f1/session/s1", Method.PUT, {
      body: expect.objectContaining({
        name: "Retiro",
        sessionDate: old.sessionDate,
      }),
    });
  });

  it("reorders the sessions with the keyboard", async () => {
    // jsdom has no layout: stack the rows 40px apart so dnd-kit can find the row below.
    vi.spyOn(Element.prototype, "getBoundingClientRect").mockImplementation(
      function (this: Element) {
        const row = this.closest("tr");
        const top = row
          ? [...(row.parentElement?.children ?? [])].indexOf(row) * 40
          : 0;
        return new DOMRect(0, top, 400, row ? 40 : 0);
      },
    );
    renderView();
    await openSection("Sesiones");
    const handle = await screen.findByRole("button", { name: "Mover Sábado" });

    handle.focus();
    await userEvent.keyboard(" ");
    await userEvent.keyboard("{ArrowDown}");
    await userEvent.keyboard(" ");

    await waitFor(() =>
      expect(request).toHaveBeenCalledWith(
        "form/f1/session/order",
        Method.PATCH,
        {
          body: {
            items: [
              { id: "s2", order: 1 },
              { id: "s1", order: 2 },
            ],
          },
        },
      ),
    );
  });

  it("disables a session optimistically, then reloads the list", async () => {
    let finish: (value: unknown) => void = () => undefined;
    renderView({
      "PATCH form/f1/session/s1/active": () =>
        new Promise((resolve) => {
          finish = resolve;
        }),
    });
    await openSection("Sesiones");
    await userEvent.click(
      screen.getByRole("button", { name: "Deshabilitar Sábado" }),
    );
    expect(screen.getByRole("dialog")).toHaveTextContent(
      "¿Seguro que deseas deshabilitar Sábado?",
    );

    await userEvent.click(
      within(screen.getByRole("dialog")).getByRole("button", {
        name: "Deshabilitar",
      }),
    );

    await waitFor(() =>
      expect(screen.queryByText("Sábado")).not.toBeInTheDocument(),
    );
    expect(request).toHaveBeenCalledWith(
      "form/f1/session/s1/active",
      Method.PATCH,
      { body: { active: false } },
    );
    vi.mocked(request).mockClear();

    finish(null);
    expect(await screen.findByText("Sesión deshabilitada")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("form/f1/session", Method.GET, {
      query: {
        active: "true",
      },
    });
  });

  it("edits a session and opens the create form without reactivity diagnostics", async () => {
    // The date picker stays closed: its calendar's compute time depends on the machine's load.
    // The API keeps the edit, so the optimistic name matches the refreshed list.
    let saved = [SATURDAY, SUNDAY];
    const { artifact } = await captureArtifact(
      async () => {
        renderView({
          "GET form/f1/session": () => Promise.resolve([...saved]),
          "PUT form/f1/session/s1": (_method, body) => {
            saved = [{ ...SATURDAY, ...body }, SUNDAY];
            return Promise.resolve(null);
          },
        });
        await openSection("Sesiones");
        await userEvent.click(
          screen.getByRole("button", { name: "Editar Sábado" }),
        );
        const dialog = screen.getByRole("dialog");
        await userEvent.type(within(dialog).getByLabelText(/Nombre/), " 2");
        await userEvent.click(submitButton(dialog, "Guardar"));
        await screen.findByText("Sesión actualizada");
        await userEvent.click(
          screen.getByRole("button", { name: "Agregar sesión" }),
        );
      },
      { scenario: "dated-items-edit-create" },
    );

    expect(artifact).toHaveNoDiagnostics();
  });
});
