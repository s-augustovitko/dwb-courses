import {
  action,
  type Component,
  createMemo,
  createSignal,
  Errored,
  onFlush,
  Show,
  type StoreSetter,
} from "solid-js";
import { fetchCurrencies } from "~/components/currency";
import {
  Accordion,
  ActiveConfirmModal,
  ConfirmModal,
} from "~/components/global";
import type { CurrencyRef, Form } from "~/models";
import { useNotifications, useSession } from "~/stores";
import { Method, request, runAction } from "~/utils";
import { AddCurrencyModal } from "./AddCurrencyModal";
import {
  CreateUpdateFormModal,
  type UpdateFormSchema,
} from "./CreateUpdateFormModal";
import { FormCurrenciesTable } from "./FormCurrenciesTable";
import { FormSummary } from "./FormSummary";

type Props = {
  formId: string;
  form: Form;
  setForm: StoreSetter<Form>;
  onRefresh: () => void;
};

export const FormDetailsSection: Component<Props> = (props) => {
  const notifications = useNotifications();
  const { canWrite, canAdmin } = useSession();

  const [updateFormOpen, setUpdateFormOpen] = createSignal(false);
  const [addCurrencyOpen, setAddCurrencyOpen] = createSignal(false);
  const [removeCurrencyConfirm, setRemoveCurrencyConfirm] =
    createSignal<CurrencyRef | null>(null);
  const [enabledConfirm, setEnabledConfirm] = createSignal<{
    active: boolean;
  } | null>(null);

  // The active currencies the form does not have yet. A failed load leaves the button
  // enabled and shows its error in the modal, the reader under its own boundary.
  const activeCurrencies = createMemo(() => fetchCurrencies("true"));
  const availableCurrencies = createMemo(() =>
    activeCurrencies().filter(
      (currency) =>
        !props.form.currencies.some((c) => c.code === currency.code),
    ),
  );

  const updateForm = action(function* (values: UpdateFormSchema) {
    props.setForm((form) => {
      Object.assign(form, values);
    });
    yield request<null>(`form/${props.formId}`, Method.PUT, { body: values });
    props.onRefresh();
  });

  const setFormEnabled = action(function* (enabled: boolean) {
    props.setForm((form) => {
      form.isEnabled = enabled;
    });
    yield request<null>(`form/${props.formId}/enabled`, Method.PATCH, {
      body: {
        enabled,
      },
    });
    props.onRefresh();
  });

  const addCurrency = action(function* (currency: CurrencyRef) {
    props.setForm((form) => {
      form.currencies.push(currency);
    });
    yield request<null>(
      `form/${props.formId}/currencies/${currency.code}`,
      Method.PUT,
    );
    props.onRefresh();
  });

  const removeCurrency = action(function* (code: string) {
    props.setForm((form) => {
      form.currencies = form.currencies.filter((c) => c.code !== code);
    });
    yield request<null>(
      `form/${props.formId}/currencies/${code}`,
      Method.DELETE,
    );
    props.onRefresh();
  });

  function handleUpdateForm(values: UpdateFormSchema) {
    onFlush(() => setUpdateFormOpen(false));
    return runAction({
      action: () => updateForm(values),
      successMessage: "Formulario actualizado",
      notify: notifications,
    });
  }

  async function handleSetEnabled() {
    const confirm = enabledConfirm();
    if (!confirm) {
      return;
    }
    const { active } = confirm;

    onFlush(() => setEnabledConfirm(null));
    await runAction({
      action: () => setFormEnabled(active),
      successMessage: `Formulario ${active ? "habilitado" : "deshabilitado"}`,
      notify: notifications,
    });
  }

  function handleAddCurrency(currency: CurrencyRef) {
    onFlush(() => setAddCurrencyOpen(false));
    return runAction({
      action: () => addCurrency(currency),
      successMessage: "Moneda agregada",
      notify: notifications,
    });
  }

  async function handleRemoveCurrency() {
    const target = removeCurrencyConfirm();
    if (!target) {
      return;
    }

    onFlush(() => setRemoveCurrencyConfirm(null));
    await runAction({
      action: () => removeCurrency(target.code),
      successMessage: "Moneda quitada",
      notify: notifications,
    });
  }

  const addCurrencyButton = (disabled: boolean) => (
    <button
      type="button"
      class="button is-primary"
      disabled={disabled}
      onClick={() => setAddCurrencyOpen(true)}
    >
      Agregar moneda
    </button>
  );

  return (
    <>
      <Accordion title="Datos del formulario" initialOpen>
        <FormSummary
          form={props.form}
          canWrite={canWrite()}
          onSetEnabled={(active) => setEnabledConfirm({ active })}
          onEdit={() => setUpdateFormOpen(true)}
        />

        <div class="level">
          <div class="level-left">
            <h2 class="subtitle">Monedas</h2>
          </div>

          <Show when={canAdmin()}>
            <div class="level-right">
              <div class="buttons">
                <Errored fallback={addCurrencyButton(false)}>
                  {addCurrencyButton(availableCurrencies().length === 0)}
                </Errored>
              </div>
            </div>
          </Show>
        </div>

        <FormCurrenciesTable
          currencies={props.form.currencies}
          canAdmin={canAdmin()}
          onRemove={setRemoveCurrencyConfirm}
        />
      </Accordion>

      <CreateUpdateFormModal
        open={updateFormOpen()}
        form={props.form}
        currencyOptions={[]}
        onClose={() => setUpdateFormOpen(false)}
        onSubmit={handleUpdateForm}
      />

      <AddCurrencyModal
        open={addCurrencyOpen()}
        currencies={availableCurrencies()}
        onClose={() => setAddCurrencyOpen(false)}
        onSubmit={handleAddCurrency}
      />

      <ConfirmModal
        open={Boolean(removeCurrencyConfirm())}
        title="Quitar moneda"
        message={`¿Seguro que deseas quitar ${removeCurrencyConfirm()?.displayName ?? ""}? Sus precios se conservan y volverán si la agregas de nuevo, salvo en las sesiones, comidas y descuentos que edites mientras tanto.`}
        confirmLabel="Quitar"
        danger
        onCancel={() => setRemoveCurrencyConfirm(null)}
        onConfirm={handleRemoveCurrency}
      />

      <ActiveConfirmModal
        noun="formulario"
        pending={enabledConfirm()}
        name={props.form.title}
        onCancel={() => setEnabledConfirm(null)}
        onConfirm={handleSetEnabled}
      />
    </>
  );
};
