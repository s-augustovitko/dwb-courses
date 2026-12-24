import { createRouter, memoryHistory } from "@solidjs/router";
import { render, screen, waitFor, within } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { Loading } from "solid-js";
import { describe, expect, it, vi } from "vitest";
import { Toast } from "~/components/layout";
import type { FormListItem, RegistrationListItem } from "~/models";
import { NotificationProvider, SessionProvider } from "~/stores";
import { captureArtifact } from "~/test/diagnostics";
import { Method, type Query, request } from "~/utils/api";
import AdminRegistrationsView from "./RegistrationsView";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

const FORM: FormListItem = {
  id: "f1",
  title: "Curso de Meditación de Verano",
  isEnabled: true,
  sessionCount: 3,
  mealCount: 2,
  currenciesCount: 2,
  mainCurrency: "PEN",
  updatedAt: "2026-12-01T10:00:00Z",
};
const OLD_FORM: FormListItem = {
  ...FORM,
  id: "f2",
  title: "Retiro de Otoño",
  isEnabled: false,
};

const ANA: RegistrationListItem = {
  orderId: "o1",
  status: "PENDING",
  formId: "f1",
  formTitle: FORM.title,
  firstName: "Ana María",
  lastName: "Quispe Ñahui",
  documentNumber: "12345678",
  email: "ana@example.com",
  currencyCode: "PEN",
  totalCents: 22000,
  paidCents: 2000,
  createdAt: "2026-12-17T10:00:00Z",
};
const LUIS: RegistrationListItem = {
  ...ANA,
  orderId: "o2",
  status: "PAID",
  firstName: "Luis",
  lastName: "Pérez",
  paidCents: 22000,
};

type ListQuery = Query;

