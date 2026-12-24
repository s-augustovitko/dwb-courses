import dayjs from "dayjs";
import * as v from "valibot";
import { type DiscountType, discountTypeMap } from "~/models";
import {
  DATE_RANGE_MESSAGE,
  isInDateRange,
  isValidDate,
  optionalText,
  parseMoneyToCents,
  priceField,
  REQUIRED,
  requiredText,
} from "~/utils";

type CutoffInput = { discountType: string; cutoffDate: string };

const whenEarlyBird =
  (isValid: (cutoff: string) => boolean) => (input: CutoffInput) =>
    input.discountType !== "EARLY_BIRD" || isValid(input.cutoffDate);

/** The error of one discount amount: a valid price of at least 0.01. */
function amountError(amount: string): string | undefined {
  const result = v.safeParse(priceField(), amount);
  if (!result.success) return result.issues[0].message;
  if ((parseMoneyToCents(amount) ?? 0) < 1) {
    return "El descuento debe ser mayor a 0";
  }
  return undefined;
}

/** `savedCutoff` is the edited discount's cutoff, which may stay as it is however old. */
export function discountSchema(savedCutoff: () => string) {
  return v.pipe(
    v.object({
      discountType: v.picklist(
        Object.keys(discountTypeMap) as DiscountType[],
        "Selecciona un tipo",
      ),
      name: requiredText(100),
      hintText: optionalText(64),
      cutoffDate: v.string(),
      prices: v.array(v.string()),
    }),

    // MEALS_INCLUDED hides the amounts, since the server uses the selected meals' total.
    v.rawCheck(({ dataset, addIssue }) => {
      const input = dataset.value as {
        discountType?: unknown;
        prices?: unknown;
      };
      if (input.discountType === "MEALS_INCLUDED") return;
      if (!Array.isArray(input.prices)) return;

      input.prices.forEach((amount: unknown, index) => {
        const message =
          typeof amount === "string" ? amountError(amount) : undefined;
        if (!message) return;

        addIssue({
          message,
          path: [
            {
              type: "object",
              origin: "value",
              input,
              key: "prices",
              value: input.prices,
            },
            {
              type: "array",
              origin: "value",
              input: input.prices as unknown[],
              key: index,
              value: amount,
            },
          ],
        });
      });
    }),

    v.forward(
      v.partialCheck(
        [["discountType"], ["cutoffDate"]],
        whenEarlyBird(Boolean),
        REQUIRED,
      ),
      ["cutoffDate"],
    ),

    v.forward(
      v.partialCheck(
        [["discountType"], ["cutoffDate"]],
        whenEarlyBird(
          (cutoff) =>
            !cutoff ||
            cutoff === savedCutoff() ||
            (isValidDate(cutoff) && isInDateRange(cutoff)),
        ),
        DATE_RANGE_MESSAGE,
      ),
      ["cutoffDate"],
    ),

    v.forward(
      v.partialCheck(
        [["discountType"], ["cutoffDate"]],
        whenEarlyBird(
          (cutoff) =>
            !cutoff ||
            cutoff === savedCutoff() ||
            dayjs(cutoff).isAfter(dayjs()),
        ),
        "La fecha límite debe ser en el futuro",
      ),
      ["cutoffDate"],
    ),

    // MEALS_INCLUDED amounts become 0 (the typed ones stay in the form).
    v.transform((input) =>
      input.discountType === "MEALS_INCLUDED"
        ? { ...input, prices: input.prices.map(() => "0") }
        : input,
    ),
  );
}

export type CreateUpdateDiscountSchema = v.InferOutput<
  ReturnType<typeof discountSchema>
>;
