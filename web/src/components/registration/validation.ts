import dayjs from "dayjs";
import * as v from "valibot";
import {
  dietaryOptions,
  type FormFields,
  type PublicForm,
  type PublicIdType,
} from "~/models";
import {
  currencyCode,
  emailField,
  itemIdsField,
  MAX_CENTS,
  MIN_LETTER_DOCUMENT_LEN,
  maxCodePoints,
  optionalEmailField,
  optionalMoneyField,
  optionalText,
  REQUIRED,
  toBackendDate,
} from "~/utils";
import { chosenItems } from "./pricing";

export const NO_SESSION_ERROR = "Selecciona al menos una sesión";
const NO_MEAL_ERROR = "Selecciona al menos una comida";
export const NO_ITEMS_ERROR = "Selecciona al menos una sesión o comida";
const NO_DIETARY_ERROR = "Selecciona la preferencia de comida";

// Mirrors personNamePattern in internal/validate/rules.go, applied after collapseSpaces.
const NAME_PATTERN = /^[\p{L}\p{M}]+(?:(?:\. |[ '.-])[\p{L}\p{M}]+)*\.?$/u;
const INVALID_NAME =
  "Solo letras, separadas por un espacio, guion, apóstrofe o punto";
const MAX_NAME_LEN = 100;

const PHONE_PATTERN = /^\d{6,15}$/;
const INVALID_PHONE = "Entre 6 y 15 dígitos";

const DIGITS_PATTERN = /^\d+$/;
const ALPHANUMERIC_PATTERN = /^[A-Z0-9]+$/;

const TRAVEL_MONTHS_BACK = 3;
const TRAVEL_YEARS_FORWARD = 1;
const TRAVEL_RANGE = "Debe estar entre 3 meses atrás y 1 año adelante";

const collapseSpaces = (value: string) =>
  value.split(/\s+/).filter(Boolean).join(" ");

const personName = () =>
  v.pipe(
    v.string(),
    v.transform(collapseSpaces),
    v.nonEmpty(REQUIRED),
    maxCodePoints(MAX_NAME_LEN),
    v.regex(NAME_PATTERN, INVALID_NAME),
  );

const optionalPersonName = () =>
  v.pipe(
    v.string(),
    v.transform(collapseSpaces),
    maxCodePoints(MAX_NAME_LEN),
    v.check((name) => name === "" || NAME_PATTERN.test(name), INVALID_NAME),
  );

const optionalPhone = () =>
  v.pipe(
    v.string(),
    v.check(
      (phone) => phone === "" || PHONE_PATTERN.test(phone),
      INVALID_PHONE,
    ),
  );

function matchesIdType(document: string, idType: PublicIdType): boolean {
  if (!idType.allowLetters) {
    return DIGITS_PATTERN.test(document) && document.length === idType.maxLen;
  }
  return (
    ALPHANUMERIC_PATTERN.test(document) &&
    document.length >= MIN_LETTER_DOCUMENT_LEN &&
    document.length <= idType.maxLen
  );
}

const documentFormat = (idType: PublicIdType) =>
  idType.allowLetters
    ? `Entre ${MIN_LETTER_DOCUMENT_LEN} y ${idType.maxLen} letras o números`
    : `Exactamente ${idType.maxLen} dígitos`;

const documentField = (idType: PublicIdType | undefined) =>
  v.pipe(
    v.string(),
    v.trim(),
    v.toUpperCase(),
    v.nonEmpty(REQUIRED),
    v.check(
      (document) => !idType || matchesIdType(document, idType),
      idType ? documentFormat(idType) : "",
    ),
  );

export function travelDateRange(now = new Date()): {
  min: string;
  max: string;
} {
  const min = new Date(now);
  min.setUTCMonth(min.getUTCMonth() - TRAVEL_MONTHS_BACK);
  const max = new Date(now);
  max.setUTCFullYear(max.getUTCFullYear() + TRAVEL_YEARS_FORWARD);

  return {
    min: toBackendDate(dayjs.utc(min)),
    max: toBackendDate(dayjs.utc(max)),
  };
}

/** Saved travel dates as DatePicker values; staff may keep them unchanged. */
type StoredTravelDates = { arrivalDate: string; departureDate: string };

// Like travelDateAllowed in internal/registration/person.go: an unchanged stored date skips the
// window.
const travelDate = (stored = "") => {
  const { min, max } = travelDateRange();
  return v.pipe(
    v.string(),
    v.check(
      (date) => date === "" || date === stored || (date >= min && date <= max),
      TRAVEL_RANGE,
    ),
  );
};

export function inputField<T>(input: unknown, key: string, fallback: T): T {
  const value =
    typeof input === "object" && input !== null
      ? Reflect.get(input, key)
      : undefined;
  return (value as T | undefined) ?? fallback;
}

// Built from the input so rules that read another field run as field rules: an object-level
// check would wait until every field is valid, which would hide it.
export const personSchema = (form: FormFields, stored?: StoredTravelDates) =>
  v.lazy((input) => {
    const idTypeId = inputField<string>(input, "idTypeId", "");
    const arrivalDate = inputField<string>(input, "arrivalDate", "");
    const emergencyPhone = inputField<string>(
      input,
      "emergencyContactPhone",
      "",
    );

    // In screen order: a failed submit focuses the first invalid field of this list.
    return v.object({
      firstName: personName(),
      lastName: personName(),
      idTypeId: v.picklist(
        form.idTypes.map((idType) => idType.id),
        REQUIRED,
      ),
      documentNumber: documentField(
        form.idTypes.find((idType) => idType.id === idTypeId),
      ),
      email: emailField(),
      countryCode: v.pipe(v.string(), v.nonEmpty(REQUIRED)),
      phoneNumber: v.pipe(v.string(), v.regex(PHONE_PATTERN, INVALID_PHONE)),

      arrivalDate: travelDate(stored?.arrivalDate),
      departureDate: v.pipe(
        travelDate(stored?.departureDate),
        v.check(
          (date) => !date || !arrivalDate || date >= arrivalDate,
          "No puede ser anterior a la llegada",
        ),
      ),

      insuranceProvider: optionalText(100),
      insurancePolicyNumber: optionalText(64),

      emergencyContactName: optionalPersonName(),
      // Sent only with the phone (buildPersonPayload), which then requires it.
      emergencyContactCountryCode: v.pipe(
        v.string(),
        v.check((code) => !emergencyPhone || code !== "", REQUIRED),
      ),
      emergencyContactPhone: optionalPhone(),
      emergencyContactEmail: optionalEmailField(),
    });
  });

export type PersonSchema = ReturnType<typeof personSchema>;
export type PersonValues = v.InferInput<PersonSchema>;
export type Person = v.InferOutput<PersonSchema>;

export const dietaryField = (required: boolean) =>
  v.pipe(
    v.picklist(["", ...dietaryOptions.map((option) => option.value)]),
    v.check((preference) => !required || preference !== "", NO_DIETARY_ERROR),
  );

// How the person picks sessions or meals; required only while its section is shown.
const selectionModeField = (shown: boolean) =>
  v.pipe(
    v.string(),
    v.check((mode) => !shown || mode !== "", REQUIRED),
  );

/**
 * Staff price per item id: empty keeps the catalog price. One entry per item, as Formisch needs
 * fixed keys; only selected items are checked, the rest are hidden and not sent.
 */
export const overridesField = (itemIds: string[], selectedIds: string[]) =>
  v.object(
    Object.fromEntries(
      itemIds.map((id) => [
        id,
        v.optional(
          selectedIds.includes(id) ? optionalMoneyField(MAX_CENTS) : v.string(),
          "",
        ),
      ]),
    ),
  );

// Mirrors requireSelection and storeDietary in internal/registration/selection.go.
// Fields of a section the form hides keep their initial input.
export const selectionSchema = (form: PublicForm) =>
  v.lazy((input) => {
    const mealsRequired =
      form.disableSessionSelection &&
      form.sessions.length === 0 &&
      !form.disableMealSelection;
    const hasMeals = form.disableMealSelection
      ? form.meals.length > 0
      : inputField<string[]>(input, "mealIds", []).length > 0;

    // In screen order, like personSchema.
    return v.object({
      currencyCode: currencyCode(REQUIRED),
      sessionMode: selectionModeField(!form.disableSessionSelection),
      sessionIds: v.optional(
        v.pipe(
          itemIdsField(),
          v.check(
            (ids) => form.disableSessionSelection || ids.length > 0,
            NO_SESSION_ERROR,
          ),
        ),
        [],
      ),
      mealMode: selectionModeField(
        !form.disableMealSelection && form.meals.length > 0,
      ),
      mealIds: v.optional(
        v.pipe(
          itemIdsField(),
          v.check((ids) => !mealsRequired || ids.length > 0, NO_MEAL_ERROR),
        ),
        [],
      ),
      dietaryPreference: v.optional(dietaryField(hasMeals), ""),
      overrides: overridesField(
        [...form.sessions, ...form.meals].map((item) => item.id),
        chosenItems(
          form,
          inputField<string[]>(input, "sessionIds", []),
          inputField<string[]>(input, "mealIds", []),
        ).map((item) => item.id),
      ),
      donationText: v.optional(optionalMoneyField(form.maxDonationCents), ""),
    });
  });

export type SelectionSchema = ReturnType<typeof selectionSchema>;
export type SelectionValues = v.InferInput<SelectionSchema>;
export type Selection = v.InferOutput<SelectionSchema>;

export const consentSchema = (required: boolean) =>
  v.object({
    // Optional: the switch only renders when consent is required.
    privacyAccepted: v.pipe(
      v.optional(v.boolean(), false),
      v.check(
        (accepted) => accepted || !required,
        "Debes aceptar la política de privacidad",
      ),
    ),
  });
