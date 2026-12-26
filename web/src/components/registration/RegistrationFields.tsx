import {
  createForm,
  Field,
  Form,
  type FormSchema,
  type FormStore,
  getDeepErrorEntries,
  getInput,
  handleSubmit,
  isEdited,
} from "@formisch/solid/v2";
import { type Component, createMemo, createSignal, For, Show } from "solid-js";
import { Accordion, BusyButton, MoneyInput, Switch } from "~/components/global";
import { focusMain } from "~/components/layout";
import type {
  Audience,
  PublicCountry,
  PublicForm,
  PublicOption,
} from "~/models";
import { PRIVACY_POLICY_URL } from "~/utils";
import { currenciesFor } from "./audience";
import { PersonFields } from "./PersonFields";
import { buildRegistrationPayload, toOverrides } from "./payload";
import { chosenItems, toSwitchOption } from "./pricing";
import { RegistrationReview } from "./RegistrationReview";
import { SelectionFields } from "./SelectionFields";
import { emptyPerson, emptySelection } from "./types";
import {
  consentSchema,
  type Person,
  personSchema,
  type Selection,
  selectionSchema,
} from "./validation";

type Props = {
  form: PublicForm;
  countries: PublicCountry[];
  audience: Audience;
  submitLabel: string;
  /** Staff only: lets the user type a price for each selected session and meal. */
  showOverrides?: boolean;
  requirePrivacyConsent?: boolean;
  /** Set when the person fills in their own data. */
  autofill?: boolean;
  onSubmit: (payload: Record<string, unknown>) => Promise<void>;
  onReviewChange?: (reviewing: boolean) => void;
};

type Review = { person: Person; selection: Selection };

// A field's error is visible once it was edited or its form submitted, as in the shared inputs;
// form-level errors (empty path) have no input, so only a submit shows them.
function hasShownError(form: FormStore<FormSchema>) {
  return getDeepErrorEntries(form).some(
    ({ path }) =>
      form.isSubmitted || (path.length !== 0 && isEdited(form, { path })),
  );
}

