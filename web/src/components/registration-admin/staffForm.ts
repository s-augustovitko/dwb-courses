import {
  type DatedItem,
  fetchDatedItems,
  mealConfig,
  sessionConfig,
} from "~/components/dated-items";
import type { Form, FormFields, IdType, PublicOption } from "~/models";
import { Method, request } from "~/utils";

const toPublicOption = (item: DatedItem): PublicOption => ({
  id: item.id,
  name: item.name,
  hintText: item.hintText,
  date: item.date,
  prices: item.prices,
});

/** Built from the staff endpoints because the public one hides disabled forms. */
export async function fetchStaffForm(
  formId: string,
  withIdTypes = true,
): Promise<FormFields> {
  const [form, sessions, meals, idTypes] = await Promise.all([
    request<Form>(`form/${formId}`, Method.GET),
    fetchDatedItems(sessionConfig, formId, true),
    fetchDatedItems(mealConfig, formId, true),
    withIdTypes
      ? request<IdType[]>("id-type", Method.GET, { query: { active: "true" } })
      : Promise.resolve([]),
  ]);

  return {
    id: form.id,
    title: form.title,
    description: form.description,
    showArrivalAndDeparture: form.showArrivalAndDeparture,
    showInsurance: form.showInsurance,
    showEmergencyContact: form.showEmergencyContact,
    disableSessionSelection: form.disableSessionSelection,
    disableMealSelection: form.disableMealSelection,
    disableDonation: form.disableDonation,
    currencies: form.currencies.map((currency) => ({
      code: currency.code,
      displayName: currency.displayName,
      isDefault: currency.isDefault ?? false,
    })),
    idTypes: idTypes.map(({ id, label, allowLetters, maxLen }) => ({
      id,
      label,
      allowLetters,
      maxLen,
    })),
    sessions: sessions.map(toPublicOption),
    meals: meals.map(toPublicOption),
    // The edit modals do not estimate the order; the server recomputes discounts
    discounts: [],
  };
}
