import * as v from "valibot";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { PublicForm } from "~/models";
import { TEST_FORM } from "./testdata";
import { emptyPerson, emptySelection } from "./types";
import {
  consentSchema,
  type PersonValues,
  personSchema,
  type SelectionValues,
  selectionSchema,
  travelDateRange,
} from "./validation";

const TRAVEL_FORM: PublicForm = {
  ...TEST_FORM,
  showArrivalAndDeparture: true,
  showEmergencyContact: true,
};

const VALID_PERSON: PersonValues = {
  ...emptyPerson(),
  idTypeId: "dni",
  documentNumber: "12345678",
  firstName: "Ana María",
  lastName: "Quispe Ñahui",
  phoneNumber: "987654321",
  email: "ana@example.com",
};

const ids = (count: number) =>
  Array.from({ length: count }, (_, index) => `id${index}`);

function firstErrors(result: v.SafeParseResult<v.GenericSchema>) {
  if (result.success) return {};
  const nested = v.flatten(result.issues).nested ?? {};
  return Object.fromEntries(
    Object.entries(nested).map(([key, errors]) => [key, errors?.[0]]),
  );
}

describe("personSchema", () => {
  beforeEach(() => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(new Date("2026-06-15T10:00:00Z"));
  });
  afterEach(() => {
    vi.useRealTimers();
  });

  it.each([
    { name: "a valid person", input: {}, want: {} },
    {
      name: "a missing email",
      input: { email: "" },
      want: { email: "Este campo es requerido" },
    },
    {
      name: "an invalid email",
      input: { email: "ana" },
      want: { email: "Correo inválido" },
    },
    {
      name: "a missing first name",
      input: { firstName: "   " },
      want: { firstName: "Este campo es requerido" },
    },
    {
      name: "a name past 100 characters",
      input: { firstName: "a".repeat(101) },
      want: { firstName: "Máximo 100 caracteres" },
    },
    {
      name: "a name of exactly 100 characters",
      input: { firstName: "a".repeat(100) },
      want: {},
    },
    {
      name: "a name of 100 letters outside the BMP",
      input: { firstName: "𝓐".repeat(100) },
      want: {},
    },
    {
      name: "a name of 101 letters outside the BMP",
      input: { firstName: "𝓐".repeat(101) },
      want: { firstName: "Máximo 100 caracteres" },
    },
    {
      name: "a name with digits",
      input: { lastName: "Ana2" },
      want: {
        lastName:
          "Solo letras, separadas por un espacio, guion, apóstrofe o punto",
      },
    },
    {
      name: "a name with an apostrophe, a hyphen and a period",
      input: { lastName: "O'Brien-Smith Jr." },
      want: {},
    },
    {
      name: "no id type",
      input: { idTypeId: "" },
      want: { idTypeId: "Este campo es requerido" },
    },
    {
      name: "an unknown id type",
      input: { idTypeId: "ruc" },
      want: { idTypeId: "Este campo es requerido" },
    },
    {
      name: "a DNI one digit short",
      input: { documentNumber: "1234567" },
      want: { documentNumber: "Exactamente 8 dígitos" },
    },
    {
      name: "a DNI one digit long",
      input: { documentNumber: "123456789" },
      want: { documentNumber: "Exactamente 8 dígitos" },
    },
    {
      name: "a DNI with a letter",
      input: { documentNumber: "1234567A" },
      want: { documentNumber: "Exactamente 8 dígitos" },
    },
    {
      name: "a passport with letters",
      input: { idTypeId: "passport", documentNumber: "AB1234" },
      want: {},
    },
    {
      name: "a lowercase passport, uppercased",
      input: { idTypeId: "passport", documentNumber: "ab1234" },
      want: {},
    },
    {
      name: "a passport at the maximum",
      input: { idTypeId: "passport", documentNumber: "AB1234567890" },
      want: {},
    },
    {
      name: "a passport one past the maximum",
      input: { idTypeId: "passport", documentNumber: "AB12345678901" },
      want: { documentNumber: "Entre 6 y 12 letras o números" },
    },
    {
      name: "a passport under the minimum",
      input: { idTypeId: "passport", documentNumber: "AB123" },
      want: { documentNumber: "Entre 6 y 12 letras o números" },
    },
    {
      name: "a passport with an accent",
      input: { idTypeId: "passport", documentNumber: "ÁB1234" },
      want: { documentNumber: "Entre 6 y 12 letras o números" },
    },
    {
      name: "a missing document",
      input: { documentNumber: "" },
      want: { documentNumber: "Este campo es requerido" },
    },
    {
      name: "a phone of 5 digits",
      input: { phoneNumber: "12345" },
      want: { phoneNumber: "Entre 6 y 15 dígitos" },
    },
    {
      name: "a phone of 16 digits",
      input: { phoneNumber: "1".repeat(16) },
      want: { phoneNumber: "Entre 6 y 15 dígitos" },
    },
    {
      name: "a missing dial code",
      input: { countryCode: "" },
      want: { countryCode: "Este campo es requerido" },
    },
    {
      name: "a departure before the arrival",
      input: {
        arrivalDate: "2026-07-10T00:00:00Z",
        departureDate: "2026-07-09T00:00:00Z",
      },
      want: { departureDate: "No puede ser anterior a la llegada" },
    },
    {
      name: "an arrival three months back",
      input: { arrivalDate: "2026-03-15T00:00:00Z" },
      want: {},
    },
    {
      name: "an arrival one day before that",
      input: { arrivalDate: "2026-03-14T00:00:00Z" },
      want: {
        arrivalDate: "Debe estar entre 3 meses atrás y 1 año adelante",
      },
    },
    {
      name: "a departure one year ahead",
      input: { departureDate: "2027-06-15T00:00:00Z" },
      want: {},
    },
    {
      name: "a departure one day after that",
      input: { departureDate: "2027-06-16T00:00:00Z" },
      want: {
        departureDate: "Debe estar entre 3 meses atrás y 1 año adelante",
      },
    },
    {
      name: "an emergency phone that is not digits",
      input: { emergencyContactPhone: "99a" },
      want: { emergencyContactPhone: "Entre 6 y 15 dígitos" },
    },
    {
      name: "an emergency contact name with digits",
      input: { emergencyContactName: "Luis 2" },
      want: {
        emergencyContactName:
          "Solo letras, separadas por un espacio, guion, apóstrofe o punto",
      },
    },
    {
      name: "an emergency phone without its dial code",
      input: {
        emergencyContactPhone: "999888777",
        emergencyContactCountryCode: "",
      },
      want: { emergencyContactCountryCode: "Este campo es requerido" },
    },
    {
      name: "no emergency phone nor dial code",
      input: { emergencyContactPhone: "", emergencyContactCountryCode: "" },
      want: {},
    },
    {
      name: "an invalid emergency email",
      input: { emergencyContactEmail: "luis@" },
      want: { emergencyContactEmail: "Correo inválido" },
    },
  ])("validates $name", ({ input, want }) => {
    const result = v.safeParse(personSchema(TRAVEL_FORM), {
      ...VALID_PERSON,
      ...input,
    });

    expect(firstErrors(result)).toEqual(want);
  });

  it("normalizes names, email and document like the server", () => {
    const result = v.parse(personSchema(TEST_FORM), {
      ...VALID_PERSON,
      firstName: "  Ana   María ",
      email: " Ana@Example.COM ",
      idTypeId: "passport",
      documentNumber: " ab1234 ",
    });

    expect(result).toMatchObject({
      firstName: "Ana María",
      email: "ana@example.com",
      documentNumber: "AB1234",
    });
  });

  it.each([
    {
      name: "an unchanged stored arrival outside the window",
      stored: "2025-01-10T00:00:00Z",
      arrival: "2025-01-10T00:00:00Z",
      want: {},
    },
    {
      name: "a changed arrival outside the window",
      stored: "2025-01-10T00:00:00Z",
      arrival: "2025-01-11T00:00:00Z",
      want: {
        arrivalDate: "Debe estar entre 3 meses atrás y 1 año adelante",
      },
    },
  ])("lets staff keep $name", ({ stored, arrival, want }) => {
    const schema = personSchema(TRAVEL_FORM, {
      arrivalDate: stored,
      departureDate: "",
    });

    const result = v.safeParse(schema, {
      ...VALID_PERSON,
      arrivalDate: arrival,
    });

    expect(firstErrors(result)).toEqual(want);
  });
});

