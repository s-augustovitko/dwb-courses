import type { Cart, PublicForm } from "~/models";

/** A form with two sessions, one meal and two discounts. */
export const TEST_FORM: PublicForm = {
  id: "11111111-1111-4111-8111-111111111111",
  title: "Curso de Meditación de Verano",
  description: "Un curso de tres días",
  showArrivalAndDeparture: false,
  showInsurance: false,
  showEmergencyContact: false,
  disableSessionSelection: false,
  disableMealSelection: false,
  disableDonation: false,
  maxDonationCents: 1_000_000,
  currencies: [
    { code: "PEN", displayName: "Soles (S/)", isDefault: true },
    { code: "USD", displayName: "Dólares (US$)", isDefault: false },
  ],
  idTypes: [
    { id: "dni", label: "DNI", allowLetters: false, maxLen: 8 },
    { id: "passport", label: "Pasaporte", allowLetters: true, maxLen: 12 },
  ],
  sessions: [
    {
      id: "s1",
      name: "Sesión de apertura",
      hintText: "",
      date: "2026-07-10T15:00:00Z",
      prices: [
        { currencyCode: "PEN", amountCents: 10000 },
        { currencyCode: "USD", amountCents: 3000 },
      ],
    },
    {
      id: "s2",
      name: "Sesión de cierre",
      hintText: "",
      date: "2026-07-11T15:00:00Z",
      prices: [{ currencyCode: "PEN", amountCents: 10000 }],
    },
  ],
  meals: [
    {
      id: "m1",
      name: "Almuerzo",
      hintText: "",
      date: "2026-07-10T00:00:00Z",
      prices: [{ currencyCode: "PEN", amountCents: 2500 }],
    },
  ],
  discounts: [],
};

export const TEST_CART: Cart = {
  orderId: "o1",
  formId: TEST_FORM.id,
  status: "DRAFT",
  audience: "LOCAL",
  currencyCode: "PEN",
  firstName: "Ana María",
  maskedDocument: "*****678",
  maskedEmail: "a***@example.com",
  dietaryPreference: "REGULAR",
  sessions: [
    {
      manual: false,
      lineId: "s1",
      itemId: "s1",
      name: "Sesión de apertura",
      amountCents: 10000,
    },
  ],
  meals: [
    {
      manual: false,
      lineId: "m1",
      itemId: "m1",
      name: "Almuerzo",
      amountCents: 2500,
    },
  ],
  discounts: [],
  donationCents: 2000,
  totalCents: 14500,
  paidCents: 0,
  paymentPending: false,
  onlinePayable: true,
};
