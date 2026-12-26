import { describe, expect, it } from "vitest";
import {
  centsToDecimal,
  parseMoneyToCents,
  priceDisplay,
  priceInputs,
  sanitizeMoneyText,
  toPrices,
} from "./money";

const PEN = { code: "PEN", displayName: "Soles" };
const USD = { code: "USD", displayName: "Dólares" };

describe("parseMoneyToCents", () => {
  it.each([
    { name: "whole amount", input: "12", want: 1200 },
    { name: "two decimals", input: "12.34", want: 1234 },
    { name: "one decimal", input: "12.5", want: 1250 },
    { name: "comma decimal", input: "12,5", want: 1250 },
    { name: "surrounding spaces", input: " 3 ", want: 300 },
    { name: "maximum", input: "1000000", want: 100_000_000 },
    { name: "over the maximum", input: "1000000.01", want: null },
    { name: "three decimals", input: "1.234", want: null },
    { name: "thousands separator", input: "1.500.00", want: null },
    { name: "eight digits", input: "10000000", want: null },
    { name: "letters", input: "abc", want: null },
    { name: "empty", input: "", want: null },
    { name: "negative", input: "-1", want: null },
  ])("$name", ({ input, want }) => {
    expect(parseMoneyToCents(input)).toBe(want);
  });
});

describe("sanitizeMoneyText", () => {
  it.each([
    { name: "keeps digits", input: "123", want: "123" },
    { name: "drops letters", input: "1a2b", want: "12" },
    { name: "comma becomes dot", input: "1,5", want: "1.5" },
    { name: "keeps extra decimals", input: "1.2345", want: "1.2345" },
    { name: "keeps extra digits", input: "123456789", want: "123456789" },
    { name: "every comma", input: "S/ 1,500.00", want: "1.500.00" },
  ])("$name", ({ input, want }) => {
    expect(sanitizeMoneyText(input)).toBe(want);
  });
});

describe("centsToDecimal", () => {
  it.each([
    { input: 0, want: "0.00" },
    { input: 5, want: "0.05" },
    { input: 1234, want: "12.34" },
  ])("$input cents is $want", ({ input, want }) => {
    expect(centsToDecimal(input)).toBe(want);
  });
});

describe("prices", () => {
  const withPrices = { prices: [{ currencyCode: "PEN", amountCents: 1500 }] };

  it("displays each currency's price and flags a missing one", () => {
    expect(priceDisplay(withPrices, [PEN, USD])).toMatch(
      /^S\/\s15\.00, USD: falta precio$/,
    );
  });
});

describe("priceInputs", () => {
  it.each([
    { name: "new item", input: null, want: ["0.00", "0.00"] },
    {
      name: "every currency priced",
      input: {
        prices: [
          { currencyCode: "USD", amountCents: 1050 },
          { currencyCode: "PEN", amountCents: 4000 },
        ],
      },
      want: ["40.00", "10.50"],
    },
    {
      name: "a currency without price",
      input: { prices: [{ currencyCode: "PEN", amountCents: 1 }] },
      want: ["0.01", "0.00"],
    },
  ])("follows the currencies' order: $name", ({ input, want }) => {
    expect(priceInputs([PEN, USD], input)).toEqual(want);
  });
});

describe("toPrices", () => {
  it.each([
    {
      name: "amounts",
      input: ["40", "10.5"],
      want: [
        { currencyCode: "PEN", amountCents: 4000 },
        { currencyCode: "USD", amountCents: 1050 },
      ],
    },
    {
      name: "invalid amount is 0",
      input: ["abc", "1000000"],
      want: [
        { currencyCode: "PEN", amountCents: 0 },
        { currencyCode: "USD", amountCents: 100_000_000 },
      ],
    },
    {
      name: "missing amount is 0",
      input: ["5"],
      want: [
        { currencyCode: "PEN", amountCents: 500 },
        { currencyCode: "USD", amountCents: 0 },
      ],
    },
  ])("gives one price per currency: $name", ({ input, want }) => {
    expect(toPrices(input, [PEN, USD])).toEqual(want);
  });
});
