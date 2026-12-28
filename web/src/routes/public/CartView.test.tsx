import { createRouter, memoryHistory } from "@solidjs/router";
import { render, screen, waitFor } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { Loading } from "solid-js";
import { describe, expect, it, vi } from "vitest";
import { Toast } from "~/components/layout";
import { TEST_CART, TEST_FORM } from "~/components/registration/testdata";
import type { Cart, PaymentConfig } from "~/models";
import PublicLayout from "~/routes/PublicLayout";
import { NotificationProvider } from "~/stores";
import { captureArtifact } from "~/test/diagnostics";
import { ApiError, Method, request } from "~/utils/api";
import PublicCartView from "./CartView";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

const CULQI: PaymentConfig = {
  provider: "culqi",
  publicKey: "pk_test",
  rsaId: "rsa",
  rsaPublicKey: "key",
  checkoutUrl: "https://culqi.example/checkout-js",
  threeDsUrl: "https://culqi.example/3ds",
};

const CART_PATH = "public/registration/tok";

type Handler = (body?: Record<string, unknown>) => Promise<unknown>;

function renderView(
  handlers: Record<string, Handler> = {},
  cart: Cart = TEST_CART,
) {
  vi.mocked(request).mockImplementation((path, method, { body } = {}) => {
    const handler = handlers[`${method} ${path}`];
    if (handler) return handler(body);
    if (path === CART_PATH) return Promise.resolve(cart);
    if (path === "public/payment/config") return Promise.resolve(CULQI);
    if (path === `public/form/${TEST_FORM.id}`) {
      return Promise.resolve(TEST_FORM);
    }
    return Promise.reject(new ApiError("NOT_FOUND"));
  });

  const Router = createRouter({
    routes: [
      {
        path: "/",
        component: PublicLayout,
        children: [
          { path: "/registrations/:token", component: PublicCartView },
          {
            path: "/registrations/:token/qr",
            component: () => <p>Página del código QR</p>,
          },
        ],
      },
    ],
    history: memoryHistory("/registrations/tok"),
  });
  render(() => (
    <NotificationProvider>
      <Toast />
      <Loading fallback={<p>Cargando</p>}>
        <Router />
      </Loading>
    </NotificationProvider>
  ));
}

const payOnline = () =>
  screen.findByRole("button", { name: "Pagar en línea (S/\u00a0145.00)" });

