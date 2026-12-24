import { afterEach, describe, expect, it, vi } from "vitest";
import type { PaymentConfig } from "~/models";
import { openCheckout } from "./checkout";
import { NOT_LOADED } from "./errors";

const CONFIG: PaymentConfig = {
  provider: "culqi",
  publicKey: "pk_test",
  rsaId: "",
  rsaPublicKey: "",
  checkoutUrl: "https://culqi.example/checkout-js",
  threeDsUrl: "https://culqi.example/3ds",
};
const REQUEST = { title: "Curso", amountCents: 5000, currencyCode: "PEN" };

type Answer = {
  token?: { id: string; email?: string };
  error?: { user_message?: string };
};

// Stands in for Culqi's script: answers as soon as it opens, unless told to stay open.
function stubCheckout(answer?: Answer) {
  const created = vi.fn();
  const close = vi.fn();
  class FakeCheckout {
    culqi = () => undefined;
    token?: Answer["token"];
    error?: Answer["error"];
    close = close;
    constructor(publicKey: string, config: Record<string, unknown>) {
      created(publicKey, config);
    }
    open() {
      if (!answer) return;
      Object.assign(this, answer);
      this.culqi();
    }
  }
  window.CulqiCheckout = FakeCheckout;
  return { created, close };
}

const signal = () => new AbortController().signal;

describe("openCheckout", () => {
  afterEach(() => {
    delete window.CulqiCheckout;
  });

  it.each([
    {
      name: "with an email",
      token: { id: "tkn", email: "ana@example.com" },
      want: { id: "tkn", email: "ana@example.com" },
    },
    {
      name: "without an email",
      token: { id: "tkn" },
      want: { id: "tkn", email: "" },
    },
  ])("returns the card token and closes: $name", async ({ token, want }) => {
    const { close } = stubCheckout({ token });

    await expect(openCheckout(CONFIG, REQUEST, signal())).resolves.toEqual(
      want,
    );
    expect(close).toHaveBeenCalledOnce();
  });

  it.each([
    {
      name: "Culqi's own message",
      error: { user_message: "Tarjeta vencida" },
      want: "Tarjeta vencida",
    },
    { name: "a default one", error: {}, want: "No se pudo leer la tarjeta" },
  ])("explains a card error with $name", async ({ error, want }) => {
    stubCheckout({ error });

    await expect(openCheckout(CONFIG, REQUEST, signal())).rejects.toThrow(want);
  });

  it.each([
    { name: "both keys", rsaId: "id", rsaPublicKey: "key", want: true },
    { name: "only the id", rsaId: "id", rsaPublicKey: "", want: false },
    { name: "no keys", rsaId: "", rsaPublicKey: "", want: false },
  ])(
    "encrypts the card only with $name",
    async ({ rsaId, rsaPublicKey, want }) => {
      const { created } = stubCheckout({ token: { id: "tkn" } });

      await openCheckout({ ...CONFIG, rsaId, rsaPublicKey }, REQUEST, signal());

      const [publicKey, { settings }] = created.mock.calls[0];
      expect(publicKey).toBe("pk_test");
      expect(settings).toMatchObject({
        title: "Curso",
        amount: 5000,
        currency: "PEN",
      });
      expect("xculqirsaid" in settings).toBe(want);
      expect("rsapublickey" in settings).toBe(want);
    },
  );

  it("closes when the payment is cancelled", async () => {
    const { close } = stubCheckout();
    const controller = new AbortController();
    const card = openCheckout(CONFIG, REQUEST, controller.signal);

    controller.abort();

    await expect(card).rejects.toMatchObject({ name: "AbortError" });
    expect(close).toHaveBeenCalledOnce();
  });

  it("does not open once cancelled", async () => {
    const { created } = stubCheckout();

    await expect(
      openCheckout(CONFIG, REQUEST, AbortSignal.abort()),
    ).rejects.toMatchObject({ name: "AbortError" });
    expect(created).not.toHaveBeenCalled();
  });

  it("says the service is unavailable when the script did not load", async () => {
    await expect(openCheckout(CONFIG, REQUEST, signal())).rejects.toThrow(
      NOT_LOADED,
    );
  });
});
