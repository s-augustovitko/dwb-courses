import { describe, expect, it } from "vitest";
import type { Cart, PublicDiscount, PublicForm } from "~/models";
import {
  cartBalance,
  cartSettled,
  discountHint,
  estimateOrder,
  isPriced,
  priceIn,
  toSwitchOption,
} from "./pricing";
import { TEST_CART, TEST_FORM } from "./testdata";

const SESSION_PEN = 10000;
const MEAL_PEN = 2500;

function discount(
  id: string,
  discountType: PublicDiscount["discountType"],
  amountCents: number,
): PublicDiscount {
  return {
    id,
    discountType,
    name: id,
    hintText: "",
    prices: [{ currencyCode: "PEN", amountCents }],
  };
}

const allSessions = (cents: number) =>
  discount("Todas las sesiones", "ALL_SESSIONS", cents);
const earlyBird = (cents: number) => discount("Preventa", "EARLY_BIRD", cents);
const mealsIncluded = discount("Comidas incluidas", "MEALS_INCLUDED", 1);

describe("estimateOrder", () => {
  // Mirrors TestCreateAppliesAutomaticDiscounts in internal/registration/autodiscounts_test.go.
  it.each([
    {
      name: "every session selected",
      discounts: [allSessions(2000)],
      sessionIds: ["s1", "s2"],
      mealIds: [],
      donationText: "",
      wantDiscounts: [2000],
      wantTotal: 2 * SESSION_PEN - 2000,
    },
    {
      name: "a session left out",
      discounts: [allSessions(2000)],
      sessionIds: ["s1"],
      mealIds: [],
      donationText: "",
      wantDiscounts: [],
      wantTotal: SESSION_PEN,
    },
    {
      name: "meals included is worth the meals",
      discounts: [mealsIncluded],
      sessionIds: ["s1", "s2"],
      mealIds: ["m1"],
      donationText: "",
      wantDiscounts: [MEAL_PEN],
      wantTotal: 2 * SESSION_PEN,
    },
    {
      name: "meals included without meals",
      discounts: [mealsIncluded],
      sessionIds: ["s1", "s2"],
      mealIds: [],
      donationText: "",
      wantDiscounts: [],
      wantTotal: 2 * SESSION_PEN,
    },
    {
      name: "discounts capped at the items, never the donation",
      discounts: [allSessions(15000), earlyBird(15000)],
      sessionIds: ["s1", "s2"],
      mealIds: [],
      donationText: "5",
      wantDiscounts: [15000, 5000],
      wantTotal: 500,
    },
    {
      name: "a discount capped to zero is hidden",
      discounts: [allSessions(2 * SESSION_PEN), earlyBird(1000)],
      sessionIds: ["s1", "s2"],
      mealIds: [],
      donationText: "",
      wantDiscounts: [2 * SESSION_PEN],
      wantTotal: 0,
    },
    {
      name: "nothing selected",
      discounts: [allSessions(2000)],
      sessionIds: [],
      mealIds: [],
      donationText: "",
      wantDiscounts: [],
      wantTotal: 0,
    },
    {
      name: "an invalid donation counts as none",
      discounts: [],
      sessionIds: ["s1"],
      mealIds: [],
      donationText: "abc",
      wantDiscounts: [],
      wantTotal: SESSION_PEN,
    },
  ])("applies automatic discounts: $name", (tt) => {
    const form: PublicForm = { ...TEST_FORM, discounts: tt.discounts };

    const { order } = estimateOrder(form, {
      currencyCode: "PEN",
      sessionIds: tt.sessionIds,
      mealIds: tt.mealIds,
      donationText: tt.donationText,
    });

    expect(order.discounts.map((line) => line.amountCents)).toEqual(
      tt.wantDiscounts,
    );
    expect(order.totalCents).toBe(tt.wantTotal);
  });

  it.each([
    {
      name: "all sessions missing",
      discounts: [allSessions(2000)],
      sessionIds: ["s1"],
      mealIds: [],
      want: [{ needsSessions: true, needsMeals: false }],
    },
    {
      name: "meals missing",
      discounts: [mealsIncluded],
      sessionIds: ["s1", "s2"],
      mealIds: [],
      want: [{ needsSessions: false, needsMeals: true }],
    },
    {
      name: "both missing",
      discounts: [mealsIncluded],
      sessionIds: [],
      mealIds: [],
      want: [{ needsSessions: true, needsMeals: true }],
    },
    {
      name: "a discount without a price in the currency is not offered",
      discounts: [{ ...allSessions(2000), prices: [] }],
      sessionIds: ["s1"],
      mealIds: [],
      want: [],
    },
  ])("lists the missed discounts: $name", (tt) => {
    const form: PublicForm = { ...TEST_FORM, discounts: tt.discounts };

    const { missed } = estimateOrder(form, {
      currencyCode: "PEN",
      sessionIds: tt.sessionIds,
      mealIds: tt.mealIds,
      donationText: "",
    });

    expect(
      missed.map(({ needsSessions, needsMeals }) => ({
        needsSessions,
        needsMeals,
      })),
    ).toEqual(tt.want);
  });

  it.each([
    {
      name: "sessions picked by the form",
      form: { ...TEST_FORM, disableSessionSelection: true },
      want: ["s1", "s2"],
    },
    { name: "sessions picked by the person", form: TEST_FORM, want: ["s1"] },
  ])("orders the $name", ({ form, want }) => {
    const { order } = estimateOrder(form, {
      currencyCode: "PEN",
      sessionIds: ["s1"],
      mealIds: [],
      donationText: "",
    });

    expect(order.sessions.map((line) => line.itemId)).toEqual(want);
  });

  // s2 and m1 have no price in dollars.
  it.each([
    {
      name: "included items without a price are left out, the discount stays",
      form: {
        ...TEST_FORM,
        disableSessionSelection: true,
        disableMealSelection: true,
      },
      want: { items: ["s1"], discounts: [500] },
    },
    {
      name: "a session to pick without a price still misses the discount",
      form: TEST_FORM,
      want: { items: ["s1"], discounts: [] },
    },
  ])("orders in dollars: $name", ({ form, want }) => {
    const offer = {
      ...allSessions(0),
      prices: [{ currencyCode: "USD", amountCents: 500 }],
    };
    const { order } = estimateOrder(
      { ...form, discounts: [offer] },
      {
        currencyCode: "USD",
        sessionIds: ["s1"],
        mealIds: [],
        donationText: "",
      },
    );

    expect({
      items: [...order.sessions, ...order.meals].map((line) => line.itemId),
      discounts: order.discounts.map((line) => line.amountCents),
    }).toEqual(want);
  });

  it.each([
    { name: "a staff price", override: "80", want: 8000 },
    { name: "an empty override", override: "", want: SESSION_PEN },
  ])("prices a session with $name", ({ override, want }) => {
    const { order } = estimateOrder(TEST_FORM, {
      currencyCode: "PEN",
      sessionIds: ["s1"],
      mealIds: [],
      donationText: "",
      overrides: { s1: override },
    });

    expect(order.sessions[0].amountCents).toBe(want);
  });
});

