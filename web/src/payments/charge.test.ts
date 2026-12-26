import { describe, expect, it, vi } from "vitest";
import type { PayResponse } from "~/models";
import { chargeCard } from "./charge";
import type { PaymentProvider } from "./types";

const CHECKOUT = { title: "Curso", amountCents: 5000, currencyCode: "PEN" };
const AUTHENTICATION = { eci: "05", cavv: "c", protocolVersion: "2.2.0" };
const PAID: PayResponse = { status: "PAID", message: "Pagado" };
const FAILED: PayResponse = { status: "FAILED", message: "Rechazada" };
const NEEDS_3DS: PayResponse = {
  status: "REQUIRES_AUTHENTICATION",
  message: "",
};
const PAYMENT = {
  tokenId: "tkn",
  deviceId: "device",
  expectedAmountCents: CHECKOUT.amountCents,
};

const provider = (changes: Partial<PaymentProvider> = {}): PaymentProvider => ({
  prepare: () => Promise.resolve("device"),
  collectCard: () => Promise.resolve({ id: "tkn", email: "ana@example.com" }),
  authenticate: () => Promise.resolve(AUTHENTICATION),
  ...changes,
});

const options = () => ({
  signal: new AbortController().signal,
  onCancellable: vi.fn(),
});

describe("chargeCard", () => {
  it.each([
    { name: "paid", answers: [PAID], want: PAID, payments: [PAYMENT] },
    { name: "declined", answers: [FAILED], want: FAILED, payments: [PAYMENT] },
    {
      name: "paid after 3DS",
      answers: [NEEDS_3DS, PAID],
      want: PAID,
      payments: [PAYMENT, { ...PAYMENT, authentication: AUTHENTICATION }],
    },
    {
      name: "declined after 3DS",
      answers: [NEEDS_3DS, FAILED],
      want: FAILED,
      payments: [PAYMENT, { ...PAYMENT, authentication: AUTHENTICATION }],
    },
  ])("submits the card: $name", async ({ answers, want, payments }) => {
    const left = [...answers];
    const submit = vi.fn(() => Promise.resolve(left.shift() ?? FAILED));

    const result = await chargeCard(provider(), CHECKOUT, submit, options());

    expect(result).toEqual(want);
    expect(submit.mock.calls).toEqual(payments.map((payment) => [payment]));
  });

  it("authenticates the token for the amount being charged", async () => {
    const authenticate = vi.fn(() => Promise.resolve(AUTHENTICATION));
    const left = [NEEDS_3DS, PAID];
    const { signal, onCancellable } = options();

    await chargeCard(
      provider({ authenticate }),
      CHECKOUT,
      () => Promise.resolve(left.shift() ?? FAILED),
      { signal, onCancellable },
    );

    expect(authenticate).toHaveBeenCalledWith(
      {
        tokenId: "tkn",
        amountCents: 5000,
        currencyCode: "PEN",
        email: "ana@example.com",
      },
      signal,
    );
  });

  it("can be cancelled in the provider's steps, never while charging", async () => {
    let cancellable = false;
    const submit = vi.fn(() => {
      expect(cancellable).toBe(false);
      return Promise.resolve(PAID);
    });
    const collectCard = vi.fn(() => {
      expect(cancellable).toBe(true);
      return Promise.resolve({ id: "tkn", email: "" });
    });

    await chargeCard(provider({ collectCard }), CHECKOUT, submit, {
      ...options(),
      onCancellable: (value) => {
        cancellable = value;
      },
    });

    expect(collectCard).toHaveBeenCalledOnce();
    expect(submit).toHaveBeenCalledOnce();
    expect(cancellable).toBe(false);
  });

  const failure = new Error("cancelado");
  const fail = () => Promise.reject(failure);
  it.each([
    { name: "preparing", changes: { prepare: fail }, answer: PAID, want: 0 },
    {
      name: "reading the card",
      changes: { collectCard: fail },
      answer: PAID,
      want: 0,
    },
    {
      name: "authenticating",
      changes: { authenticate: fail },
      answer: NEEDS_3DS,
      want: 1,
    },
  ])(
    "stops and is no longer cancellable when $name fails",
    async ({ changes, answer, want }) => {
      const submit = vi.fn(() => Promise.resolve(answer));
      const { signal, onCancellable } = options();

      await expect(
        chargeCard(provider(changes), CHECKOUT, submit, {
          signal,
          onCancellable,
        }),
      ).rejects.toBe(failure);

      expect(submit).toHaveBeenCalledTimes(want);
      expect(onCancellable).toHaveBeenLastCalledWith(false);
    },
  );
});
