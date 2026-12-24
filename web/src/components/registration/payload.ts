import type { Audience, FormFields, PublicForm } from "~/models";
import { dateInputToUnix, parseMoneyToCents } from "~/utils";
import type { Person, Selection } from "./validation";

/** Only selected items take a price; empty overrides keep the catalog price, so are not sent. */
export function toOverrides(
  overrides: Record<string, string>,
  selectedIds: string[],
) {
  return Object.entries(overrides)
    .filter(([itemId, text]) => text !== "" && selectedIds.includes(itemId))
    .map(([itemId, text]) => ({
      itemId,
      priceCents: parseMoneyToCents(text),
    }));
}

/** Sections the form hides are sent as null: the form never asked for them. */
export function buildPersonPayload(
  person: Person,
  form: FormFields,
): Record<string, unknown> {
  return {
    idTypeId: person.idTypeId,
    documentNumber: person.documentNumber,
    firstName: person.firstName,
    lastName: person.lastName,
    countryCode: person.countryCode,
    phoneNumber: person.phoneNumber,
    email: person.email,
    ...travelPayload(person, form.showArrivalAndDeparture),
    ...insurancePayload(person, form.showInsurance),
    ...emergencyPayload(person, form.showEmergencyContact),
  };
}

function travelPayload(person: Person, shown: boolean) {
  return {
    arrivalDate: shown ? dateInputToUnix(person.arrivalDate) : null,
    departureDate: shown ? dateInputToUnix(person.departureDate) : null,
  };
}

function insurancePayload(person: Person, shown: boolean) {
  return {
    insuranceProvider: (shown && person.insuranceProvider) || null,
    insurancePolicyNumber: (shown && person.insurancePolicyNumber) || null,
  };
}

function emergencyPayload(person: Person, shown: boolean) {
  const phone = (shown && person.emergencyContactPhone) || null;
  return {
    emergencyContactName: (shown && person.emergencyContactName) || null,
    emergencyContactPhone: phone,
    emergencyContactCountryCode: phone
      ? person.emergencyContactCountryCode
      : null,
    emergencyContactEmail: (shown && person.emergencyContactEmail) || null,
  };
}

export function buildRegistrationPayload(
  form: PublicForm,
  audience: Audience,
  person: Person,
  selection: Selection,
): Record<string, unknown> {
  return {
    ...buildPersonPayload(person, form),
    formId: form.id,
    audience,
    ...buildSelectionPayload(selection),
  };
}

export function buildSelectionPayload(selection: Selection) {
  return {
    currencyCode: selection.currencyCode,
    sessionIds: selection.sessionIds,
    mealIds: selection.mealIds,
    dietaryPreference: selection.dietaryPreference,
    donationCents: parseMoneyToCents(selection.donationText) ?? 0,
  };
}