describe("PublicCartView", () => {
  it("shows the registration lines and totals", async () => {
    renderView();

    expect(await screen.findByText("Ana María")).toBeInTheDocument();
    expect(screen.getByText("a***@example.com | *****678")).toBeInTheDocument();
    expect(screen.getByText("Sesión de apertura")).toBeInTheDocument();
    expect(screen.getByText("Almuerzo")).toBeInTheDocument();
    expect(screen.getByRole("row", { name: /^Total S\// })).toHaveTextContent(
      "S/ 145.00",
    );
    expect(screen.getByText("Preferencia de comida:")).toHaveTextContent(
      "Preferencia de comida: Regular",
    );
    expect(screen.getByLabelText(/Donación/)).toHaveValue("20.00");
    expect(screen.getByRole("link", { name: /Volver/ })).toHaveAttribute(
      "href",
      `/forms/${TEST_FORM.id}`,
    );
  });

  it("says when the link is not valid", async () => {
    renderView({
      [`GET ${CART_PATH}`]: () => Promise.reject(new ApiError("NOT_FOUND")),
    });

    expect(
      await screen.findByText("Este enlace no es válido o ya venció."),
    ).toBeInTheDocument();
  });

  it("explains a draft whose form was disabled, without ways to pay", async () => {
    renderView(
      {
        [`GET public/form/${TEST_FORM.id}`]: () =>
          Promise.reject(new ApiError("NOT_FOUND")),
      },
      { ...TEST_CART, onlinePayable: false },
    );

    expect(
      await screen.findByText("Este formulario ya no acepta inscripciones."),
    ).toBeInTheDocument();
    expect(screen.getByText("Ana María")).toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: "Pagar en persona" }),
    ).not.toBeInTheDocument();
    expect(
      screen.queryByText(/Puedes pagar en persona/),
    ).not.toBeInTheDocument();
    expect(screen.queryByLabelText(/Donación/)).not.toBeInTheDocument();
    expect(
      screen.queryByText(/No se puede cambiar tu selección/),
    ).not.toBeInTheDocument();
  });

  it("shows the error page when the cart fails to load", async () => {
    renderView({
      [`GET ${CART_PATH}`]: () => Promise.reject(new ApiError("UNEXPECTED")),
    });

    expect(
      await screen.findByRole("heading", {
        name: "No se pudo cargar la página",
      }),
    ).toBeInTheDocument();
  });

  it.each([
    { name: "server error", error: new ApiError("UNEXPECTED") },
    { name: "rate limit", error: new ApiError("RATE_LIMIT") },
    { name: "network error", error: new TypeError("Failed to fetch") },
  ])(
    "keeps both payments and hides the selection to change when the form fails: $name",
    async ({ error }) => {
      renderView({
        [`GET public/form/${TEST_FORM.id}`]: () => Promise.reject(error),
      });

      expect(
        await screen.findByText(
          "No se puede cambiar tu selección en este momento.",
        ),
      ).toBeInTheDocument();
      expect(await payOnline()).toBeEnabled();
      expect(
        screen.getByRole("button", { name: "Pagar en persona" }),
      ).toBeEnabled();
      expect(screen.queryByLabelText(/Donación/)).not.toBeInTheDocument();
      expect(screen.queryByLabelText("Moneda")).not.toBeInTheDocument();
      expect(
        screen.queryByRole("heading", { name: "No se pudo cargar la página" }),
      ).not.toBeInTheDocument();
    },
  );

  it.each([
    { name: "server error", error: new ApiError("UNEXPECTED") },
    { name: "rate limit", error: new ApiError("RATE_LIMIT") },
    { name: "network error", error: new TypeError("Failed to fetch") },
  ])(
    "keeps the cart and offers paying in person when the payment config fails: $name",
    async ({ error }) => {
      renderView({
        "GET public/payment/config": () => Promise.reject(error),
      });

      expect(
        await screen.findByText(
          "El pago en línea no está disponible en este momento.",
        ),
      ).toBeInTheDocument();
      expect(
        screen.getByRole("button", { name: "Pagar en persona" }),
      ).toBeEnabled();
      expect(
        screen.queryByRole("button", { name: /Pagar en línea/ }),
      ).not.toBeInTheDocument();
      expect(
        screen.queryByRole("heading", { name: "No se pudo cargar la página" }),
      ).not.toBeInTheDocument();
    },
  );

  it("does not mention online payment when the payment config fails for a paid cart", async () => {
    renderView(
      {
        "GET public/payment/config": () =>
          Promise.reject(new ApiError("UNEXPECTED")),
      },
      { ...TEST_CART, status: "PAID", paidCents: TEST_CART.totalCents },
    );

    expect(
      await screen.findByRole("link", { name: "Ver mi código QR" }),
    ).toBeInTheDocument();
    expect(
      screen.queryByText(/El pago en línea no está disponible/),
    ).not.toBeInTheDocument();
  });

  it("asks for the cart and the payment config at the same time", async () => {
    const never = () => new Promise<never>(() => {});
    renderView({
      [`GET ${CART_PATH}`]: never,
      "GET public/payment/config": never,
    });

    await waitFor(() =>
      expect(request).toHaveBeenCalledWith("public/payment/config", Method.GET),
    );
    expect(request).toHaveBeenCalledWith(CART_PATH, Method.GET);
  });

  it("offers paying in person and online for a draft", async () => {
    renderView();

    expect(await payOnline()).toBeEnabled();
    expect(
      screen.getByRole("button", { name: "Pagar en persona" }),
    ).toBeEnabled();
    expect(screen.queryByText(/Pulsa "Actualizar"/)).not.toBeInTheDocument();
  });

  it("offers only paying in person when the cart cannot be paid online", async () => {
    renderView({}, { ...TEST_CART, onlinePayable: false });

    expect(
      await screen.findByRole("button", { name: "Pagar en persona" }),
    ).toBeEnabled();
    expect(
      await screen.findByText(/El pago en línea no está disponible/),
    ).toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: /Pagar en línea/ }),
    ).not.toBeInTheDocument();
  });

  it("asks to save an edited donation before paying", async () => {
    renderView({
      [`PUT ${CART_PATH}`]: () =>
        Promise.resolve({
          ...TEST_CART,
          donationCents: 5000,
          totalCents: 17500,
        }),
    });
    await payOnline();
    const donation = screen.getByLabelText(/Donación/);

    await userEvent.clear(donation);
    await userEvent.type(donation, "50");

    expect(screen.getByText(/Pulsa "Actualizar"/)).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Pagar en persona" }),
    ).toBeDisabled();
    expect(
      screen.queryByRole("button", { name: /Pagar en línea/ }),
    ).not.toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: "Actualizar" }));

    expect(
      await screen.findByText("Inscripción actualizada"),
    ).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith(CART_PATH, Method.PUT, {
      body: {
        currencyCode: "PEN",
        sessionIds: ["s1"],
        mealIds: ["m1"],
        dietaryPreference: "REGULAR",
        donationCents: 5000,
      },
    });
    expect(
      await screen.findByRole("button", {
        name: "Pagar en línea (S/\u00a0175.00)",
      }),
    ).toBeEnabled();
    expect(donation).toHaveValue("50.00");
  });

  it("changes the sessions of a draft and asks to save before paying", async () => {
    renderView({
      [`PUT ${CART_PATH}`]: () =>
        Promise.resolve({
          ...TEST_CART,
          sessions: [
            ...TEST_CART.sessions,
            {
              manual: false,
              lineId: "s2",
              itemId: "s2",
              name: "Sesión de cierre",
              amountCents: 10000,
            },
          ],
          totalCents: 24500,
        }),
    });
    await payOnline();

    await userEvent.click(
      await screen.findByRole("checkbox", { name: /Sesión de cierre/ }),
    );

    expect(screen.getByText(/Pulsa "Actualizar"/)).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Pagar en persona" }),
    ).toBeDisabled();

    await userEvent.click(screen.getByRole("button", { name: "Actualizar" }));

    expect(
      await screen.findByText("Inscripción actualizada"),
    ).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith(CART_PATH, Method.PUT, {
      body: {
        currencyCode: "PEN",
        sessionIds: ["s1", "s2"],
        mealIds: ["m1"],
        dietaryPreference: "REGULAR",
        donationCents: 2000,
      },
    });
    expect(
      await screen.findByRole("button", {
        name: "Pagar en línea (S/\u00a0245.00)",
      }),
    ).toBeEnabled();
  });

  it("saves only the sessions the form still offers", async () => {
    renderView({
      [`GET public/form/${TEST_FORM.id}`]: () =>
        Promise.resolve({
          ...TEST_FORM,
          sessions: TEST_FORM.sessions.filter((session) => session.id !== "s1"),
        }),
      [`PUT ${CART_PATH}`]: () => Promise.resolve(TEST_CART),
    });
    await payOnline();

    await userEvent.click(
      await screen.findByRole("checkbox", { name: /Sesión de cierre/ }),
    );
    await userEvent.click(screen.getByRole("button", { name: "Actualizar" }));

    await screen.findByText("Inscripción actualizada");
    expect(request).toHaveBeenCalledWith(CART_PATH, Method.PUT, {
      body: expect.objectContaining({ sessionIds: ["s2"] }),
    });
  });

  it.each([
    {
      name: "above the default maximum",
      maxDonationCents: 1_000_000,
      text: "20000",
      want: "Monto inválido. Máximo 10000.00, hasta 2 decimales",
    },
    {
      name: "above a lower server maximum",
      maxDonationCents: 5000,
      text: "50.01",
      want: "Monto inválido. Máximo 50.00, hasta 2 decimales",
    },
  ])(
    "rejects a donation $name in Spanish",
    async ({ maxDonationCents, text, want }) => {
      renderView({
        [`GET public/form/${TEST_FORM.id}`]: () =>
          Promise.resolve({ ...TEST_FORM, maxDonationCents }),
      });
      await payOnline();
      const donation = await screen.findByLabelText(/Donación/);

      await userEvent.clear(donation);
      await userEvent.type(donation, text);
      await userEvent.click(screen.getByRole("button", { name: "Actualizar" }));

      expect(donation).toHaveAccessibleErrorMessage(want);
      expect(request).not.toHaveBeenCalledWith(CART_PATH, Method.PUT, {
        body: expect.anything(),
      });
    },
  );

  it("keeps the changes to save when the cart changed meanwhile", async () => {
    let cart: Cart = TEST_CART;
    let form = TEST_FORM;
    renderView({
      [`GET ${CART_PATH}`]: () => Promise.resolve(cart),
      [`GET public/form/${TEST_FORM.id}`]: () => Promise.resolve(form),
      [`PUT ${CART_PATH}`]: () => Promise.reject(new ApiError("CONFLICT")),
    });
    await payOnline();
    const typeDonation = async (text: string) => {
      await userEvent.clear(screen.getByLabelText(/Donación/));
      await userEvent.type(screen.getByLabelText(/Donación/), text);
    };
    await typeDonation("50");
    await userEvent.click(
      screen.getByRole("checkbox", { name: /Sesión de cierre/ }),
    );

    cart = { ...TEST_CART, meals: [], totalCents: 12000 };
    form = { ...TEST_FORM, meals: [] };
    await userEvent.click(screen.getByRole("button", { name: "Actualizar" }));

    await waitFor(() =>
      expect(screen.queryByLabelText(/Comidas/)).not.toBeInTheDocument(),
    );
    expect(screen.getByLabelText(/Donación/)).toHaveValue("50");
    expect(
      screen.getByRole("checkbox", { name: /Sesión de cierre/ }),
    ).toBeChecked();

    await userEvent.click(screen.getByRole("button", { name: "Actualizar" }));

    await waitFor(() =>
      expect(request).toHaveBeenCalledWith(CART_PATH, Method.PUT, {
        body: {
          currencyCode: "PEN",
          sessionIds: ["s1", "s2"],
          mealIds: [],
          dietaryPreference: "REGULAR",
          donationCents: 5000,
        },
      }),
    );
  });

  it("drops a donation the form stopped accepting", async () => {
    renderView({
      [`GET public/form/${TEST_FORM.id}`]: () =>
        Promise.resolve({ ...TEST_FORM, disableDonation: true }),
      [`PUT ${CART_PATH}`]: () =>
        Promise.resolve({ ...TEST_CART, donationCents: 0, totalCents: 12500 }),
    });

    await userEvent.click(
      await screen.findByRole("button", { name: "Actualizar" }),
    );

    await screen.findByText("Inscripción actualizada");
    expect(request).toHaveBeenCalledWith(CART_PATH, Method.PUT, {
      body: expect.objectContaining({ donationCents: 0 }),
    });
  });

  it("pays in person and opens the QR code", async () => {
    renderView({
      [`POST ${CART_PATH}/submit`]: () =>
        Promise.resolve({ orderId: "o1", qrUrl: "https://qr" }),
    });

    await userEvent.click(
      await screen.findByRole("button", { name: "Pagar en persona" }),
    );

    expect(await screen.findByText("Página del código QR")).toBeInTheDocument();
  });

  it.each([
    {
      name: "a changed price",
      error: "CART_CHANGED",
      want: "Los precios de tu inscripción cambiaron. Revisa el nuevo total y vuelve a intentarlo.",
    },
    {
      name: "a removed part of the selection",
      error: "SELECTION_CHANGED",
      want: "Tu selección cambió porque el formulario se actualizó. Revisa tus sesiones, comidas y el nuevo total, y vuelve a intentarlo.",
    },
    {
      name: "an unavailable selection",
      error: "SELECTION_UNAVAILABLE",
      want: "Tu selección ya no está disponible (moneda o sesiones). Elige otra y vuelve a intentarlo.",
    },
  ])(
    "explains $name when paying in person and reloads the cart",
    async ({ error, want }) => {
      let answer: Cart = TEST_CART;
      renderView({
        [`GET ${CART_PATH}`]: () => Promise.resolve(answer),
        [`POST ${CART_PATH}/submit`]: () => Promise.reject(new ApiError(error)),
      });
      const payInPerson = await screen.findByRole("button", {
        name: "Pagar en persona",
      });

      answer = { ...TEST_CART, totalCents: 15500 };
      await userEvent.click(payInPerson);

      expect(await screen.findByText(want)).toBeInTheDocument();
      expect(
        await screen.findByRole("button", {
          name: "Pagar en línea (S/\u00a0155.00)",
        }),
      ).toBeInTheDocument();
    },
  );

  it("offers only what the form still offers after an unavailable selection", async () => {
    let form = TEST_FORM;
    renderView({
      [`GET public/form/${TEST_FORM.id}`]: () => Promise.resolve(form),
      [`POST ${CART_PATH}/submit`]: () =>
        Promise.reject(new ApiError("SELECTION_UNAVAILABLE")),
    });
    expect(
      await screen.findByRole("checkbox", { name: /Sesión de cierre/ }),
    ).toBeInTheDocument();

    form = {
      ...TEST_FORM,
      sessions: TEST_FORM.sessions.filter((session) => session.id !== "s2"),
    };
    await userEvent.click(
      screen.getByRole("button", { name: "Pagar en persona" }),
    );

    await waitFor(() =>
      expect(
        screen.queryByRole("checkbox", { name: /Sesión de cierre/ }),
      ).not.toBeInTheDocument(),
    );
  });

  it.each([
    {
      name: "a form that includes every session",
      form: { disableSessionSelection: true, disableMealSelection: true },
    },
    { name: "a form with sessions to pick", form: {} },
  ])(
    "moves a draft to a currency still offered: $name",
    async ({ form: options }) => {
      const session = {
        ...TEST_FORM.sessions[0],
        id: "s9",
        name: "Sesión en euros",
        prices: [{ currencyCode: "EUR", amountCents: 3000 }],
      };
      const form = {
        ...TEST_FORM,
        ...options,
        currencies: [{ code: "EUR", displayName: "Euros", isDefault: false }],
        sessions: [session],
        meals: [],
      };
      renderView(
        {
          [`GET public/form/${TEST_FORM.id}`]: () => Promise.resolve(form),
          [`PUT ${CART_PATH}`]: () => Promise.reject(new ApiError("CONFLICT")),
        },
        { ...TEST_CART, audience: "FOREIGNER", currencyCode: "USD" },
      );

      expect(await screen.findByText(/Pulsa "Actualizar"/)).toBeInTheDocument();
      expect(
        screen.queryByRole("button", { name: /Pagar en línea/ }),
      ).not.toBeInTheDocument();
      if (!form.disableSessionSelection) {
        await userEvent.click(
          screen.getByRole("checkbox", { name: /Sesión en euros/ }),
        );
      }
      await userEvent.click(screen.getByRole("button", { name: "Actualizar" }));

      expect(request).toHaveBeenCalledWith(CART_PATH, Method.PUT, {
        body: expect.objectContaining({
          currencyCode: "EUR",
          sessionIds: form.disableSessionSelection ? [] : ["s9"],
          mealIds: [],
        }),
      });
    },
  );

  it("closes a draft when its form has no currency left for the person", async () => {
    renderView(
      {
        [`GET public/form/${TEST_FORM.id}`]: () =>
          Promise.resolve({
            ...TEST_FORM,
            currencies: TEST_FORM.currencies.filter((c) => c.isDefault),
          }),
      },
      { ...TEST_CART, audience: "FOREIGNER", currencyCode: "USD" },
    );

    expect(
      await screen.findByText("Este formulario ya no acepta inscripciones."),
    ).toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: /Pagar|Actualizar/ }),
    ).not.toBeInTheDocument();
  });

  it("cancels an online payment and goes back to the cart", async () => {
    // jsdom never loads Culqi's scripts, so the payment stays waiting for them.
    renderView();
    await userEvent.click(await payOnline());
    const cancel = await screen.findByRole("button", { name: "Cancelar pago" });
    expect(
      screen.getByRole("button", { name: "Pagar en persona" }),
    ).toHaveAttribute("aria-disabled", "true");

    await userEvent.click(cancel);

    await waitFor(() => expect(cancel).not.toBeInTheDocument());
    expect(await payOnline()).toBeEnabled();
    expect(request).not.toHaveBeenCalledWith(
      `${CART_PATH}/pay`,
      Method.POST,
      expect.anything(),
    );
  });

  it("links to the QR code once submitted", async () => {
    renderView({}, { ...TEST_CART, status: "PENDING" });

    expect(
      await screen.findByRole("link", { name: "Ver mi código QR" }),
    ).toHaveAttribute("href", "/registrations/tok/qr");
    expect(
      screen.queryByRole("button", { name: "Actualizar" }),
    ).not.toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: "Pagar en persona" }),
    ).not.toBeInTheDocument();
  });

  it("checks a pending payment until it is confirmed", async () => {
    vi.useFakeTimers({ toFake: ["setInterval", "clearInterval"] });
    const pending = { ...TEST_CART, paymentPending: true };
    let answer: Cart = pending;
    renderView({ [`GET ${CART_PATH}`]: () => Promise.resolve(answer) });

    expect(
      await screen.findByText(
        "Estamos confirmando tu pago. Te enviaremos un correo.",
      ),
    ).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Pagar en persona" }),
    ).toBeDisabled();
    expect(screen.getByRole("button", { name: "Actualizar" })).toBeDisabled();

    answer = { ...TEST_CART, status: "PAID", paidCents: 14500 };
    await vi.advanceTimersByTimeAsync(5000);

    expect(
      await screen.findByRole("link", { name: "Ver mi código QR" }),
    ).toBeInTheDocument();
    expect(
      screen.queryByText(
        "Estamos confirmando tu pago. Te enviaremos un correo.",
      ),
    ).not.toBeInTheDocument();
  });

  it.each([
    { name: "server error", error: new ApiError("UNEXPECTED") },
    { name: "rate limit", error: new ApiError("RATE_LIMIT") },
    { name: "network error", error: new TypeError("Failed to fetch") },
  ])(
    "keeps the cart and keeps checking when a refresh fails: $name",
    async ({ error }) => {
      vi.useFakeTimers({ toFake: ["setInterval", "clearInterval"] });
      let answer = (): Promise<Cart> =>
        Promise.resolve({ ...TEST_CART, paymentPending: true });
      renderView({ [`GET ${CART_PATH}`]: () => answer() });
      await screen.findByText(
        "Estamos confirmando tu pago. Te enviaremos un correo.",
      );

      answer = () => Promise.reject(error);
      await vi.advanceTimersByTimeAsync(5000);

      expect(
        await screen.findByText(
          "No se pudo actualizar la inscripción, reintentando…",
        ),
      ).toBeInTheDocument();
      expect(screen.getByText("Ana María")).toBeInTheDocument();
      expect(
        screen.queryByRole("heading", { name: "No se pudo cargar la página" }),
      ).not.toBeInTheDocument();

      answer = () =>
        Promise.resolve({ ...TEST_CART, status: "PAID", paidCents: 14500 });
      await vi.advanceTimersByTimeAsync(5000);

      expect(
        await screen.findByRole("link", { name: "Ver mi código QR" }),
      ).toBeInTheDocument();
      expect(
        screen.queryByText(/No se pudo actualizar la inscripción/),
      ).not.toBeInTheDocument();
    },
  );

  it("retries a failed refresh of a cart that is not waiting on a payment", async () => {
    vi.useFakeTimers({ toFake: ["setInterval", "clearInterval"] });
    let answer = (): Promise<Cart> => Promise.resolve(TEST_CART);
    renderView({
      [`GET ${CART_PATH}`]: () => answer(),
      [`POST ${CART_PATH}/submit`]: () =>
        Promise.reject(new ApiError("CONFLICT")),
    });
    const payInPerson = await screen.findByRole("button", {
      name: "Pagar en persona",
    });

    answer = () => Promise.reject(new ApiError("UNEXPECTED"));
    await userEvent.click(payInPerson);

    expect(
      await screen.findByText(
        "No se pudo actualizar la inscripción, reintentando…",
      ),
    ).toBeInTheDocument();

    answer = () => Promise.resolve({ ...TEST_CART, status: "PENDING" });
    await vi.advanceTimersByTimeAsync(5000);

    expect(
      await screen.findByRole("link", { name: "Ver mi código QR" }),
    ).toBeInTheDocument();
    expect(
      screen.queryByText(/No se pudo actualizar la inscripción/),
    ).not.toBeInTheDocument();
  });

  it("says the link is not valid when a refresh finds no cart", async () => {
    vi.useFakeTimers({ toFake: ["setInterval", "clearInterval"] });
    let answer = (): Promise<Cart> =>
      Promise.resolve({ ...TEST_CART, paymentPending: true });
    renderView({ [`GET ${CART_PATH}`]: () => answer() });
    await screen.findByText("Ana María");

    answer = () => Promise.reject(new ApiError("NOT_FOUND"));
    await vi.advanceTimersByTimeAsync(5000);

    expect(
      await screen.findByText("Este enlace no es válido o ya venció."),
    ).toBeInTheDocument();
  });

  it("updates and pays without reactivity diagnostics", async () => {
    const { artifact } = await captureArtifact(
      async () => {
        renderView({
          [`PUT ${CART_PATH}`]: () =>
            Promise.resolve({
              ...TEST_CART,
              donationCents: 0,
              totalCents: 12500,
            }),
          [`POST ${CART_PATH}/submit`]: () =>
            Promise.resolve({ orderId: "o1", qrUrl: "https://qr" }),
        });
        await payOnline();
        await userEvent.clear(screen.getByLabelText(/Donación/));
        await userEvent.click(
          screen.getByRole("button", { name: "Actualizar" }),
        );
        await screen.findByText("Inscripción actualizada");
        await userEvent.click(
          screen.getByRole("button", { name: "Pagar en persona" }),
        );
        await screen.findByText("Página del código QR");
      },
      { scenario: "public-cart" },
    );

    expect(artifact).toHaveNoDiagnostics({
      // The busy flag, which always reverts once the
      // request it marks settles.
      allow: ["OPTIMISTIC_REVERTED"],
    });
  });
});
