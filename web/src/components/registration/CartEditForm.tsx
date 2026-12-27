import { Field, Form, type FormStore } from "@formisch/solid/v2";
import { type Component, Show } from "solid-js";
import { BusyButton, MoneyInput } from "~/components/global";
import type { Cart, PublicCurrency, PublicForm } from "~/models";
import { centsToDecimal, parseMoneyToCents } from "~/utils";
import { chosenMeals, chosenSessions } from "./pricing";
import { SelectionFields } from "./SelectionFields";
import type { Selection, SelectionSchema, SelectionValues } from "./validation";

/** The cart's selection as the person picked it, one by one. */
export function cartSelectionInput(cart: Cart): SelectionValues {
  return {
    currencyCode: cart.currencyCode,
    sessionMode: "EACH",
    mealMode: cart.meals.length > 0 ? "EACH" : "NONE",
    sessionIds: cart.sessions.map((line) => line.itemId),
    mealIds: cart.meals.map((line) => line.itemId),
    dietaryPreference: cart.dietaryPreference,
    donationText:
      cart.donationCents > 0 ? centsToDecimal(cart.donationCents) : "",
    overrides: {},
  };
}

const sameIds = (a: string[] = [], b: string[] = []) =>
  [...a].sort().join() === [...b].sort().join();

/** Whether the typed selection, or what the form includes by itself, differs from the cart. */
export function selectionDiffers(
  input: Partial<SelectionValues>,
  cart: Cart,
  form: PublicForm,
): boolean {
  const stored = cartSelectionInput(cart);
  const picked = {
    currencyCode: input.currencyCode ?? "",
    sessionIds: input.sessionIds ?? [],
    mealIds: input.mealIds ?? [],
  };
  const sessionIds = form.disableSessionSelection
    ? chosenSessions(form, picked).map((session) => session.id)
    : picked.sessionIds;
  const mealIds = form.disableMealSelection
    ? chosenMeals(form, picked).map((meal) => meal.id)
    : picked.mealIds;
  return (
    input.currencyCode !== stored.currencyCode ||
    !sameIds(sessionIds, stored.sessionIds) ||
    !sameIds(mealIds, stored.mealIds) ||
    (mealIds.length ? input.dietaryPreference : "") !==
      (stored.mealIds?.length ? stored.dietaryPreference : "") ||
    (parseMoneyToCents(input.donationText?.trim() || "0") ?? -1) !==
      cart.donationCents
  );
}

/** The selection without what the form no longer offers: sessions, meals or donations. */
export function offeredSelection<T extends SelectionValues>(
  selection: T,
  form: PublicForm,
): T {
  const offered = (ids: string[] = [], options: { id: string }[]) =>
    ids.filter((id) => options.some((option) => option.id === id));
  return {
    ...selection,
    sessionIds: offered(selection.sessionIds, form.sessions),
    mealIds: offered(selection.mealIds, form.meals),
    donationText: form.disableDonation ? "" : selection.donationText,
  };
}

/** The selection, started over in the first currency when its own is no longer offered. */
export function inOfferedCurrency<T extends SelectionValues>(
  selection: T,
  currencies: PublicCurrency[],
): T {
  if (currencies.some(({ code }) => code === selection.currencyCode)) {
    return selection;
  }
  return {
    ...selection,
    currencyCode: currencies[0]?.code ?? "",
    sessionIds: [],
    mealIds: [],
  };
}

type Props = {
  of: FormStore<SelectionSchema>;
  form: PublicForm;
  currencies: PublicCurrency[];
  busy: boolean;
  disabled: boolean;
  onSubmit: (values: Selection) => Promise<unknown>;
};

/** Lets the person change the currency, sessions, meals and donation of a draft. */
export const CartEditForm: Component<Props> = (props) => (
  <Form of={props.of} class="box" onSubmit={(output) => props.onSubmit(output)}>
    <h2 class="title is-4">Tu selección</h2>
    <SelectionFields
      of={props.of}
      form={props.form}
      currencies={props.currencies}
    />

    <Show when={!props.form.disableDonation}>
      <Field of={props.of} path={["donationText"]}>
        {(field) => (
          <MoneyInput
            {...field.props}
            value={field.input}
            error={field.errors?.[0]}
            edited={field.isEdited}
            submitted={props.of.isSubmitted}
            label="Donación (opcional)"
          />
        )}
      </Field>
    </Show>

    <BusyButton
      type="submit"
      class="button"
      busy={props.busy}
      disabled={props.disabled}
    >
      Actualizar
    </BusyButton>
  </Form>
);