describe("travelDateRange", () => {
  it.each([
    {
      name: "mid month",
      now: "2026-06-15T10:00:00Z",
      want: { min: "2026-03-15T00:00:00Z", max: "2027-06-15T00:00:00Z" },
    },
    {
      name: "new year's day",
      now: "2026-01-01T00:00:00Z",
      want: { min: "2025-10-01T00:00:00Z", max: "2027-01-01T00:00:00Z" },
    },
  ])("spans 3 months back to 1 year ahead: $name", ({ now, want }) => {
    expect(travelDateRange(new Date(now))).toEqual(want);
  });
});

const VALID_SELECTION: SelectionValues = {
  ...emptySelection("PEN"),
  sessionMode: "EACH",
  mealMode: "NONE",
  sessionIds: ["s1"],
};

describe("selectionSchema", () => {
  it.each([
    { name: "a valid selection", form: TEST_FORM, input: {}, want: {} },
    {
      name: "no session",
      form: TEST_FORM,
      input: { sessionIds: [] },
      want: { sessionIds: "Selecciona al menos una sesión" },
    },
    {
      name: "no session on a form that picks them all",
      form: { ...TEST_FORM, disableSessionSelection: true },
      input: { sessionIds: [], sessionMode: "" },
      want: {},
    },
    {
      name: "no session mode",
      form: TEST_FORM,
      input: { sessionMode: "" },
      want: { sessionMode: "Este campo es requerido" },
    },
    {
      name: "no meal mode",
      form: TEST_FORM,
      input: { mealMode: "" },
      want: { mealMode: "Este campo es requerido" },
    },
    {
      name: "no meal mode on a form without meal selection",
      form: { ...TEST_FORM, disableMealSelection: true },
      input: { mealMode: "", dietaryPreference: "REGULAR" as const },
      want: {},
    },
    {
      name: "included meals without a dietary preference",
      form: { ...TEST_FORM, disableMealSelection: true },
      input: { mealMode: "", mealIds: [], dietaryPreference: "" as const },
      want: { dietaryPreference: "Selecciona la preferencia de comida" },
    },
    {
      name: "included meals without a price, so no dietary preference",
      form: { ...TEST_FORM, disableMealSelection: true },
      input: {
        currencyCode: "USD",
        mealMode: "",
        mealIds: [],
        dietaryPreference: "" as const,
      },
      want: {},
    },
    {
      name: "no currency",
      form: TEST_FORM,
      input: { currencyCode: "" },
      want: { currencyCode: "Este campo es requerido" },
    },
    {
      name: "an unknown currency",
      form: TEST_FORM,
      input: { currencyCode: "ABC" },
      want: { currencyCode: "Este campo es requerido" },
    },
    {
      name: "100 sessions",
      form: TEST_FORM,
      input: { sessionIds: ids(100) },
      want: {},
    },
    {
      name: "101 sessions",
      form: TEST_FORM,
      input: { sessionIds: ids(101) },
      want: { sessionIds: "Máximo 100 elementos" },
    },
    {
      name: "a repeated session",
      form: TEST_FORM,
      input: { sessionIds: ["s1", "s1"] },
      want: { sessionIds: "No se pueden repetir" },
    },
    {
      name: "101 meals",
      form: TEST_FORM,
      input: { mealIds: ids(101), dietaryPreference: "REGULAR" },
      want: { mealIds: "Máximo 100 elementos" },
    },
    {
      name: "meals without a dietary preference",
      form: TEST_FORM,
      input: { mealIds: ["m1"] },
      want: { dietaryPreference: "Selecciona la preferencia de comida" },
    },
    {
      name: "meals with a dietary preference",
      form: TEST_FORM,
      input: { mealIds: ["m1"], dietaryPreference: "VEGETARIAN" as const },
      want: {},
    },
    {
      name: "meals included by the form without a dietary preference",
      form: { ...TEST_FORM, disableMealSelection: true },
      input: {},
      want: { dietaryPreference: "Selecciona la preferencia de comida" },
    },
    {
      name: "no meal on a form that picks every session",
      form: { ...TEST_FORM, disableSessionSelection: true },
      input: { sessionIds: [], mealIds: [] },
      want: {},
    },
    {
      name: "a donation at the maximum",
      form: TEST_FORM,
      input: { donationText: "10000" },
      want: {},
    },
    {
      name: "a donation one cent past the maximum",
      form: TEST_FORM,
      input: { donationText: "10000.01" },
      want: {
        donationText: "Monto inválido. Máximo 10000.00, hasta 2 decimales",
      },
    },
    {
      name: "a donation past the server's maximum",
      form: { ...TEST_FORM, maxDonationCents: 5000 },
      input: { donationText: "50.01" },
      want: {
        donationText: "Monto inválido. Máximo 50.00, hasta 2 decimales",
      },
    },
    {
      name: "a donation with three decimals",
      form: TEST_FORM,
      input: { donationText: "1.005" },
      want: {
        donationText: "Monto inválido. Máximo 10000.00, hasta 2 decimales",
      },
    },
  ])("validates $name", ({ form, input, want }) => {
    const result = v.safeParse(selectionSchema(form), {
      ...VALID_SELECTION,
      ...input,
    });

    expect(firstErrors(result)).toEqual(want);
  });

  it.each([
    { name: "empty keeps the catalog price", override: "", want: true },
    { name: "a price", override: "80.50", want: true },
    { name: "zero", override: "0", want: true },
    { name: "text", override: "abc", want: false },
  ])("validates a staff price override: $name", ({ override, want }) => {
    const result = v.safeParse(selectionSchema(TEST_FORM), {
      ...VALID_SELECTION,
      overrides: { s1: override },
    });

    expect(result.success).toBe(want);
  });

  it.each([
    { name: "an unselected session", form: TEST_FORM, id: "s2" },
    { name: "an unselected meal", form: TEST_FORM, id: "m1" },
  ])("ignores the price override of $name", ({ form, id }) => {
    const result = v.safeParse(selectionSchema(form), {
      ...VALID_SELECTION,
      overrides: { [id]: "abc" },
    });

    expect(result.success).toBe(true);
  });

  it("validates the override of every item when the form picks them all", () => {
    const result = v.safeParse(
      selectionSchema({
        ...TEST_FORM,
        disableSessionSelection: true,
        disableMealSelection: true,
      }),
      { ...VALID_SELECTION, sessionIds: [], overrides: { m1: "abc" } },
    );

    expect(result.success).toBe(false);
  });

  it("keeps an override per session and meal, empty by default", () => {
    const result = v.parse(selectionSchema(TEST_FORM), VALID_SELECTION);

    expect(result.overrides).toEqual({ s1: "", s2: "", m1: "" });
  });
});

describe("consentSchema", () => {
  it.each([
    { name: "required and accepted", required: true, accepted: true, ok: true },
    {
      name: "required and not accepted",
      required: true,
      accepted: false,
      ok: false,
    },
    { name: "not required", required: false, accepted: false, ok: true },
  ])("validates $name", ({ required, accepted, ok }) => {
    const result = v.safeParse(consentSchema(required), {
      privacyAccepted: accepted,
    });

    expect(firstErrors(result)).toEqual(
      ok ? {} : { privacyAccepted: "Debes aceptar la política de privacidad" },
    );
  });
});
