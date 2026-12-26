import { createForm, Field, Form, getInput } from "@formisch/solid/v2";
import {
  type Component,
  createMemo,
  Errored,
  For,
  Loading,
  Show,
} from "solid-js";
import {
  Modal,
  ModalFooter,
  MoneyInput,
  MultiSelect,
  RadioGroup,
} from "~/components/global";
import { ModalPlaceholder } from "~/components/layout";
import { toOverrides } from "~/components/registration";
import { dietaryOptions, type FormFields } from "~/models";
import { errorText, Method } from "~/utils";
import { itemsSchema, selectOptions, withOrderPrices } from "./itemOptions";
import { fetchStaffForm } from "./staffForm";
import { type ActionProps, sameRegistration } from "./types";

const TITLE = "Editar sesiones y comidas";

export const EditItemsModal: Component<ActionProps> = (props) => (
  <Show when={props.open}>
    <EditItemsLoader {...props} />
  </Show>
);

const EditItemsLoader: Component<ActionProps> = (props) => {
  const staffForm = createMemo(() => fetchStaffForm(props.reg.formId, false));

  return (
    <Errored
      fallback={(err) => (
        <ModalPlaceholder
          title={TITLE}
          submitLabel="Guardar"
          lines={4}
          error={errorText(err())}
          onClose={props.onClose}
        />
      )}
    >
      <Loading
        fallback={
          <ModalPlaceholder
            title={TITLE}
            submitLabel="Guardar"
            lines={4}
            onClose={props.onClose}
          />
        }
      >
        <Show when={staffForm()}>
          {(loaded) => <ItemsForm {...props} staffForm={loaded()} />}
        </Show>
      </Loading>
    </Errored>
  );
};

const ItemsForm: Component<ActionProps & { staffForm: FormFields }> = (
  props,
) => {
  // Built for the registration as it is when the modal opens.
  const reg = createMemo(() => props.reg, { equals: sameRegistration });
  const sessions = createMemo(() =>
    withOrderPrices(
      props.staffForm.sessions,
      reg().sessions,
      reg().currencyCode,
    ),
  );
  const meals = createMemo(() =>
    withOrderPrices(props.staffForm.meals, reg().meals, reg().currencyCode),
  );
  const originalIds = createMemo(
    () =>
      new Set([...reg().sessions, ...reg().meals].map((line) => line.itemId)),
  );
  const addableOptions = createMemo(() =>
    [...sessions(), ...meals()].filter(
      (option) => !originalIds().has(option.id),
    ),
  );
  // Mirrors requireEditedItems: a registration that has no sessions may stay without them.
  const sessionsRequired = () =>
    !props.staffForm.disableSessionSelection && reg().sessions.length > 0;

  const form = createMemo(() => {
    const addableIds = addableOptions().map((option) => option.id);
    return createForm({
      schema: itemsSchema(sessionsRequired(), addableIds),
      initialInput: {
        sessionIds: reg().sessions.map((line) => line.itemId),
        mealIds: reg().meals.map((line) => line.itemId),
        dietaryPreference: reg().dietaryPreference,
        overrides: Object.fromEntries(addableIds.map((id) => [id, ""])),
      },
      validate: "change",
    });
  });

  const selectedIds = () => [
    ...(getInput(form(), { path: ["sessionIds"] }) ?? []),
    ...(getInput(form(), { path: ["mealIds"] }) ?? []),
  ];
  const hasMeals = () =>
    (getInput(form(), { path: ["mealIds"] }) ?? []).length > 0;
  const addedOptions = () =>
    addableOptions().filter((option) => selectedIds().includes(option.id));

  function submit(output: {
    sessionIds: string[];
    mealIds: string[];
    dietaryPreference: string;
    overrides: Record<string, string>;
  }) {
    // Only items added in this edit have an override field; the server refuses the rest.
    return props.onSave("/items", Method.PUT, {
      sessionIds: output.sessionIds,
      mealIds: output.mealIds,
      dietaryPreference:
        output.mealIds.length > 0 ? output.dietaryPreference : "",
      overrides: toOverrides(output.overrides, [
        ...output.sessionIds,
        ...output.mealIds,
      ]),
    });
  }

  return (
    <Form of={form()} onSubmit={submit}>
      <Modal
        open
        title={TITLE}
        onClose={props.onClose}
        loading={form().isSubmitting}
        footer={
          <ModalFooter
            submitLabel="Guardar"
            loading={form().isSubmitting}
            onCancel={props.onClose}
          />
        }
      >
        <p class="help mb-3">
          Las líneas que ya existen conservan su precio. Las nuevas usan el
          precio actual, o el que escribas.
        </p>
        <Field of={form()} path={["sessionIds"]}>
          {(field) => (
            <MultiSelect
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              required={sessionsRequired()}
              label="Sesiones"
              options={selectOptions(sessions(), props.reg.currencyCode, true)}
            />
          )}
        </Field>
        <Show when={meals().length > 0}>
          <Field of={form()} path={["mealIds"]}>
            {(field) => (
              <MultiSelect
                {...field.props}
                value={field.input}
                error={field.errors?.[0]}
                edited={field.isEdited}
                submitted={form().isSubmitted}
                label="Comidas"
                options={selectOptions(meals(), props.reg.currencyCode, false)}
              />
            )}
          </Field>
        </Show>
        <Show when={hasMeals()}>
          <Field of={form()} path={["dietaryPreference"]}>
            {(field) => (
              <RadioGroup
                {...field.props}
                value={field.input}
                error={field.errors?.[0]}
                edited={field.isEdited}
                submitted={form().isSubmitted}
                required
                label="Preferencia de comida"
                options={dietaryOptions}
              />
            )}
          </Field>
        </Show>
        <For each={addedOptions()}>
          {(option) => (
            <Field of={form()} path={["overrides", option.id]}>
              {(field) => (
                <MoneyInput
                  {...field.props}
                  value={field.input}
                  error={field.errors?.[0]}
                  edited={field.isEdited}
                  submitted={form().isSubmitted}
                  label={`Precio de ${option.name} (opcional)`}
                />
              )}
            </Field>
          )}
        </For>
      </Modal>
    </Form>
  );
};
