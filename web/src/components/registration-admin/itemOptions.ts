import * as v from "valibot";
import type { SelectOption } from "~/components/global";
import {
  dietaryField,
  inputField,
  isPriced,
  NO_ITEMS_ERROR,
  NO_SESSION_ERROR,
  overridesField,
  priceIn,
  toSwitchOption,
} from "~/components/registration";
import type { CartLine, PublicOption } from "~/models";
import { formatCents, itemIdsField } from "~/utils";

// Mirrors requireEditedItems in internal/registration/adminitems.go.
export const itemsSchema = (sessionsRequired: boolean, addableIds: string[]) =>
  v.lazy((input) => {
    const sessionIds = inputField<string[]>(input, "sessionIds", []);
    const mealIds = inputField<string[]>(input, "mealIds", []);
    const mealCount = mealIds.length;

    return v.object({
      sessionIds: v.pipe(
        itemIdsField(),
        v.check((ids) => !sessionsRequired || ids.length > 0, NO_SESSION_ERROR),
        v.check((ids) => ids.length + mealCount > 0, NO_ITEMS_ERROR),
      ),
      mealIds: itemIdsField(),
      dietaryPreference: dietaryField(mealCount > 0),
      overrides: overridesField(addableIds, [...sessionIds, ...mealIds]),
    });
  });

/** Options priced at what the order already holds, plus lines the catalog no longer lists. */
export function withOrderPrices(
  options: PublicOption[],
  lines: CartLine[],
  currencyCode: string,
): PublicOption[] {
  const orderPrices = (line: CartLine) => [
    { currencyCode, amountCents: line.amountCents },
  ];

  const listed = options.map((option) => {
    const line = lines.find((l) => l.itemId === option.id);
    return line ? { ...option, prices: orderPrices(line) } : option;
  });
  const missing = lines
    .filter((line) => !options.some((option) => option.id === line.itemId))
    .map((line) => ({
      id: line.itemId,
      name: `${line.name} (ya incluida)`,
      hintText: "",
      date: "",
      prices: orderPrices(line),
    }));

  return [...listed, ...missing];
}

export function selectOptions(
  options: PublicOption[],
  currencyCode: string,
  withTime: boolean,
): SelectOption[] {
  return options
    .filter((option) => isPriced(option, currencyCode))
    .map((option) => ({
      value: option.id,
      label: `${toSwitchOption(option, currencyCode, withTime).label} - ${formatCents(currencyCode, priceIn(option, currencyCode))}`,
    }));
}
