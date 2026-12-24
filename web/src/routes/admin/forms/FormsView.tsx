import { useNavigate } from "@solidjs/router";
import {
  action,
  type Component,
  createMemo,
  createOptimisticStore,
  createSignal,
  Loading,
  onFlush,
  refresh,
  Show,
} from "solid-js";
import { fetchCurrencies } from "~/components/currency";
import {
  type CreateFormSchema,
  CreateUpdateFormModal,
  FormTable,
} from "~/components/forms";
import {
  ActiveConfirmModal,
  ActiveTabs,
  Input,
  Pagination,
  useActiveParam,
} from "~/components/global";
import { AdminWrapper, PageSkeleton } from "~/components/layout";
import type { Form, FormListItem } from "~/models";
import { useNotifications, useSession } from "~/stores";
import {
  createLocalTable,
  emptyListText,
  Method,
  request,
  runAction,
} from "~/utils";

const AdminFormsView: Component = () => {
  const { canWrite } = useSession();
  const notifications = useNotifications();
  const navigate = useNavigate();

  const isEnabled = useActiveParam("enabled");
  const [forms, setForms] = createOptimisticStore(
    () =>
      request<FormListItem[]>("form", Method.GET, {
        query: {
          enabled: String(isEnabled()),
        },
      }),
    [],
  );
  const table = createLocalTable(() => forms, ["title"]);

  const currencies = createMemo(() => fetchCurrencies("true"));
  const currencyOptions = createMemo(() =>
    currencies().map((currency) => ({
      value: currency.code,
      label: currency.displayName,
    })),
  );

  const [createOpen, setCreateOpen] = createSignal(false);
  const [enabledFormConfirm, setEnabledFormConfirm] = createSignal<{
    target: FormListItem;
    active: boolean;
  } | null>(null);

  const setFormEnabled = action(function* (id: string, enabled: boolean) {
    setForms((list) => list.filter((form) => form.id !== id));
    yield request<null>(`form/${id}/enabled`, Method.PATCH, {
      body: {
        enabled,
      },
    });
    refresh(forms);
  });

  // The new form's page needs its id, so creating waits for the API instead of being optimistic.
  const createForm = action(function* (values: CreateFormSchema) {
    const created: Form = yield request<Form>("form", Method.POST, {
      body: values,
    });
    return created;
  });

  function handleCreateForm(values: CreateFormSchema) {
    return runAction({
      action: () => createForm(values),
      onSuccess: (created) => navigate(`/admin/forms/${created.id}`),
      successMessage: "Formulario creado",
      notify: notifications,
    });
  }

  async function handleSetEnabled() {
    const confirm = enabledFormConfirm();
    if (!confirm) {
      return;
    }
    const { target, active } = confirm;

    onFlush(() => setEnabledFormConfirm(null));
    await runAction({
      action: () => setFormEnabled(target.id, active),
      successMessage: `Formulario ${active ? "habilitado" : "deshabilitado"}`,
      notify: notifications,
    });
  }

  return (
    <Loading fallback={<PageSkeleton />}>
      <AdminWrapper
        title="Formularios"
        left={
          <Input
            name="search"
            label="Buscar"
            type="text"
            value={table.search()}
            onInput={(e) => table.setSearch(e.currentTarget.value)}
          />
        }
        right={
          <Show when={canWrite()}>
            <button
              type="button"
              class="button is-primary"
              onClick={() => setCreateOpen(true)}
            >
              Crear formulario
            </button>
          </Show>
        }
      >
        <ActiveTabs param="enabled" label="Formularios" />

        <FormTable
          forms={table.paged()}
          canWrite={canWrite()}
          emptyText={emptyListText(
            table.search(),
            `No hay formularios ${isEnabled() ? "habilitados" : "deshabilitados"}`,
          )}
          sortKey={table.sortKey()}
          sortDir={table.sortDir()}
          onSort={table.sortBy}
          onSetEnabled={(target, active) =>
            setEnabledFormConfirm({ target, active })
          }
        />

        <Pagination
          page={table.page()}
          totalPages={table.totalPages()}
          onPageChange={table.setPage}
        />

        <CreateUpdateFormModal
          open={createOpen()}
          form={null}
          currencyOptions={currencyOptions()}
          onClose={() => setCreateOpen(false)}
          onSubmit={handleCreateForm}
        />

        <ActiveConfirmModal
          noun="formulario"
          pending={enabledFormConfirm()}
          name={enabledFormConfirm()?.target.title ?? ""}
          onCancel={() => setEnabledFormConfirm(null)}
          onConfirm={handleSetEnabled}
        />
      </AdminWrapper>
    </Loading>
  );
};

export default AdminFormsView;
