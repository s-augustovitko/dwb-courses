import { createRouter, memoryHistory } from "@solidjs/router";
import { render, screen, waitFor, within } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { Loading } from "solid-js";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Toast } from "~/components/layout";
import type { Dashboard, FormListItem } from "~/models";
import { NotificationProvider, SessionProvider } from "~/stores";
import { captureArtifact } from "~/test/diagnostics";
import { Method, request } from "~/utils/api";
import AdminHomeView from "./HomeView";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

const SUMMER = {
  id: "f1",
  title: "Verano",
  isEnabled: true,
} as FormListItem;
const AUTUMN = {
  id: "f2",
  title: "Otoño",
  isEnabled: false,
} as FormListItem;

const DASHBOARD: Dashboard = {
  earnings: [{ currencyCode: "PEN", totalCents: 22_000, paidCents: 5_000 }],
  statuses: [
    { status: "PENDING", people: 1 },
    { status: "PAID", people: 2 },
  ],
  sessions: [
    {
      sessionId: "s1",
      name: "Mañana",
      sessionDate: "2026-01-05T14:00:00Z",
      formTitle: "Verano",
      status: "PAID",
      people: 2,
    },
  ],
  meals: [],
  payments: [
    {
      currencyCode: "PEN",
      currencyName: "Soles",
      method: "CASH",
      status: "PAID",
      amountCents: 5_000,
    },
  ],
  maxFormIds: 50,
};

// jsdom never lays out, so the charts get their width from this observer.
class SizedObserver {
  constructor(private callback: ResizeObserverCallback) {}
  observe() {
    // Browsers report sizes after layout, never inside observe().
    queueMicrotask(() =>
      this.callback(
        [{ contentRect: { width: 600 } } as ResizeObserverEntry],
        this as unknown as ResizeObserver,
      ),
    );
  }
  unobserve() {}
  disconnect() {}
}

beforeEach(() => {
  vi.stubGlobal("ResizeObserver", SizedObserver);
});
afterEach(() => {
  vi.unstubAllGlobals();
});