function renderView(
  list: (query: ListQuery) => Promise<unknown> = () =>
    Promise.resolve({ items: [ANA, LUIS], hasMore: false }),
  url = "/admin/registrations",
) {
  vi.mocked(request).mockImplementation((path, _method, { query } = {}) => {
    if (path === "auth/validate") {
      return Promise.resolve({ id: "u1", permissions: ["READ", "WRITE"] });
    }
    if (path === "form") {
      return Promise.resolve(query?.enabled === "true" ? [FORM] : [OLD_FORM]);
    }
    if (path === "registration") return list(query ?? {});
    return Promise.resolve(null);
  });

  const history = memoryHistory(url);
  const Router = createRouter({
    routes: [
      { path: "/admin/registrations", component: AdminRegistrationsView },
      { path: "/admin/registrations/:id", component: () => <p>Detalle</p> },
    ],
    history,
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
  return history;
}

const lastListQuery = () =>
  vi
    .mocked(request)
    .mock.calls.filter(([path]) => path === "registration")
    .at(-1)?.[2]?.query;

describe("AdminRegistrationsView", () => {
  it("lists the registrations with their status and balance", async () => {
    renderView();

    const ana = await screen.findByRole("row", {
      name: /Ana María Quispe Ñahui/,
    });
    expect(within(ana).getByText("Pendiente")).toHaveClass("tag");
    expect(within(ana).getByText("S/ 220.00")).toBeInTheDocument();
    expect(within(ana).getByText("S/ 200.00")).toBeInTheDocument();
    const luis = screen.getByRole("row", { name: /Luis Pérez/ });
    expect(within(luis).getByText("—")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("registration", Method.GET, {
      query: {
        limit: "50",
        offset: "0",
      },
    });
    expect(
      screen.getByRole("link", { name: "Nueva inscripción" }),
    ).toHaveAttribute("href", "/admin/registrations/new");
  });

  it("offers active and inactive forms as a filter", async () => {
    renderView();

    const select = await screen.findByLabelText("Formulario");
    expect(
      within(select)
        .getAllByRole("option")
        .map((o) => o.textContent),
    ).toEqual([
      "Todos los formularios",
      "Curso de Meditación de Verano",
      "Retiro de Otoño (inactivo)",
    ]);
  });

  it("shows the empty text when nothing matches", async () => {
    renderView(() => Promise.resolve({ items: [], hasMore: false }));

    expect(
      await screen.findByText("No hay inscripciones con estos filtros"),
    ).toBeInTheDocument();
    expect(
      screen.queryByRole("navigation", { name: "Paginación" }),
    ).not.toBeInTheDocument();
  });

  it("opens a registration from its row", async () => {
    renderView();

    await userEvent.click(await screen.findByText("Luis Pérez"));

    expect(await screen.findByText("Detalle")).toBeInTheDocument();
  });

  it("searches what is typed after a pause, from the first page", async () => {
    renderView(undefined, "/admin/registrations?page=2");
    const search = await screen.findByLabelText("Buscar");

    await userEvent.type(search, " ana ");

    await waitFor(() =>
      expect(lastListQuery()).toEqual({ q: "ana", limit: "50", offset: "0" }),
    );
    expect(search).toHaveValue(" ana ");
  });

  it.each([
    { name: "100 characters", input: "a".repeat(100) },
    { name: "100 accented letters", input: "ñ".repeat(100) },
    { name: "10 words", input: "a b c d e f g h i ñandú" },
  ])("searches up to the server's limits: $name", async ({ input }) => {
    renderView();
    const search = await screen.findByLabelText("Buscar");

    await userEvent.click(search);
    await userEvent.paste(input);

    await waitFor(() => expect(lastListQuery()?.q).toBe(input));
    expect(search).toHaveAttribute("aria-invalid", "false");
  });

  it.each([
    {
      name: "101 characters",
      input: "a".repeat(101),
      want: "Máximo 100 caracteres",
    },
    {
      name: "101 accented letters",
      input: "ñ".repeat(101),
      want: "Máximo 100 caracteres",
    },
    {
      name: "11 words",
      input: "a b c d e f g h i j ñandú",
      want: "Máximo 10 palabras",
    },
  ])(
    "explains a search past the server's limits and never sends it: $name",
    async ({ input, want }) => {
      renderView();
      const search = await screen.findByLabelText("Buscar");

      await userEvent.click(search);
      await userEvent.paste(input);

      expect(await screen.findByText(want)).toBeInTheDocument();
      expect(search).toHaveAttribute("aria-invalid", "true");

      await userEvent.clear(search);
      await userEvent.type(search, "ana");

      await waitFor(() => expect(lastListQuery()?.q).toBe("ana"));
      expect(screen.queryByText(want)).not.toBeInTheDocument();
      expect(
        vi
          .mocked(request)
          .mock.calls.some(
            ([path, , options]) =>
              path === "registration" && options?.query?.q === input,
          ),
      ).toBe(false);
    },
  );

  it("filters by form and status", async () => {
    const history = renderView();

    await userEvent.selectOptions(
      await screen.findByLabelText("Formulario"),
      "f1",
    );
    await waitFor(() =>
      expect(lastListQuery()).toEqual({
        formId: "f1",
        limit: "50",
        offset: "0",
      }),
    );
    await userEvent.click(screen.getByLabelText("Estado"));
    await userEvent.click(screen.getByRole("checkbox", { name: "Pagado" }));
    await userEvent.click(screen.getByRole("checkbox", { name: "Pendiente" }));

    await waitFor(() =>
      expect(lastListQuery()).toEqual({
        formId: "f1",
        status: ["PAID", "PENDING"],
        limit: "50",
        offset: "0",
      }),
    );
    expect(history.get()).toBe(
      "/admin/registrations?formId=f1&status=PAID&status=PENDING",
    );
  });

  it("follows the status filter through back and forward", async () => {
    const history = renderView(
      undefined,
      "/admin/registrations?status=PAID&status=PENDING",
    );
    await userEvent.click(await screen.findByLabelText("Estado"));
    expect(screen.getByRole("checkbox", { name: "Pagado" })).toBeChecked();
    expect(screen.getByRole("checkbox", { name: "Pendiente" })).toBeChecked();

    await userEvent.click(screen.getByRole("checkbox", { name: "Pagado" }));
    await waitFor(() =>
      expect(history.get()).toBe("/admin/registrations?status=PENDING"),
    );

    history.back();
    await waitFor(() =>
      expect(screen.getByRole("checkbox", { name: "Pagado" })).toBeChecked(),
    );
    expect(lastListQuery()).toEqual({
      status: ["PAID", "PENDING"],
      limit: "50",
      offset: "0",
    });

    history.forward();
    await waitFor(() =>
      expect(
        screen.getByRole("checkbox", { name: "Pagado" }),
      ).not.toBeChecked(),
    );
    expect(lastListQuery()).toEqual({
      status: ["PENDING"],
      limit: "50",
      offset: "0",
    });
  });

  it("clears every filter at once", async () => {
    const history = renderView(
      undefined,
      "/admin/registrations?formId=f1&status=PAID&status=PENDING&q=ana&page=1",
    );
    const search = await screen.findByLabelText("Buscar");
    expect(search).toHaveValue("ana");

    await userEvent.click(
      screen.getByRole("button", { name: "Limpiar filtros" }),
    );

    await waitFor(() =>
      expect(lastListQuery()).toEqual({ limit: "50", offset: "0" }),
    );
    expect(search).toHaveValue("");
    expect(history.get()).toBe("/admin/registrations");
    expect(
      screen.queryByRole("button", { name: "Limpiar filtros" }),
    ).not.toBeInTheDocument();
  });

  it.each([
    {
      name: "first page with more",
      url: "/admin/registrations",
      hasMore: true,
      wantOffset: "0",
      wantPages: ["1", "2"],
    },
    {
      name: "third page, last one",
      url: "/admin/registrations?page=2",
      hasMore: false,
      wantOffset: "100",
      wantPages: ["1", "2", "3"],
    },
    {
      name: "hand-edited page is clamped",
      url: "/admin/registrations?page=-4",
      hasMore: false,
      wantOffset: "0",
      wantPages: [],
    },
  ])(
    "pages through the list: $name",
    async ({ url, hasMore, wantOffset, wantPages }) => {
      renderView(() => Promise.resolve({ items: [ANA], hasMore }), url);

      await screen.findByText("Ana María Quispe Ñahui");
      expect(lastListQuery()?.offset).toBe(wantOffset);
      expect(
        screen
          .queryAllByRole("button", { name: /^Página/ })
          .map((b) => b.textContent),
      ).toEqual(wantPages);
    },
  );

  it.each([
    {
      name: "no filters",
      url: "/admin/registrations",
      want: "/api/v1/registration/export?",
    },
    {
      name: "the current filters",
      url: "/admin/registrations?formId=f1&status=PAID&q=ana&page=2",
      want: "/api/v1/registration/export?formId=f1&status=PAID&q=ana",
    },
    {
      name: "several statuses",
      url: "/admin/registrations?status=PAID&status=PENDING",
      want: "/api/v1/registration/export?status=PAID&status=PENDING",
    },
  ])("links the CSV export with $name", async ({ url, want }) => {
    renderView(() => Promise.resolve({ items: [ANA], hasMore: false }), url);

    const link = await screen.findByRole("link", { name: "Exportar CSV" });
    expect(link).toHaveAttribute("href", want);
    expect(link).toHaveAttribute("download");
  });

  it("asks for the next page", async () => {
    renderView(() => Promise.resolve({ items: [ANA], hasMore: true }));

    await userEvent.click(
      await screen.findByRole("button", { name: "Siguiente" }),
    );

    await waitFor(() => expect(lastListQuery()?.offset).toBe("50"));
  });

  it("keeps focus on Siguiente once it reaches the last page", async () => {
    renderView((query) =>
      Promise.resolve(
        query.offset === "0"
          ? { items: [ANA], hasMore: true }
          : { items: [LUIS], hasMore: false },
      ),
    );
    const next = await screen.findByRole("button", { name: "Siguiente" });

    await userEvent.click(next);

    expect(await screen.findByText("Luis Pérez")).toBeInTheDocument();
    const nextAfter = screen.getByRole("button", { name: "Siguiente" });
    expect(nextAfter).toHaveAttribute("aria-disabled", "true");
    expect(nextAfter).toHaveFocus();
  });

  it("shows one page skeleton until the forms and the first list load", async () => {
    let finish: (value: unknown) => void = () => undefined;
    renderView(
      () =>
        new Promise((resolve) => {
          finish = resolve;
        }),
    );

    expect(await screen.findByText("Cargando")).toBeInTheDocument();
    await waitFor(() => expect(lastListQuery()).toBeDefined());
    // Both forms requests (enabled and disabled) have answered; the list has not.
    await waitFor(() =>
      expect(
        vi
          .mocked(request)
          .mock.settledResults.filter((result) => result.type === "fulfilled"),
      ).toHaveLength(3),
    );
    expect(screen.queryByLabelText("Formulario")).not.toBeInTheDocument();
    expect(
      screen.queryByRole("status", { name: "Cargando" }),
    ).not.toBeInTheDocument();

    finish({ items: [ANA], hasMore: false });

    expect(
      await screen.findByText("Ana María Quispe Ñahui"),
    ).toBeInTheDocument();
    expect(screen.getByLabelText("Formulario")).toBeInTheDocument();
  });

  it("keeps the shown list, marked busy, while the next page loads", async () => {
    let finish: (value: unknown) => void = () => undefined;
    renderView((query) =>
      query.offset === "0"
        ? Promise.resolve({ items: [ANA], hasMore: true })
        : new Promise((resolve) => {
            finish = resolve;
          }),
    );
    await screen.findByText("Ana María Quispe Ñahui");

    await userEvent.click(screen.getByRole("button", { name: "Siguiente" }));

    await waitFor(() => expect(lastListQuery()?.offset).toBe("50"));
    expect(screen.getByText("Ana María Quispe Ñahui")).toBeInTheDocument();
    expect(screen.getByRole("table")).toHaveAttribute("aria-busy", "true");
    finish({ items: [LUIS], hasMore: false });
    expect(await screen.findByText("Luis Pérez")).toBeInTheDocument();
    expect(screen.getByRole("table")).not.toHaveAttribute("aria-busy");
  });

  it("keeps focus on Anterior back on the first page, without reactivity diagnostics", async () => {
    const { artifact } = await captureArtifact(
      async () => {
        renderView(
          (query) =>
            Promise.resolve(
              query.offset === "0"
                ? { items: [ANA], hasMore: true }
                : { items: [LUIS], hasMore: false },
            ),
          "/admin/registrations?page=1",
        );
        await screen.findByText("Luis Pérez");

        await userEvent.click(screen.getByRole("button", { name: "Anterior" }));

        expect(
          await screen.findByText("Ana María Quispe Ñahui"),
        ).toBeInTheDocument();
        const previous = screen.getByRole("button", { name: "Anterior" });
        expect(previous).toHaveAttribute("aria-disabled", "true");
        expect(previous).toHaveFocus();
      },
      { scenario: "registrations-previous-page" },
    );

    expect(artifact).toHaveNoDiagnostics();
  });

  it("keeps the focused page button in view once the new rows render", async () => {
    const scrollIntoView = vi.spyOn(Element.prototype, "scrollIntoView");
    renderView(
      (query) =>
        Promise.resolve(
          query.offset === "0"
            ? { items: [ANA], hasMore: true }
            : { items: [LUIS], hasMore: false },
        ),
      "/admin/registrations?page=1",
    );
    await screen.findByText("Luis Pérez");

    await userEvent.click(screen.getByRole("button", { name: "Anterior" }));

    await screen.findByText("Ana María Quispe Ñahui");
    await waitFor(() =>
      expect(scrollIntoView.mock.contexts).toContain(
        screen.getByRole("button", { name: "Anterior" }),
      ),
    );
  });

  it("shows the search of the URL, back and forward, without reactivity diagnostics", async () => {
    const { artifact } = await captureArtifact(
      async () => {
        const history = renderView(undefined, "/admin/registrations?q=ana");
        const search = await screen.findByLabelText("Buscar");
        await waitFor(() => expect(search).toHaveValue("ana"));

        history.set({ value: "/admin/registrations?q=luis" });
        await waitFor(() => expect(search).toHaveValue("luis"));

        history.back();
        await waitFor(() => expect(search).toHaveValue("ana"));
        expect(lastListQuery()?.q).toBe("ana");
      },
      { scenario: "registrations-search-url" },
    );

    expect(artifact).toHaveNoDiagnostics();
  });

  it("loads, filters and searches without reactivity diagnostics", async () => {
    const { artifact } = await captureArtifact(
      async () => {
        renderView();
        await userEvent.selectOptions(
          await screen.findByLabelText("Formulario"),
          "f1",
        );
        await userEvent.type(screen.getByLabelText("Buscar"), "luis");
        await waitFor(() => expect(lastListQuery()?.q).toBe("luis"));
        await screen.findByText("Luis Pérez");
      },
      { scenario: "registrations-filter-search" },
    );

    expect(artifact).toHaveNoDiagnostics();
  });
});