export const RegistrationFields: Component<Props> = (props) => {
  const currencies = () => currenciesFor(props.form, props.audience);

  // Built from the form's catalog, so a different form gets new, empty forms.
  const personForm = createMemo(() =>
    createForm({
      schema: personSchema(props.form),
      initialInput: emptyPerson(),
      validate: "change",
    }),
  );
  const selectionForm = createMemo(() =>
    createForm({
      schema: selectionSchema(props.form),
      initialInput: emptySelection(currencies()[0]?.code ?? ""),
      validate: "change",
    }),
  );
  const consentForm = createMemo(() =>
    createForm({
      schema: consentSchema(Boolean(props.requirePrivacyConsent)),
      initialInput: { privacyAccepted: false },
      validate: "change",
    }),
  );

  const [review, setReview] = createSignal<Review | null>(null);

  const selectedItems = () =>
    chosenItems(props.form, {
      currencyCode: getInput(selectionForm(), { path: ["currencyCode"] }) ?? "",
      sessionIds: getInput(selectionForm(), { path: ["sessionIds"] }) ?? [],
      mealIds: getInput(selectionForm(), { path: ["mealIds"] }) ?? [],
    });

  const itemLabel = (item: PublicOption) =>
    toSwitchOption(
      item,
      getInput(selectionForm(), { path: ["currencyCode"] }) ?? "",
      props.form.sessions.includes(item),
    ).label;

  const invalid = () =>
    hasShownError(personForm()) || hasShownError(selectionForm());

  async function handleReview(event: SubmitEvent) {
    event.preventDefault();

    let person: Person | undefined;
    let selection: Selection | undefined;
    // Person last: each submit focuses its first invalid field, so the topmost one wins.
    await handleSubmit(selectionForm(), (output) => {
      selection = output;
    })();
    await handleSubmit(personForm(), (output) => {
      person = output;
    })();
    if (!person || !selection) return;

    setReview({ person, selection });
    props.onReviewChange?.(true);
    focusMain();
    window.scrollTo({ top: 0 });
  }

  function handleEdit() {
    setReview(null);
    props.onReviewChange?.(false);
    focusMain();
    window.scrollTo({ top: 0 });
  }

  async function handleConfirm({ person, selection }: Review) {
    const payload = buildRegistrationPayload(
      props.form,
      props.audience,
      person,
      selection,
    );
    const selectedIds = chosenItems(props.form, selection).map(
      (item) => item.id,
    );
    await props.onSubmit(
      props.showOverrides
        ? {
            ...payload,
            overrides: toOverrides(selection.overrides, selectedIds),
          }
        : payload,
    );
  }

  return (
    <>
      {/* Hidden, not unmounted, so the fields keep their values and selection modes. */}
      <form onSubmit={handleReview} novalidate hidden={review() !== null}>
        <PersonFields
          of={personForm()}
          form={props.form}
          countries={props.countries}
          autofill={props.autofill}
        />

        <h2 class="title is-4 mt-5">Tu selección</h2>
        <SelectionFields
          of={selectionForm()}
          form={props.form}
          currencies={currencies()}
        />

        <Show when={props.showOverrides && selectedItems().length > 0}>
          <Accordion title="Editar precio por sesión">
            <p class="help mb-2">Déjalo vacío para usar el precio actual.</p>
            <For each={selectedItems()}>
              {(item) => (
                <Field of={selectionForm()} path={["overrides", item.id]}>
                  {(field) => (
                    <MoneyInput
                      {...field.props}
                      value={field.input}
                      error={field.errors?.[0]}
                      edited={field.isEdited}
                      submitted={selectionForm().isSubmitted}
                      label={itemLabel(item)}
                    />
                  )}
                </Field>
              )}
            </For>
          </Accordion>
        </Show>

        <Show when={!props.form.disableDonation}>
          <Field of={selectionForm()} path={["donationText"]}>
            {(field) => (
              <MoneyInput
                {...field.props}
                value={field.input}
                error={field.errors?.[0]}
                edited={field.isEdited}
                submitted={selectionForm().isSubmitted}
                label="Donación (opcional)"
              />
            )}
          </Field>
        </Show>

        <div role="status">
          <Show when={invalid()}>
            <p class="help is-danger mt-4">
              Revisa los campos marcados en rojo.
            </p>
          </Show>
        </div>

        <button type="submit" class="button is-primary mt-4">
          Revisar inscripción
        </button>
      </form>

      <Show when={review()}>
        {(current) => (
          <>
            <RegistrationReview
              form={props.form}
              person={current().person}
              selection={current().selection}
            />
            <Form of={consentForm()} onSubmit={() => handleConfirm(current())}>
              <Show when={props.requirePrivacyConsent}>
                <Field of={consentForm()} path={["privacyAccepted"]}>
                  {(field) => (
                    <Switch
                      {...field.props}
                      checked={field.input}
                      error={field.errors?.[0]}
                      edited={field.isEdited}
                      submitted={consentForm().isSubmitted}
                      required
                      label={
                        <>
                          Acepto la{" "}
                          <a
                            href={PRIVACY_POLICY_URL}
                            target="_blank"
                            rel="noopener noreferrer"
                          >
                            política de privacidad
                          </a>
                        </>
                      }
                    />
                  )}
                </Field>
              </Show>
              <div class="buttons">
                <BusyButton
                  type="submit"
                  class={[
                    "button is-primary",
                    { "is-loading": consentForm().isSubmitting },
                  ]}
                  busy={consentForm().isSubmitting}
                >
                  {props.submitLabel}
                </BusyButton>
                <BusyButton
                  type="button"
                  class="button"
                  busy={consentForm().isSubmitting}
                  onClick={handleEdit}
                >
                  Editar
                </BusyButton>
              </div>
            </Form>
          </>
        )}
      </Show>
    </>
  );
};
