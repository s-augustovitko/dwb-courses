import type { Audience, PublicCurrency, PublicForm } from "~/models";
import { isPriced } from "./pricing";

// A form that includes every session needs one with a price to register in a currency.
const usableCurrencies = (form: PublicForm) =>
  form.currencies.filter(
    ({ code }) =>
      !form.disableSessionSelection ||
      form.sessions.some((session) => isPriced(session, code)),
  );

/** Audiences a form supports: local needs the default currency, foreigner needs another one. */
export function audienceOptions(form: PublicForm): Audience[] {
  const currencies = usableCurrencies(form);
  const hasDefault = currencies.some((c) => c.isDefault);
  const hasForeign = currencies.some((c) => !c.isDefault);

  return [
    ...(hasDefault ? (["LOCAL"] as const) : []),
    ...(hasForeign ? (["FOREIGNER"] as const) : []),
  ];
}

export function currenciesFor(
  form: PublicForm,
  audience: Audience,
): PublicCurrency[] {
  return usableCurrencies(form).filter((c) =>
    audience === "LOCAL" ? c.isDefault : !c.isDefault,
  );
}
