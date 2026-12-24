import * as v from "valibot";
import { describe, expect, it } from "vitest";
import {
  buildPersonPayload,
  buildRegistrationPayload,
  toOverrides,
} from "./payload";
import { TEST_FORM } from "./testdata";
import { emptyPerson, emptySelection } from "./types";
import { type Person, personSchema, selectionSchema } from "./validation";

const PERSON: Person = v.parse(personSchema(TEST_FORM), {
  ...emptyPerson(),
  idTypeId: "dni",
  documentNumber: "12345678",
  firstName: "Ana",
  lastName: "Quispe",
  phoneNumber: "987654321",
  email: "ana@example.com",
});

const EMPTY_OPTIONALS = {
  arrivalDate: null,
  departureDate: null,
  insuranceProvider: null,
  insurancePolicyNumber: null,
  emergencyContactName: null,
  emergencyContactPhone: null,
  emergencyContactCountryCode: null,
  emergencyContactEmail: null,
};

const STORED_OPTIONALS = {
  arrivalDate: "2026-07-10T00:00:00Z",
  departureDate: "2026-07-12T00:00:00Z",
  insuranceProvider: "Rímac",
  insurancePolicyNumber: "P-1",
  emergencyContactName: "Luis",
  emergencyContactPhone: "5551234",
  emergencyContactCountryCode: "+1",
  emergencyContactEmail: "luis@example.com",
};

const SHOWN_SECTIONS = {
  showArrivalAndDeparture: true,
  showInsurance: true,
  showEmergencyContact: true,
};

const HIDDEN_SECTIONS = {
  showArrivalAndDeparture: false,
  showInsurance: false,
  showEmergencyContact: false,
};

describe("buildPersonPayload", () => {
  it.each([
    {
      name: "empty optional fields as null",
      input: {},
      form: SHOWN_SECTIONS,
      want: EMPTY_OPTIONALS,
    },
    {
      name: "null for the sections the form hides",
      input: STORED_OPTIONALS,
      form: HIDDEN_SECTIONS,
      want: EMPTY_OPTIONALS,
    },
    {
      name: "travel dates as unix seconds",
      input: {
        arrivalDate: "2026-07-10T00:00:00Z",
        departureDate: "2026-07-12T00:00:00Z",
      },
      form: SHOWN_SECTIONS,
      want: { arrivalDate: 1783641600, departureDate: 1783814400 },
    },
    {
      name: "the emergency dial code only with a phone",
      input: { emergencyContactCountryCode: "+1" },
      form: SHOWN_SECTIONS,
      want: { emergencyContactCountryCode: null },
    },
    {
      name: "the emergency phone with its dial code",
      input: {
        emergencyContactPhone: "5551234",
        emergencyContactCountryCode: "+1",
      },
      form: SHOWN_SECTIONS,
      want: {
        emergencyContactPhone: "5551234",
        emergencyContactCountryCode: "+1",
      },
    },
    {
      name: "the insurance as typed",
      input: { insuranceProvider: "Rímac", insurancePolicyNumber: "P-1" },
      form: SHOWN_SECTIONS,
      want: { insuranceProvider: "Rímac", insurancePolicyNumber: "P-1" },
    },
  ])("sends $name", ({ input, form, want }) => {
    expect(
      buildPersonPayload({ ...PERSON, ...input }, { ...TEST_FORM, ...form }),
    ).toMatchObject({
      idTypeId: "dni",
      documentNumber: "12345678",
      firstName: "Ana",
      lastName: "Quispe",
      countryCode: "+51",
      phoneNumber: "987654321",
      email: "ana@example.com",
      ...want,
    });
  });
});

describe("buildRegistrationPayload", () => {
  it.each([
    { name: "no donation", donationText: "", want: 0 },
    { name: "a donation", donationText: "20.5", want: 2050 },
  ])("sends the selection with $name", ({ donationText, want }) => {
    const selection = v.parse(selectionSchema(TEST_FORM), {
      ...emptySelection("PEN"),
      sessionMode: "EACH",
      mealMode: "EACH",
      sessionIds: ["s1"],
      mealIds: ["m1"],
      dietaryPreference: "VEGETARIAN",
      donationText,
    });

    expect(
      buildRegistrationPayload(TEST_FORM, "LOCAL", PERSON, selection),
    ).toEqual({
      ...buildPersonPayload(PERSON, TEST_FORM),
      formId: TEST_FORM.id,
      audience: "LOCAL",
      currencyCode: "PEN",
      sessionIds: ["s1"],
      mealIds: ["m1"],
      dietaryPreference: "VEGETARIAN",
      donationCents: want,
    });
  });
});

describe("toOverrides", () => {
  it.each([
    {
      name: "no overrides",
      input: {} as Record<string, string>,
      selected: ["s1"],
      want: [],
    },
    {
      name: "empty overrides",
      input: { s1: "", m1: "" },
      selected: ["s1", "m1"],
      want: [],
    },
    {
      name: "typed prices",
      input: { s1: "80", s2: "", m1: "0" },
      selected: ["s1", "s2", "m1"],
      want: [
        { itemId: "s1", priceCents: 8000 },
        { itemId: "m1", priceCents: 0 },
      ],
    },
    {
      name: "only the prices of selected items",
      input: { s1: "80", s2: "abc", m1: "5" },
      selected: ["s1"],
      want: [{ itemId: "s1", priceCents: 8000 }],
    },
  ])("sends $name", ({ input, selected, want }) => {
    expect(toOverrides(input, selected)).toEqual(want);
  });
});
