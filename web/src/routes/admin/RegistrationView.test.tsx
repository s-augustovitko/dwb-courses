import { createRouter, memoryHistory } from "@solidjs/router";
import { render, screen, waitFor, within } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { Loading } from "solid-js";
import { describe, expect, it, vi } from "vitest";
import { Toast } from "~/components/layout";
import { STAFF_REG } from "~/components/registration-admin/testdata";
import type { StaffRegistration } from "~/models";
import { NotificationProvider, SessionProvider } from "~/stores";
import { captureArtifact } from "~/test/diagnostics";
import { formatDateTime } from "~/utils";
import { ApiError, errorMessageMapping, Method, request } from "~/utils/api";
import AdminRegistrationView from "./RegistrationView";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

const PATH = `registration/${STAFF_REG.orderId}`;

type Handler = (body?: Record<string, unknown>) => Promise<unknown>;

function renderView(
  handlers: Record<string, Handler> = {},
  permissions = ["READ", "WRITE", "ADMIN"],
) {
  vi.mocked(request).mockImplementation((path, method, { body } = {}) => {
    if (path === "auth/validate") {
      return Promise.resolve({ id: "u1", permissions });
    }
    const handler = handlers[`${method} ${path}`];
    if (handler) return handler(body);
    if (path === PATH) return Promise.resolve(STAFF_REG);
    return Promise.resolve(null);
  });

  const Router = createRouter({
    routes: [
      { path: "/admin/registrations/:id", component: AdminRegistrationView },
    ],
    history: memoryHistory(`/admin/registrations/${STAFF_REG.orderId}`),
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

const stat = (label: string) => screen.getByRole("region", { name: label });

const getCalls = () =>
  vi
    .mocked(request)
    .mock.calls.filter(
      ([path, method]) => path === PATH && method === Method.GET,
    );

const WITH_DISCOUNT: StaffRegistration = {
  ...STAFF_REG,
  discounts: [
    {
      manual: true,
      lineId: "d1",
      itemId: "x",
      name: "Beca",
      amountCents: 1000,
    },
  ],
  totalCents: 21000,
  balanceCents: 21000,
};

async function openModal(button: string) {
  await userEvent.click(await screen.findByRole("button", { name: button }));
  return screen.getByRole("dialog");
}

describe("AdminRegistrationView", () => {
  it("shows the person, the status and the amounts in soles", async () => {
    renderView();

    expect(
      await screen.findByRole("heading", { name: "Ana María Quispe Ñahui" }),
    ).toBeInTheDocument();
    expect(screen.getByText("Pendiente")).toHaveClass("tag", "is-warning");
    expect(stat("Total")).toHaveTextContent("S/ 220.00");
    expect(stat("Pagado")).toHaveTextContent("S/ 0.00");
    expect(stat("Saldo")).toHaveTextContent("S/ 220.00");
    expect(screen.getByText("DNI 12345678")).toBeInTheDocument();
    expect(screen.getByText("Aún no hay pagos")).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: STAFF_REG.formTitle }),
    ).toHaveAttribute("href", `/admin/forms/${STAFF_REG.formId}`);
  });

  it("says so when the registration does not exist", async () => {
    renderView({
      [`GET ${PATH}`]: () => Promise.reject(new ApiError("NOT_FOUND")),
    });

    expect(
      await screen.findByText("No se encontró la inscripción."),
    ).toBeInTheDocument();
  });

  it.each([
    {
      name: "a reader sees no actions",
      reg: STAFF_REG,
      permissions: ["READ"],
      want: [],
    },
    {
      name: "a writer edits but neither refunds nor cancels",
      reg: { ...STAFF_REG, paidCents: 1000, balanceCents: 21000 },
      permissions: ["READ", "WRITE"],
      want: [
        "Registrar pago",
        "Agregar descuento",
        "Sesiones y comidas",
        "Donación",
        "Datos personales",
      ],
    },
    {
      name: "an admin also refunds and cancels",
      reg: { ...STAFF_REG, paidCents: 1000, balanceCents: 21000 },
      permissions: ["READ", "WRITE", "ADMIN"],
      want: [
        "Registrar pago",
        "Agregar descuento",
        "Sesiones y comidas",
        "Donación",
        "Datos personales",
        "Reembolso",
        "Cancelar inscripción",
      ],
    },
    {
      name: "a cancelled order with money only refunds",
      reg: {
        ...STAFF_REG,
        status: "CANCELLED" as const,
        cancelledAt: "2026-12-01T10:00:00Z",
        paidCents: 1000,
      },
      permissions: ["READ", "WRITE", "ADMIN"],
      want: ["Reembolso"],
    },
    {
      name: "a pending online payment only allows refreshing",
      reg: { ...STAFF_REG, paymentPending: true },
      permissions: ["READ", "WRITE", "ADMIN"],
      want: ["Actualizar estado"],
    },
  ])(
    "offers the actions it allows: $name",
    async ({ reg, permissions, want }) => {
      renderView({ [`GET ${PATH}`]: () => Promise.resolve(reg) }, permissions);
      await screen.findByRole("heading", { name: "Ana María Quispe Ñahui" });

      const box = screen.getByRole("region", {
        name: "Ana María Quispe Ñahui",
      });
      const buttons = within(box)
        .queryAllByRole("button")
        .map((button) => button.textContent?.trim());
      expect(buttons).toEqual(want);
    },
  );

  it("hides the balance and explains a cancelled order", async () => {
    // The date is the staff's local day; Lima keeps the instant on 1 Dec.
    vi.stubEnv("TZ", "America/Lima");
    renderView({
      [`GET ${PATH}`]: () =>
        Promise.resolve({
          ...STAFF_REG,
          status: "CANCELLED",
          cancelledAt: "2026-12-01T10:00:00Z",
        }),
    });

    expect(
      await screen.findByText(/Solo admite registrar reembolsos/),
    ).toHaveTextContent(
      "Cancelada el 01/12/2026. Solo admite registrar reembolsos.",
    );
    expect(screen.queryByText("Saldo")).not.toBeInTheDocument();
  });

  it("registers a payment and shows the re-fetched totals", async () => {
    const paid: StaffRegistration = {
      ...STAFF_REG,
      status: "PAID",
      paidCents: 22000,
      balanceCents: 0,
    };
    let current = STAFF_REG;
    renderView({
      [`GET ${PATH}`]: () => Promise.resolve(current),
      [`POST ${PATH}/payments`]: () => {
        current = paid;
        return Promise.resolve(paid);
      },
    });
    const dialog = await openModal("Registrar pago");

    await userEvent.click(
      within(dialog).getByRole("button", { name: "Registrar" }),
    );

    await waitFor(() =>
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument(),
    );
    expect(request).toHaveBeenCalledWith(`${PATH}/payments`, Method.POST, {
      body: {
        method: "CASH",
        amountCents: 22000,
        note: null,
        providerReference: null,
        expectedPaidCents: 0,
      },
    });
    expect(stat("Pagado")).toHaveTextContent("S/ 220.00");
    expect(
      screen.getByText("Pagado", { selector: ".tag" }),
    ).toBeInTheDocument();
  });

  it("keeps the modal open and shows the error when a change fails", async () => {
    renderView({
      [`PUT ${PATH}/donation`]: () =>
        Promise.reject(new ApiError("BAD_REQUEST")),
    });
    const dialog = await openModal("Donación");

    await userEvent.click(
      within(dialog).getByRole("button", { name: "Guardar" }),
    );

    expect(
      await screen.findByText(errorMessageMapping.BAD_REQUEST),
    ).toBeInTheDocument();
    expect(screen.getByRole("dialog")).toBeInTheDocument();
  });

  it("closes the modal and reloads the registration on a conflict", async () => {
    renderView({
      [`PUT ${PATH}/donation`]: () => Promise.reject(new ApiError("CONFLICT")),
    });
    const dialog = await openModal("Donación");
    const loads = getCalls().length;

    await userEvent.click(
      within(dialog).getByRole("button", { name: "Guardar" }),
    );

    expect(
      await screen.findByText(errorMessageMapping.CONFLICT),
    ).toBeInTheDocument();
    await waitFor(() =>
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument(),
    );
    await waitFor(() => expect(getCalls().length).toBe(loads + 1));
  });

  it("closes the confirm and hides the discount while removing it", async () => {
    renderView({
      [`GET ${PATH}`]: () => Promise.resolve(WITH_DISCOUNT),
      // Still in flight: the confirm must not wait for it to close.
      [`DELETE ${PATH}/discounts/d1`]: () => new Promise(() => undefined),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: /Quitar/ }),
    );
    const dialog = screen.getByRole("dialog");
    expect(dialog).toHaveTextContent(
      '¿Quitar el descuento "Beca" de esta inscripción? El total aumentará.',
    );

    await userEvent.click(
      within(dialog).getByRole("button", { name: "Quitar" }),
    );

    await waitFor(() =>
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument(),
    );
    expect(screen.queryByText("Beca")).not.toBeInTheDocument();
    expect(request).toHaveBeenCalledWith(`${PATH}/discounts/d1`, Method.DELETE);
  });

  it("shows the discount again and the error when removing it fails", async () => {
    let fail = (_: Error) => {};
    renderView({
      [`GET ${PATH}`]: () => Promise.resolve(WITH_DISCOUNT),
      [`DELETE ${PATH}/discounts/d1`]: () =>
        new Promise((_, reject) => {
          fail = reject;
        }),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: /Quitar/ }),
    );
    await userEvent.click(
      within(screen.getByRole("dialog")).getByRole("button", {
        name: "Quitar",
      }),
    );
    await waitFor(() =>
      expect(screen.queryByText("Beca")).not.toBeInTheDocument(),
    );

    fail(new ApiError("UNEXPECTED"));

    expect(
      await screen.findByText(errorMessageMapping.UNEXPECTED),
    ).toBeInTheDocument();
    expect(await screen.findByText("Beca")).toBeInTheDocument();
  });

  it("shows a payment's reference and note", async () => {
    renderView({
      [`GET ${PATH}`]: () =>
        Promise.resolve({
          ...STAFF_REG,
          payments: [
            {
              method: "YAPE",
              amountCents: 5000,
              providerReference: "OP-9",
              note: "Pagó la mitad",
              createdAt: "2026-12-01T15:00:00Z",
            },
          ],
        }),
    });

    await userEvent.click(
      await screen.findByRole("button", {
        name: `Ver detalles del pago del ${formatDateTime("2026-12-01T15:00:00Z")}`,
      }),
    );

    const dialog = screen.getByRole("dialog", { name: "Detalles del pago" });
    expect(dialog).toHaveTextContent("OP-9");
    expect(dialog).toHaveTextContent("Pagó la mitad");
    const [, footerClose] = within(dialog).getAllByRole("button", {
      name: "Cerrar",
    });
    await userEvent.click(footerClose);
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("registers a payment without reactivity diagnostics", async () => {
    // Two payments already: the list checks need more than one row.
    const cash = {
      method: "CASH",
      amountCents: 5000,
      providerReference: "",
      note: "",
      createdAt: "2026-07-01T15:00:00Z",
    } as const;
    let current: StaffRegistration = {
      ...STAFF_REG,
      paidCents: 10000,
      balanceCents: 12000,
      payments: [cash, { ...cash, createdAt: "2026-07-02T15:00:00Z" }],
    };
    const { artifact } = await captureArtifact(
      async () => {
        renderView({
          // Fresh objects on every call, like the API's JSON.
          [`GET ${PATH}`]: () => Promise.resolve(structuredClone(current)),
          [`POST ${PATH}/payments`]: () => {
            current = {
              ...current,
              status: "PAID",
              paidCents: 22000,
              balanceCents: 0,
              payments: [
                ...current.payments,
                {
                  ...cash,
                  amountCents: 12000,
                  createdAt: "2026-07-03T15:00:00Z",
                },
              ],
            };
            return Promise.resolve(current);
          },
        });
        const dialog = await openModal("Registrar pago");
        await userEvent.click(
          within(dialog).getByRole("button", { name: "Registrar" }),
        );
        await screen.findByText("S/ 120.00");
      },
      { scenario: "registration-payment" },
    );

    expect(artifact).toHaveNoDiagnostics();
  });

  it("loads, edits and refreshes without reactivity diagnostics", async () => {
    // Two sessions: the list checks need more than one row.
    const twoSessions: StaffRegistration = {
      ...STAFF_REG,
      sessions: [
        ...STAFF_REG.sessions,
        {
          ...STAFF_REG.sessions[0],
          lineId: "l3",
          itemId: "s2",
          name: "Cierre",
        },
      ],
    };
    let current = twoSessions;
    const { artifact } = await captureArtifact(
      async () => {
        renderView({
          // Fresh objects on every call, like the API's JSON.
          [`GET ${PATH}`]: () => Promise.resolve(structuredClone(current)),
          [`PUT ${PATH}/donation`]: (body) => {
            current = {
              ...twoSessions,
              donationCents: Number(body?.donationCents),
            };
            return Promise.resolve(current);
          },
        });
        const dialog = await openModal("Donación");
        const amount = within(dialog).getByLabelText(/Monto/);
        await userEvent.clear(amount);
        await userEvent.type(amount, "30");
        await userEvent.click(
          within(dialog).getByRole("button", { name: "Guardar" }),
        );
        await waitFor(() =>
          expect(screen.queryByRole("dialog")).not.toBeInTheDocument(),
        );
        await screen.findByText("S/ 30.00");
      },
      { scenario: "registration-donation" },
    );

    expect(artifact).toHaveNoDiagnostics();
  });
});
