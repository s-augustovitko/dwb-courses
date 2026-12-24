import { useParams } from "@solidjs/router";
import {
  type Component,
  createMemo,
  createOptimisticStore,
  Errored,
  For,
  Loading,
  refresh,
  Show,
} from "solid-js";
import {
  fetchDatedItems,
  MealsSection,
  mealConfig,
  SessionsSection,
  sessionConfig,
} from "~/components/dated-items";
import { DiscountsSection } from "~/components/discounts";
import { FormDetailsSection } from "~/components/forms";
import { useActiveParam } from "~/components/global";
import { AdminWrapper, PageSkeleton } from "~/components/layout";
import type { Discount, Form, PricedItem } from "~/models";
import { isApiError, Method, request } from "~/utils";

const FORMS_PATH = "/admin/forms";

const AdminFormsEditView: Component = () => (
  <Errored
    fallback={(err) => {
      // Anything else is for the page's own error screen.
      if (!isApiError(err(), "NOT_FOUND")) throw err();
      return (
        <AdminWrapper title="Formulario" previous={FORMS_PATH}>
          <p>No se encontró el formulario.</p>
        </AdminWrapper>
      );
    }}
  >
    <FormContent />
  </Errored>
);

const FormContent: Component = () => {
  const params = useParams<{ id: string }>();

  const sessionsActive = useActiveParam(sessionConfig.activeParam);
  const mealsActive = useActiveParam(mealConfig.activeParam);
  const discountsActive = useActiveParam("discountsActive");

  const [form, setForm] = createOptimisticStore(() =>
    request<Form>(`form/${params.id}`, Method.GET),
  );
  const [sessions, setSessions] = createOptimisticStore(
    () => fetchDatedItems(sessionConfig, params.id, sessionsActive()),
    [],
  );
  const [meals, setMeals] = createOptimisticStore(
    () => fetchDatedItems(mealConfig, params.id, mealsActive()),
    [],
  );
  const [discounts, setDiscounts] = createOptimisticStore(
    () =>
      request<Discount[]>(`form/${params.id}/discount`, Method.GET, {
        query: {
          active: String(discountsActive()),
        },
      }),
    [],
  );

  const missingPriceWarnings = createMemo(() => {
    const warnings: string[] = [];

    const addMissingPriceWarnings = (
      label: string,
      items: (PricedItem & { isActive: boolean })[],
    ) => {
      for (const item of items.filter((current) => current.isActive)) {
        const missing = form.currencies.filter(
          (c) => !item.prices.some((p) => p.currencyCode === c.code),
        );
        if (missing.length > 0) {
          warnings.push(
            `${label} "${item.name}": falta precio en ${missing.map((c) => c.displayName).join(", ")}`,
          );
        }
      }
    };

    addMissingPriceWarnings("Sesión", sessions);
    addMissingPriceWarnings("Comida", meals);
    addMissingPriceWarnings("Descuento", discounts);

    return warnings;
  });

  return (
    <Loading fallback={<PageSkeleton />}>
      <AdminWrapper previous={FORMS_PATH} title={form.title}>
        <Show when={missingPriceWarnings().length > 0}>
          <div class="message is-warning">
            <div class="message-header">
              <p>Algunos elementos no tienen precio en todas las monedas:</p>
            </div>

            <div class="message-body">
              <ul>
                <For each={missingPriceWarnings()}>
                  {(warning) => <li>{warning}</li>}
                </For>
              </ul>
            </div>
          </div>
        </Show>

        <FormDetailsSection
          formId={params.id}
          form={form}
          setForm={setForm}
          onRefresh={() => refresh(form)}
        />

        <SessionsSection
          formId={params.id}
          isActive={sessionsActive()}
          currencies={form.currencies}
          items={sessions}
          setItems={setSessions}
          onRefresh={() => refresh(sessions)}
        />

        <MealsSection
          formId={params.id}
          isActive={mealsActive()}
          currencies={form.currencies}
          items={meals}
          setItems={setMeals}
          onRefresh={() => refresh(meals)}
        />

        <DiscountsSection
          formId={params.id}
          isActive={discountsActive()}
          currencies={form.currencies}
          discounts={discounts}
          setDiscounts={setDiscounts}
          onRefresh={() => refresh(discounts)}
        />
      </AdminWrapper>
    </Loading>
  );
};

export default AdminFormsEditView;
