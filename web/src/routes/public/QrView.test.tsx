import { createRouter, memoryHistory } from "@solidjs/router";
import { render, screen } from "@solidjs/testing-library";
import { Loading } from "solid-js";
import { describe, expect, it, vi } from "vitest";
import { TEST_CART } from "~/components/registration/testdata";
import type { Cart } from "~/models";
import PublicLayout from "~/routes/PublicLayout";
import { captureArtifact } from "~/test/diagnostics";
import { ApiError, request } from "~/utils/api";
import PublicQrView from "./QrView";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

const SUBMITTED: Cart = { ...TEST_CART, status: "PENDING" };

function renderView(cart: Cart = SUBMITTED, qrError?: string) {
  vi.mocked(request).mockImplementation((path) => {
    if (path === "public/registration/tok/qr") {
      return qrError
        ? Promise.reject(new ApiError(qrError))
        : Promise.resolve({ orderId: "o1", qrUrl: "https://dwb.pe/qr/o1" });
    }
    if (path === "public/registration/tok") return Promise.resolve(cart);
    return Promise.reject(new ApiError("NOT_FOUND"));
  });

  const Router = createRouter({
    routes: [
      {
        path: "/",
        component: PublicLayout,
        children: [
          { path: "/registrations/:token/qr", component: PublicQrView },
        ],
      },
    ],
    history: memoryHistory("/registrations/tok/qr"),
  });
  render(() => (
    <Loading fallback={<p>Cargando</p>}>
      <Router />
    </Loading>
  ));
}

describe("PublicQrView", () => {
  it.each([
    {
      name: "a balance to pay in person",
      cart: SUBMITTED,
      want: "Saldo: S/ 145.00",
    },
    {
      name: "a paid registration",
      cart: { ...SUBMITTED, status: "PAID", paidCents: 14500 },
      want: "Pago recibido. Muestra este código en el ingreso para validar tu inscripción.",
    },
    {
      name: "a payment being confirmed",
      cart: { ...SUBMITTED, paymentPending: true },
      want: "Estamos confirmando tu pago. Te enviaremos un correo.",
    },
  ] satisfies { name: string; cart: Cart; want: string }[])(
    "shows the QR code with $name",
    async ({ cart, want }) => {
      renderView(cart);

      expect(
        await screen.findByRole("heading", {
          name: "Tu inscripción está confirmada",
        }),
      ).toBeInTheDocument();
      expect(
        screen.getByRole("img", { name: "Código QR de tu inscripción" }),
      ).toBeInTheDocument();
      expect(screen.getByText(want)).toBeInTheDocument();
      expect(screen.queryByText(/No se pudo mostrar/)).not.toBeInTheDocument();
    },
  );

  it.each([
    { name: "the registration is not confirmed", qrError: "CONFLICT" },
    { name: "the registration does not exist", qrError: "NOT_FOUND" },
    { name: "the token is malformed", qrError: "BAD_REQUEST" },
  ])("links back to the cart when $name", async ({ qrError }) => {
    renderView(TEST_CART, qrError);

    expect(
      await screen.findByText(/No encontramos tu inscripción confirmada/),
    ).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "tu carrito" })).toHaveAttribute(
      "href",
      "/registrations/tok",
    );
    expect(
      screen.queryByRole("img", { name: "Código QR de tu inscripción" }),
    ).not.toBeInTheDocument();
  });

  it("says so when the QR code cannot be drawn", async () => {
    // jsdom has no canvas: a missing 2D context is what a browser without one answers.
    vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(null);
    renderView();

    expect(
      await screen.findByText(
        "No se pudo mostrar el código QR. Recarga la página.",
      ),
    ).toBeInTheDocument();
    expect(
      screen.queryByRole("img", { name: "Código QR de tu inscripción" }),
    ).not.toBeInTheDocument();
  });

  it("shows the QR code without reactivity diagnostics", async () => {
    const { artifact } = await captureArtifact(
      async () => {
        renderView();
        await screen.findByRole("img", { name: "Código QR de tu inscripción" });
      },
      { scenario: "public-qr" },
    );

    expect(artifact).toHaveNoDiagnostics();
  });
});
