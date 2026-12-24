import dayjs from "dayjs";
import * as v from "valibot";
import { describe, expect, it } from "vitest";
import { DATE_RANGE_MESSAGE, REQUIRED } from "~/utils";
import { discountSchema } from "./discountSchema";

const NEXT_MONTH = dayjs().add(1, "month").format();
const LAST_MONTH = dayjs().subtract(1, "month").format();
const LONG_AGO = dayjs().subtract(3, "year").format();

const VALID = {
  discountType: "ALL_SESSIONS",
  name: "Todas las sesiones",
  hintText: "",
  cutoffDate: "",
  prices: ["10.00", "3"],
};

// The first error of each field path that has one, e.g. { "prices.1": "..." }.
function fieldErrors(input: Record<string, unknown>, savedCutoff = "") {
  const result = v.safeParse(
    discountSchema(() => savedCutoff),
    input,
  );
  if (result.success) return {};
  const nested = v.flatten(result.issues).nested ?? {};
  return Object.fromEntries(
    Object.entries(nested).map(([path, messages]) => [path, messages?.[0]]),
  );
}

describe("discountSchema", () => {
  it.each([
    { name: "valid", input: {}, want: {} },
    {
      name: "unicode name",
      input: { name: "Ñandú 🙏 preventa" },
      want: {},
    },
    {
      name: "unknown type",
      input: { discountType: "HALF" },
      want: { discountType: "Selecciona un tipo" },
    },
    { name: "empty name", input: { name: "  " }, want: { name: REQUIRED } },
    {
      name: "name at the limit",
      input: { name: "a".repeat(100) },
      want: {},
    },
    {
      name: "name too long",
      input: { name: "a".repeat(101) },
      want: { name: "Máximo 100 caracteres" },
    },
    {
      name: "hint at the limit",
      input: { hintText: "a".repeat(64) },
      want: {},
    },
    {
      name: "hint too long",
      input: { hintText: "a".repeat(65) },
      want: { hintText: "Máximo 64 caracteres" },
    },
    {
      name: "empty amount",
      input: { prices: ["", "3"] },
      want: { "prices.0": REQUIRED },
    },
    {
      name: "zero amount",
      input: { prices: ["10", "0"] },
      want: { "prices.1": "El descuento debe ser mayor a 0" },
    },
    {
      name: "smallest amount",
      input: { prices: ["0.01", "0.01"] },
      want: {},
    },
    {
      name: "largest amount",
      input: { prices: ["1000000", "1000000.00"] },
      want: {},
    },
    {
      name: "amount past the limit",
      input: { prices: ["1000000.01", "3"] },
      want: {
        "prices.0": "Monto inválido. Máximo 1000000.00, hasta 2 decimales",
      },
    },
    {
      name: "amount with letters",
      input: { prices: ["abc", "3"] },
      want: {
        "prices.0": "Monto inválido. Máximo 1000000.00, hasta 2 decimales",
      },
    },
    {
      name: "meals included ignores the amounts",
      input: { discountType: "MEALS_INCLUDED", prices: ["0", "abc"] },
      want: {},
    },
    {
      name: "early bird without cutoff",
      input: { discountType: "EARLY_BIRD" },
      want: { cutoffDate: REQUIRED },
    },
    {
      name: "early bird with a future cutoff",
      input: { discountType: "EARLY_BIRD", cutoffDate: NEXT_MONTH },
      want: {},
    },
    {
      name: "early bird with a past cutoff",
      input: { discountType: "EARLY_BIRD", cutoffDate: LAST_MONTH },
      want: { cutoffDate: "La fecha límite debe ser en el futuro" },
    },
    {
      name: "early bird past the date range",
      input: {
        discountType: "EARLY_BIRD",
        cutoffDate: dayjs().add(2, "year").format(),
      },
      want: { cutoffDate: DATE_RANGE_MESSAGE },
    },
    {
      name: "other types ignore the cutoff",
      input: { discountType: "OTHER", cutoffDate: LAST_MONTH },
      want: {},
    },
  ])("validates in Spanish: $name", ({ input, want }) => {
    expect(fieldErrors({ ...VALID, ...input })).toEqual(want);
  });

  it.each([
    { name: "past", saved: LAST_MONTH, cutoff: LAST_MONTH, want: {} },
    { name: "over a year old", saved: LONG_AGO, cutoff: LONG_AGO, want: {} },
    {
      name: "changed to another old date",
      saved: LONG_AGO,
      cutoff: dayjs(LONG_AGO).add(1, "day").format(),
      want: { cutoffDate: DATE_RANGE_MESSAGE },
    },
  ])("keeps only the edited discount's own cutoff: $name", (test) => {
    const input = {
      ...VALID,
      discountType: "EARLY_BIRD",
      cutoffDate: test.cutoff,
    };

    expect(fieldErrors(input, test.saved)).toEqual(test.want);
  });

  it.each([
    {
      name: "meals included amounts become 0",
      input: { discountType: "MEALS_INCLUDED", prices: ["5", "abc"] },
      want: ["0", "0"],
    },
    {
      name: "other types keep their amounts",
      input: { discountType: "OTHER", prices: ["5", "2.50"] },
      want: ["5", "2.50"],
    },
  ])("outputs the amounts: $name", ({ input, want }) => {
    const output = v.parse(
      discountSchema(() => ""),
      { ...VALID, ...input },
    );

    expect(output.prices).toEqual(want);
  });
});