describe("priceIn and isPriced", () => {
  it.each([
    { name: "a priced currency", currency: "USD", price: 3000, priced: true },
    { name: "a missing currency", currency: "EUR", price: 0, priced: false },
  ])("read $name", ({ currency, price, priced }) => {
    const session = TEST_FORM.sessions[0];

    expect(priceIn(session, currency)).toBe(price);
    expect(isPriced(session, currency)).toBe(priced);
  });
});

describe("discountHint", () => {
  it.each([
    {
      name: "all sessions",
      missed: {
        discount: allSessions(5000),
        needsSessions: true,
        needsMeals: false,
      },
      want: "Elige todas las sesiones para obtener Todas las sesiones (- S/\u00a050.00)",
    },
    {
      name: "meals included",
      missed: {
        discount: mealsIncluded,
        needsSessions: true,
        needsMeals: true,
      },
      want: "Elige todas las sesiones y al menos una comida para obtener Comidas incluidas (tus comidas sin costo)",
    },
  ])("explains $name", ({ missed, want }) => {
    expect(discountHint(missed, "PEN")).toBe(want);
  });
});

describe("toSwitchOption", () => {
  it.each([
    {
      name: "a priced session",
      currency: "PEN",
      want: { subtitle: "S/\u00a0100.00", disabled: false },
    },
    {
      name: "a session without a price",
      currency: "EUR",
      want: { subtitle: "Sin precio en esta moneda", disabled: true },
    },
  ])("describes $name", ({ currency, want }) => {
    const option = toSwitchOption(TEST_FORM.sessions[0], currency, true);

    expect(option).toMatchObject({ value: "s1", ...want });
    expect(option.label).toMatch(/^Sesión de apertura \| /);
  });
});

describe("cartBalance and cartSettled", () => {
  it.each([
    {
      name: "a draft",
      cart: TEST_CART,
      balance: 14500,
      settled: false,
    },
    {
      name: "a partial payment",
      cart: { ...TEST_CART, status: "PARTIALLY_PAID", paidCents: 4500 },
      balance: 10000,
      settled: false,
    },
    {
      name: "a paid cart",
      cart: { ...TEST_CART, status: "PAID", paidCents: 14500 },
      balance: 0,
      settled: true,
    },
    {
      name: "a partially refunded cart",
      cart: { ...TEST_CART, status: "PARTIALLY_REFUNDED", paidCents: 14500 },
      balance: 0,
      settled: true,
    },
  ] satisfies {
    name: string;
    cart: Cart;
    balance: number;
    settled: boolean;
  }[])("reads $name", ({ cart, balance, settled }) => {
    expect(cartBalance(cart)).toBe(balance);
    expect(cartSettled(cart)).toBe(settled);
  });
});
