import type { SwitchGroupOption } from "~/components/global";
import type {
  Cart,
  CartLine,
  PricedItem,
  PublicDiscount,
  PublicForm,
  PublicOption,
} from "~/models";
import {
  formatCalendarDate,
  formatCents,
  formatDateTime,
  parseMoneyToCents,
} from "~/utils";
import type { OrderLines } from "./OrderTable";

type Priced = Pick<PricedItem, "prices">;

export function priceIn(item: Priced, currencyCode: string): number {
  return (
    item.prices.find((p) => p.currencyCode === currencyCode)?.amountCents ?? 0
  );
}

/** Options that have no price in the currency cannot be ordered, discounts are not offered. */
export function isPriced(item: Priced, currencyCode: string): boolean {
  return item.prices.some((p) => p.currencyCode === currencyCode);
}

type Picked = {
  currencyCode: string;
  sessionIds: string[];
  mealIds: string[];
};

/** The sessions the order will hold: without selection, all those with a price. */
export function chosenSessions(
  form: PublicForm,
  picked: Picked,
): PublicOption[] {
  return form.sessions.filter((session) =>
    form.disableSessionSelection
      ? isPriced(session, picked.currencyCode)
      : picked.sessionIds.includes(session.id),
  );
}

/** The meals the order will hold: without selection, all those with a price. */
export function chosenMeals(form: PublicForm, picked: Picked): PublicOption[] {
  return form.meals.filter((meal) =>
    form.disableMealSelection
      ? isPriced(meal, picked.currencyCode)
      : picked.mealIds.includes(meal.id),
  );
}

export const chosenItems = (form: PublicForm, picked: Picked) => [
  ...chosenSessions(form, picked),
  ...chosenMeals(form, picked),
];

export const sumCents = (lines: CartLine[]) =>
  lines.reduce((sum, line) => sum + line.amountCents, 0);

export const cartBalance = (cart: Cart) => cart.totalCents - cart.paidCents;

export const cartSettled = (cart: Cart) =>
  cart.status === "PAID" || cart.status === "PARTIALLY_REFUNDED";

type Chosen = Picked & {
  donationText: string;
  /** Staff price per item id: empty keeps the catalog price. */
  overrides?: Record<string, string | undefined>;
};

type MissedDiscount = {
  discount: PublicDiscount;
  needsSessions: boolean;
  needsMeals: boolean;
};

function toLines(
  options: PublicOption[],
  chosen: Chosen,
  withTime: boolean,
): CartLine[] {
  return options.map((option) => {
    const override = chosen.overrides?.[option.id];
    return {
      manual: false,
      lineId: option.id,
      itemId: option.id,
      name: toSwitchOption(option, chosen.currencyCode, withTime).label,
      amountCents: override
        ? (parseMoneyToCents(override) ?? 0)
        : priceIn(option, chosen.currencyCode),
    };
  });
}

/** Mirrors internal/registration/autodiscounts.go: discounts need every session (MEALS_INCLUDED
 * also a meal, and is worth the meals) and are capped in order at the sessions and meals. */
export function estimateOrder(
  form: PublicForm,
  chosen: Chosen,
): { order: OrderLines; missed: MissedDiscount[] } {
  const { currencyCode } = chosen;
  const sessions = toLines(chosenSessions(form, chosen), chosen, true);
  const meals = toLines(chosenMeals(form, chosen), chosen, false);
  const allSessions =
    sessions.length > 0 &&
    (form.disableSessionSelection || sessions.length === form.sessions.length);

  const discounts: CartLine[] = [];
  const missed: MissedDiscount[] = [];
  // Sessions and meals not yet discounted; the donation never is.
  let remaining = sumCents(sessions) + sumCents(meals);

  for (const discount of form.discounts) {
    if (!isPriced(discount, currencyCode)) continue;

    const includesMeals = discount.discountType === "MEALS_INCLUDED";
    const needsMeals = includesMeals && meals.length === 0;
    if (!allSessions || needsMeals) {
      missed.push({ discount, needsSessions: !allSessions, needsMeals });
      continue;
    }

    const amountCents = Math.min(
      includesMeals ? sumCents(meals) : priceIn(discount, currencyCode),
      remaining,
    );
    remaining -= amountCents;
    if (amountCents > 0) {
      discounts.push({
        manual: false,
        lineId: discount.id,
        itemId: discount.id,
        name: discount.name,
        amountCents,
        hintText: discount.hintText,
        cutoffDate: discount.cutoffDate,
      });
    }
  }

  const donationCents = parseMoneyToCents(chosen.donationText) ?? 0;

  return {
    order: {
      currencyCode,
      sessions,
      meals,
      discounts,
      donationCents,
      totalCents: remaining + donationCents,
    },
    missed,
  };
}

/** e.g. "Elige todas las sesiones para obtener Preventa | hasta el 30 de oct. (- S/ 50.00)". */
export function discountHint(missed: MissedDiscount, currencyCode: string) {
  const { discount } = missed;
  const needs = [
    missed.needsSessions && "todas las sesiones",
    missed.needsMeals && "al menos una comida",
  ]
    .filter(Boolean)
    .join(" y ");
  const details =
    discount.discountType === "MEALS_INCLUDED"
      ? "tus comidas sin costo"
      : `- ${formatCents(currencyCode, priceIn(discount, currencyCode))}`;

  return `Elige ${needs} para obtener ${discountTitle(discount)} (${details})`;
}

const joinParts = (...parts: string[]) => parts.filter(Boolean).join(" | ");

export const discountTitle = (discount: {
  name: string;
  cutoffDate?: string;
}) =>
  joinParts(
    discount.name,
    discount.cutoffDate
      ? `hasta el ${formatDateTime(discount.cutoffDate, "D [de] MMM")}`
      : "",
  );

export function toSwitchOption(
  option: PublicOption,
  currencyCode: string,
  withTime: boolean,
): SwitchGroupOption {
  const priced = isPriced(option, currencyCode);

  return {
    value: option.id,
    label: joinParts(
      option.name,
      withTime
        ? formatDateTime(option.date, "ddd D [de] MMM | HH:mm")
        : formatCalendarDate(option.date, "ddd D [de] MMM"),
    ),
    subtitle: joinParts(
      priced
        ? formatCents(currencyCode, priceIn(option, currencyCode))
        : "Sin precio en esta moneda",
      option.hintText,
    ),
    disabled: !priced,
  };
}