function renderView(path = "/admin", dashboard = DASHBOARD) {
  vi.mocked(request).mockImplementation((url, _method, { query } = {}) => {
    if (url === "auth/validate") {
      return Promise.resolve({ id: "u1", permissions: ["READ"] });
    }
    if (url === "form") {
      return Promise.resolve(query?.enabled === "true" ? [SUMMER] : [AUTUMN]);
    }
    if (url === "dashboard") return Promise.resolve(dashboard);
    return Promise.resolve(null);
  });

  const history = memoryHistory(path);
  const Router = createRouter({
    routes: [{ path: "/admin", component: AdminHomeView }],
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

const chart = (title: string) => screen.getByRole("region", { name: title });

describe("AdminHomeView", () => {
  it("offers every form and loads nothing until one is picked", async () => {
    renderView();

    await userEvent.click(
      await screen.findByRole("button", { name: /^Formularios/ }),
    );
    expect(
      screen.getByRole("checkbox", { name: "Verano" }),
    ).toBeInTheDocument();
    expect(
      screen.getByRole("checkbox", { name: "Otoño (inactivo)" }),
    ).toBeInTheDocument();
    expect(screen.queryByText("Ingresos totales")).not.toBeInTheDocument();
    expect(request).not.toHaveBeenCalledWith("dashboard", Method.GET, {
      query: expect.anything(),
    });
  });

  it("loads the dashboard of the picked forms", async () => {
    const history = renderView();
    await userEvent.click(
      await screen.findByRole("button", { name: /^Formularios/ }),
    );

    await userEvent.click(screen.getByRole("checkbox", { name: "Verano" }));

    expect(await screen.findByText("Ingresos totales")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("dashboard", Method.GET, {
      query: {
        formIds: ["f1"],
      },
    });

    await userEvent.click(
      screen.getByRole("checkbox", { name: "Otoño (inactivo)" }),
    );
    await waitFor(() =>
      expect(request).toHaveBeenCalledWith("dashboard", Method.GET, {
        query: {
          formIds: ["f1", "f2"],
        },
      }),
    );
    expect(history.get()).toBe("/admin?formIds=f1&formIds=f2");
  });

  it("keeps both forms when the second is picked while the first loads", async () => {
    const history = renderView();
    const answer = vi.mocked(request).getMockImplementation();
    vi.mocked(request).mockImplementation((url, method, options) =>
      url === "dashboard"
        ? new Promise(() => undefined)
        : (answer?.(url, method, options) ?? Promise.resolve(null)),
    );
    await userEvent.click(
      await screen.findByRole("button", { name: /^Formularios/ }),
    );

    await userEvent.click(screen.getByRole("checkbox", { name: "Verano" }));
    await userEvent.click(
      screen.getByRole("checkbox", { name: "Otoño (inactivo)" }),
    );

    expect(screen.getByRole("checkbox", { name: "Verano" })).toBeChecked();
    expect(
      screen.getByRole("checkbox", { name: "Otoño (inactivo)" }),
    ).toBeChecked();
    expect(history.get()).toBe("/admin?formIds=f1&formIds=f2");
  });

  it("hides the dashboard again when no form is picked", async () => {
    const history = renderView("/admin?formIds=f1");
    await screen.findByText("Ingresos totales");

    await userEvent.click(screen.getByRole("button", { name: /^Formularios/ }));
    await userEvent.click(screen.getByRole("checkbox", { name: "Verano" }));

    await waitFor(() =>
      expect(screen.queryByText("Ingresos totales")).not.toBeInTheDocument(),
    );
    expect(history.get()).toBe("/admin");
  });

  it.each([
    {
      name: "under the limit",
      path: "/admin?formIds=f1",
      maxFormIds: 2,
      wantAutumnDisabled: false,
      wantHint: null,
    },
    {
      name: "at the limit of one",
      path: "/admin?formIds=f1",
      maxFormIds: 1,
      wantAutumnDisabled: true,
      wantHint: "Máximo 1 formulario",
    },
    {
      name: "at the limit of two",
      path: "/admin?formIds=f1&formIds=f2",
      maxFormIds: 2,
      wantAutumnDisabled: false,
      wantHint: "Máximo 2 formularios",
    },
  ])(
    "stops the picker at the API's form limit: $name",
    async ({ path, maxFormIds, wantAutumnDisabled, wantHint }) => {
      renderView(path, { ...DASHBOARD, maxFormIds });
      await screen.findByText("Ingresos totales");

      await userEvent.click(
        screen.getByRole("button", { name: /^Formularios/ }),
      );

      expect(screen.getByRole("checkbox", { name: "Verano" })).toBeEnabled();
      expect(
        (
          screen.getByRole("checkbox", {
            name: "Otoño (inactivo)",
          }) as HTMLInputElement
        ).disabled,
      ).toBe(wantAutumnDisabled);
      expect(
        screen.queryByText(/^Máximo \d+ formularios?$/)?.textContent ?? null,
      ).toBe(wantHint);
    },
  );

  it("shows the earnings and the people per status", async () => {
    renderView("/admin?formIds=f1");
    await screen.findByText("Ingresos totales");

    expect(
      screen.getByRole("region", { name: "Ingresos en PEN" }),
    ).toHaveTextContent(/S\/\s220\.00.*S\/\s50\.00/);
    const people = chart("Personas por estado");
    expect(within(people).getByText("Pendiente: 1")).toBeInTheDocument();
    expect(within(people).getByText("Pagado: 2")).toBeInTheDocument();
    expect(within(people).getByText("Reembolsado: 0")).toBeInTheDocument();
    expect(
      within(people).getByRole("img", { name: "Personas por estado" }),
    ).toBeInTheDocument();
  });

  it.each([
    {
      name: "meals by diet",
      input: "Personas por comida y preferencia alimentaria",
    },
    { name: "meals by status", input: "Personas por comida y estado" },
  ])("says an empty chart has no data: $name", async ({ input }) => {
    renderView("/admin?formIds=f1");
    await screen.findByText("Ingresos totales");

    expect(within(chart(input)).getByText("Sin datos")).toBeInTheDocument();
    expect(within(chart(input)).queryByRole("img")).not.toBeInTheDocument();
  });

  it.each([
    {
      name: "people per session",
      chart: "Personas por sesión y estado",
      label: /Mañana/,
      want: /Total: 2.*Pagado: 2/,
    },
    {
      name: "earnings per payment type",
      chart: "Ingresos por tipo de pago y estado",
      label: "Efectivo",
      want: /Efectivo.*Soles.*Total: S\/\s50\.00.*Pagado: S\/\s50\.00/,
    },
  ])(
    "shows a column's details on hover: $name",
    async ({ chart: title, label, want }) => {
      renderView("/admin?formIds=f1");
      await screen.findByText("Ingresos totales");
      // The drawing, not its data table for screen readers.
      const drawing = within(chart(title)).getByRole("img", { name: title });
      const axisLabel = await within(drawing).findByText(label);

      await userEvent.hover(axisLabel);

      expect(
        await within(chart(title)).findByRole("tooltip"),
      ).toHaveTextContent(want);

      await userEvent.unhover(axisLabel);

      await waitFor(() =>
        expect(
          within(chart(title)).queryByRole("tooltip"),
        ).not.toBeInTheDocument(),
      );
    },
  );

  it("says when there are no earnings or people", async () => {
    renderView("/admin?formIds=f1", {
      earnings: [],
      statuses: [],
      sessions: [],
      meals: [],
      payments: [],
      maxFormIds: 50,
    });

    expect(
      await screen.findByText("Sin ingresos registrados"),
    ).toBeInTheDocument();
    expect(screen.getAllByText("Sin datos")).toHaveLength(5);
  });

  it("loads and picks a form without reactivity diagnostics", async () => {
    const { artifact } = await captureArtifact(
      async () => {
        renderView();
        await userEvent.click(
          await screen.findByRole("button", { name: /^Formularios/ }),
        );
        await userEvent.click(screen.getByRole("checkbox", { name: "Verano" }));
        await screen.findByText("Ingresos totales");
      },
      { scenario: "dashboard-pick-form" },
    );

    expect(artifact).toHaveNoDiagnostics();
  });

  it("switches forms without reactivity diagnostics", async () => {
    const twoCurrencies = {
      ...DASHBOARD,
      earnings: [
        { currencyCode: "PEN", totalCents: 22_000, paidCents: 5_000 },
        { currencyCode: "USD", totalCents: 1_000, paidCents: 0 },
      ],
    };
    const { artifact } = await captureArtifact(
      async () => {
        renderView("/admin?formIds=f1", twoCurrencies);
        await screen.findByText("Pendiente: 1");
        // Same earnings for both forms: a fresh copy of the same records.
        vi.mocked(request).mockResolvedValueOnce({
          ...structuredClone(twoCurrencies),
          statuses: [{ status: "PENDING", people: 3 }],
        });
        await userEvent.click(
          screen.getByRole("button", { name: /^Formularios/ }),
        );
        await userEvent.click(
          screen.getByRole("checkbox", { name: "Otoño (inactivo)" }),
        );
        await screen.findByText("Pendiente: 3");
      },
      { scenario: "dashboard-switch-forms" },
    );

    expect(artifact).toHaveNoDiagnostics();
  });
});
