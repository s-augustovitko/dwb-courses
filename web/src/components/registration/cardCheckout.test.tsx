import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it } from "vitest";
import type { PayResponse } from "~/models";
import type { PaymentProvider } from "~/payments";
import { createCardCheckout } from "./cardCheckout";

const TOKEN_PATH = "/registrations/tok";
const CHECKOUT = { title: "Curso", amountCents: 5000, currencyCode: "PEN" };
const PAID: PayResponse = { status: "PAID", message: "Pagado" };

// Waits for the card until cancelled, like a checkout left open.
const openProvider: PaymentProvider = {
  prepare: () => Promise.resolve("device"),
  collectCard: (_request, signal) =>
    new Promise((_resolve, reject) => {
      signal.addEventListener("abort", () => reject(new Error("cancelado")));
    }),
  authenticate: () => Promise.reject(new Error("unused")),
};
const paidProvider: PaymentProvider = {
  ...openProvider,
  collectCard: () => Promise.resolve({ id: "tkn", email: "" }),
};

function renderCheckout(provider: PaymentProvider) {
  let outcome = "";
  const Page = () => {
    const checkout = createCardCheckout();
    const pay = () =>
      checkout
        .pay(provider, CHECKOUT, () => Promise.resolve(PAID))
        .then(
          (result) => {
            outcome = result.status;
          },
          (err: Error) => {
            outcome = err.message;
          },
        );
    return (
      <>
        <button type="button" onClick={pay}>
          Pagar
        </button>
        <button type="button" onClick={checkout.cancel}>
          Cancelar
        </button>
        <p>{checkout.paying() ? "pagando" : "libre"}</p>
        <p>{checkout.cancellable() ? "cancelable" : "fijo"}</p>
      </>
    );
  };
  const { unmount } = render(() => <Page />);
  return { unmount, outcome: () => outcome };
}

const click = (name: string) =>
  userEvent.click(screen.getByRole("button", { name }));

describe("createCardCheckout", () => {
  let original = "";
  beforeEach(() => {
    original = window.location.href;
    window.history.replaceState(null, "", TOKEN_PATH);
  });
  afterEach(() => {
    window.history.replaceState(null, "", original);
  });

  it("pays and shows the page's URL again", async () => {
    const { outcome } = renderCheckout(paidProvider);

    await click("Pagar");

    await expect.poll(outcome).toBe("PAID");
    expect(await screen.findByText("libre")).toBeInTheDocument();
    expect(window.location.pathname).toBe(TOKEN_PATH);
  });

  it("hides the URL while paying and can be cancelled", async () => {
    const { outcome } = renderCheckout(openProvider);
    await click("Pagar");
    expect(await screen.findByText("pagando")).toBeInTheDocument();
    expect(await screen.findByText("cancelable")).toBeInTheDocument();
    expect(window.location.pathname).toBe("/");

    await click("Cancelar");

    await expect.poll(outcome).toBe("cancelado");
    expect(await screen.findByText("libre")).toBeInTheDocument();
    expect(await screen.findByText("fijo")).toBeInTheDocument();
    expect(window.location.pathname).toBe(TOKEN_PATH);
  });

  it("cancels when the page goes away", async () => {
    const { outcome, unmount } = renderCheckout(openProvider);
    await click("Pagar");
    await screen.findByText("cancelable");

    unmount();

    await expect.poll(outcome).toBe("cancelado");
    expect(window.location.pathname).toBe(TOKEN_PATH);
  });
});
