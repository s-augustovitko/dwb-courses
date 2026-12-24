import { describe, expect, it } from "vitest";
import type { PublicCurrency } from "~/models";
import { audienceOptions, currenciesFor } from "./audience";
import { TEST_FORM } from "./testdata";

const PEN: PublicCurrency = {
  code: "PEN",
  displayName: "Soles",
  isDefault: true,
};
const USD: PublicCurrency = {
  code: "USD",
  displayName: "Dólares",
  isDefault: false,
};
const EUR: PublicCurrency = {
  code: "EUR",
  displayName: "Euros",
  isDefault: false,
};

describe("audienceOptions", () => {
  it.each([
    {
      name: "default and foreign",
      currencies: [PEN, USD],
      want: ["LOCAL", "FOREIGNER"],
    },
    { name: "only the default", currencies: [PEN], want: ["LOCAL"] },
    { name: "only foreign", currencies: [USD, EUR], want: ["FOREIGNER"] },
    { name: "no currency", currencies: [], want: [] },
  ])("offers the audiences of $name currencies", ({ currencies, want }) => {
    expect(audienceOptions({ ...TEST_FORM, currencies })).toEqual(want);
  });
});

describe("currenciesFor", () => {
  it.each([
    { name: "a local", audience: "LOCAL" as const, want: ["PEN"] },
    {
      name: "a foreigner",
      audience: "FOREIGNER" as const,
      want: ["USD", "EUR"],
    },
  ])("gives $name its currencies", ({ audience, want }) => {
    const form = { ...TEST_FORM, currencies: [PEN, USD, EUR] };

    expect(currenciesFor(form, audience).map((c) => c.code)).toEqual(want);
  });
});
