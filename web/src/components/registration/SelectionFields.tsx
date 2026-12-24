import {
  Field,
  type FormStore,
  getInput,
  reset,
  setInput,
  validate,
} from "@formisch/solid/v2";
import { type Component, createMemo, createStore, For, Show } from "solid-js";
import { HintIcon, RadioGroup, Select } from "~/components/global";
import { dietaryOptions, type PublicCurrency, type PublicForm } from "~/models";
import { idsForMode, OptionList } from "./OptionList";
import { OrderTable } from "./OrderTable";
import { discountHint, estimateOrder } from "./pricing";
import type { SelectionSchema } from "./validation";

type ListName = "sessionIds" | "mealIds";

const LIST_NAMES: ListName[] = ["sessionIds", "mealIds"];
const MODE_FIELD = { sessionIds: "sessionMode", mealIds: "mealMode" } as const;

type Props = {
  of: FormStore<SelectionSchema>;
  form: PublicForm;
  currencies: PublicCurrency[];
};

export const SelectionFields: Component<Props> = (props) => {
  const currencyCode = () =>
    getInput(props.of, { path: ["currencyCode"] }) ?? "";
  const mealIds = () => getInput(props.of, { path: ["mealIds"] }) ?? [];

  const mealsChosen = () =>
    props.form.disableMealSelection
      ? props.form.meals.length > 0
      : mealIds().length > 0;

  const estimate = createMemo(() => {
    const input = getInput(props.of);
    return estimateOrder(props.form, {
      currencyCode: input.currencyCode ?? "",
      sessionIds: input.sessionIds ?? [],
      mealIds: input.mealIds ?? [],
      donationText: input.donationText ?? "",
      overrides: input.overrides,
    });
  });

  const order = () => estimate().order;

  // The days picked in the "Por días" mode, per list.
  const [days, setDays] = createStore<Record<ListName, string[]>>({
    sessionIds: [],
    mealIds: [],
  });

  const optionsOf = (name: ListName) =>
    name === "sessionIds" ? props.form.sessions : props.form.meals;
  const modeOf = (name: ListName) =>
    getInput(props.of, { path: [MODE_FIELD[name]] }) ?? "";

  function setItems(name: ListName, ids: string[]) {
    // Writing marks the list edited, which reveals its error; skip a write that changes nothing.
    const current = getInput(props.of, { path: [name] }) ?? [];
    if (ids.join() === current.join()) return;
    setInput(props.of, { path: [name], input: ids });
    validate(props.of);
  }

  // A mode other than "one by one" selects the items itself, which is not an edit of the list.
  function handleModeChange(name: ListName, mode: string) {
    const ids = idsForMode(mode, days[name], optionsOf(name), currencyCode());
    if (!ids) return;
    reset(props.of, { path: [name], initialInput: ids });
    validate(props.of);
  }

  function handleDaysChange(name: ListName, picked: string[]) {
    setDays((draft) => {
      draft[name].splice(0, draft[name].length, ...picked);
    });
    setItems(
      name,
      idsForMode(modeOf(name), picked, optionsOf(name), currencyCode()) ?? [],
    );
  }

  // Prices differ per currency, so a new currency starts the selection over.
  function handleCurrencyChange(code: string) {
    for (const name of LIST_NAMES) {
      setItems(
        name,
        idsForMode(modeOf(name), days[name], optionsOf(name), code) ?? [],
      );
    }
  }

  return (
    <>
      <Show
        when={props.currencies.length > 1}
        fallback={
          <p class="mb-4">
            Moneda: <strong>{props.currencies[0]?.displayName}</strong>
          </p>
        }
      >
        <Field of={props.of} path={["currencyCode"]}>
          {(field) => (
            <Select
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={props.of.isSubmitted}
              required
              label="Moneda"
              options={props.currencies.map((currency) => ({
                value: currency.code,
                label: currency.displayName,
              }))}
              onChange={(event) => {
                field.props.onChange(event);
                handleCurrencyChange(event.currentTarget.value);
              }}
            />
          )}
        </Field>
      </Show>

      <Show when={!props.form.disableSessionSelection}>
        <Field of={props.of} path={["sessionIds"]}>
          {(field) => (
            <OptionList
              of={props.of}
              name="sessionIds"
              modeName="sessionMode"
              label="Sesiones"
              modes={[
                { value: "EACH", label: "Por sesión" },
                { value: "ALL", label: "Todas las sesiones" },
                { value: "DAY", label: "Por días" },
              ]}
              withTime
              options={props.form.sessions}
              chosen={field.input ?? []}
              days={days.sessionIds}
              currencyCode={currencyCode()}
              error={field.errors?.[0]}
              edited={field.isEdited}
              onModeChange={(mode) => handleModeChange("sessionIds", mode)}
              onDaysChange={(picked) => handleDaysChange("sessionIds", picked)}
              onChange={(ids) => setItems("sessionIds", ids)}
            />
          )}
        </Field>
      </Show>

      <Show
        when={!props.form.disableMealSelection && props.form.meals.length > 0}
      >
        <Field of={props.of} path={["mealIds"]}>
          {(field) => (
            <OptionList
              of={props.of}
              name="mealIds"
              modeName="mealMode"
              label="Comidas"
              modes={[
                { value: "NONE", label: "Sin comidas" },
                { value: "ALL", label: "Todas las comidas" },
                { value: "EACH", label: "Por comida" },
              ]}
              withTime={false}
              options={props.form.meals}
              chosen={field.input ?? []}
              days={days.mealIds}
              currencyCode={currencyCode()}
              error={field.errors?.[0]}
              edited={field.isEdited}
              onModeChange={(mode) => handleModeChange("mealIds", mode)}
              onDaysChange={(picked) => handleDaysChange("mealIds", picked)}
              onChange={(ids) => setItems("mealIds", ids)}
            />
          )}
        </Field>
      </Show>

      <Show when={mealsChosen()}>
        <Field of={props.of} path={["dietaryPreference"]}>
          {(field) => (
            <RadioGroup
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={props.of.isSubmitted}
              required
              label="Preferencia de comida"
              options={dietaryOptions}
            />
          )}
        </Field>
      </Show>

      <h3 class="title is-4 mt-5 mb-2">Resumen</h3>

      <OrderTable order={order()} totalLabel="Total estimado" summary />

      <div class="notification is-light">
        <For each={estimate().missed} keyed={(missed) => missed.discount.id}>
          {(missed) => (
            <p class="help is-warning icon-text">
              <span>{discountHint(missed(), currencyCode())}</span>
              <HintIcon hint={missed().discount.hintText} />
            </p>
          )}
        </For>
        <p class="help is-info">El total final se confirma al continuar.</p>
      </div>
    </>
  );
};
