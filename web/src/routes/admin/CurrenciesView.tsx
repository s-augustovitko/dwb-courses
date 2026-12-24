import {
  action,
  type Component,
  createOptimisticStore,
  createSignal,
  Loading,
  onFlush,
  refresh,
  Show,
} from "solid-js";
import {
  CreateUpdateCurrencyModal,
  type CreateUpdateCurrencySchema,
  CurrencyTable,
  fetchCurrencies,
} from "~/components/currency";
import {
  ActiveConfirmModal,
  ActiveTabs,
  useActiveParam,
} from "~/components/global";
import { AdminWrapper, PageSkeleton } from "~/components/layout";
import type { Currency } from "~/models";
import { useNotifications, useSession } from "~/stores";
import { ApiError, Method, request, runAction } from "~/utils";

const AdminCurrenciesView: Component = () => {
  const { canWrite, canAdmin } = useSession();
  const notifications = useNotifications();

  const isActive = useActiveParam("active");
  const [currencies, setCurrencies] = createOptimisticStore(
    () => fetchCurrencies(isActive() ? "true" : "false"),
    [],
  );

  const [createOpen, setCreateOpen] = createSignal(false);
  const [updateCurrency, setUpdateCurrency] = createSignal<Currency | null>(
    null,
  );
  const [activeConfirm, setActiveConfirm] = createSignal<{
    target: Currency;
    active: boolean;
  } | null>(null);

  // Modals close right away, not when the request they started settles.
  function closeModal() {
    onFlush(() => {
      setCreateOpen(false);
      setUpdateCurrency(null);
    });
  }

  // POST currency upserts by code, so creating an existing code would silently
  // rename it (or a deleted one); check both tabs first.
  async function createIfNew(values: CreateUpdateCurrencySchema) {
    const [active, inactive] = await Promise.all([
      fetchCurrencies("true"),
      fetchCurrencies("false"),
    ]);
    if (inactive.some((c) => c.code === values.code)) {
      throw new ApiError(
        "DUPLICATE",
        `La moneda ${values.code} está deshabilitada, habilítala desde Deshabilitados`,
      );
    }
    if (active.some((c) => c.code === values.code)) {
      throw new ApiError("DUPLICATE", `Ya existe la moneda ${values.code}`);
    }
    return request<Currency>("currency", Method.POST, { body: values });
  }

  const createCurrency = action(function* (values: CreateUpdateCurrencySchema) {
    if (isActive()) {
      setCurrencies((list) => {
        list.push({
          ...values,
          sortOrder: list.length + 1,
          isDefault: false,
        });
      });
    }
    yield createIfNew(values);
    refresh(currencies);
  });

  const updateCurrencyByCode = action(function* (
    values: CreateUpdateCurrencySchema,
  ) {
    setCurrencies((list) => {
      const item = list.find((currency) => currency.code === values.code);
      if (item) Object.assign(item, values);
    });
    yield request<Currency>("currency", Method.POST, { body: values });
    refresh(currencies);
  });

  const reorderCurrencies = action(function* (values: Currency[]) {
    setCurrencies(() => values);
    yield request<null>("currency/order", Method.PATCH, {
      body: {
        items: values.map((item, idx) => ({ code: item.code, order: idx + 1 })),
      },
    });
    refresh(currencies);
  });

  const setDefaultCurrency = action(function* (code: string) {
    setCurrencies((list) => {
      for (const item of list) item.isDefault = item.code === code;
    });
    yield request<null>(`currency/${code}/default`, Method.PATCH);
    refresh(currencies);
  });

  const setCurrencyActive = action(function* (code: string, active: boolean) {
    setCurrencies((list) => list.filter((currency) => currency.code !== code));
    yield request<null>(`currency/${code}/active`, Method.PATCH, {
      body: {
        active,
      },
    });
    refresh(currencies);
  });

  function handleCreate(values: CreateUpdateCurrencySchema) {
    closeModal();
    return runAction({
      action: () => createCurrency(values),
      successMessage: "Moneda creada",
      notify: notifications,
    });
  }

  function handleUpdate(values: CreateUpdateCurrencySchema) {
    closeModal();
    return runAction({
      action: () => updateCurrencyByCode(values),
      successMessage: "Moneda actualizada",
      notify: notifications,
    });
  }

  function handleReorder(values: Currency[]) {
    return runAction({
      action: () => reorderCurrencies(values),
      notify: notifications,
    });
  }

  function handleSetDefault(target: Currency) {
    return runAction({
      action: () => setDefaultCurrency(target.code),
      successMessage: `${target.displayName} es ahora la moneda predeterminada`,
      notify: notifications,
    });
  }

  async function handleSetActive() {
    const confirm = activeConfirm();
    if (!confirm) {
      return;
    }
    const { target, active } = confirm;

    onFlush(() => setActiveConfirm(null));
    await runAction({
      action: () => setCurrencyActive(target.code, active),
      successMessage: `Moneda ${active ? "habilitada" : "deshabilitada"}`,
      notify: notifications,
    });
  }

  return (
    <Loading fallback={<PageSkeleton />}>
      <AdminWrapper
        title="Monedas"
        right={
          <Show when={canWrite()}>
            <button
              type="button"
              class="button is-primary"
              onClick={() => setCreateOpen(true)}
            >
              Agregar moneda
            </button>
          </Show>
        }
      >
        <ActiveTabs param="active" label="Monedas" />

        <CurrencyTable
          currencies={currencies}
          canWrite={canWrite()}
          canAdmin={canAdmin()}
          isActive={isActive()}
          onUpdate={setUpdateCurrency}
          onSetActive={(target, active) => setActiveConfirm({ target, active })}
          onReorder={handleReorder}
          onSetDefault={handleSetDefault}
        />

        <CreateUpdateCurrencyModal
          open={createOpen() || Boolean(updateCurrency())}
          currency={updateCurrency()}
          onClose={() => {
            setCreateOpen(false);
            setUpdateCurrency(null);
          }}
          onSubmit={updateCurrency() ? handleUpdate : handleCreate}
        />

        <ActiveConfirmModal
          noun="moneda"
          pending={activeConfirm()}
          name={activeConfirm()?.target.displayName ?? ""}
          disableWarning="Se quitará de todos los formularios que la usan."
          onCancel={() => setActiveConfirm(null)}
          onConfirm={handleSetActive}
        />
      </AdminWrapper>
    </Loading>
  );
};

export default AdminCurrenciesView;
