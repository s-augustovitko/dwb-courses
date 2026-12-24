import {
  action,
  type Component,
  createSignal,
  onFlush,
  Show,
  type StoreSetter,
} from "solid-js";
import { Accordion, ActiveConfirmModal, ActiveTabs } from "~/components/global";
import type { CurrencyRef } from "~/models";
import { useNotifications, useSession } from "~/stores";
import { Method, request, runAction, toPrices } from "~/utils";
import { capitalize, type DatedItem, type DatedItemConfig } from "./config";
import { DatedItemModal, type DatedItemSchema } from "./DatedItemModal";
import { DatedItemTable } from "./DatedItemTable";

type Props = {
  config: DatedItemConfig;
  formId: string;
  /** The section's tab, read from its `activeParam` by the page. */
  isActive: boolean;
  currencies: CurrencyRef[];

  /** The page loads the items (see fetchDatedItems), so it can check their prices. */
  items: DatedItem[];
  setItems: StoreSetter<DatedItem[]>;
  onRefresh: () => void;
};

export const DatedItemsSection: Component<Props> = (props) => {
  const notifications = useNotifications();
  const { canWrite } = useSession();

  const basePath = () => `form/${props.formId}/${props.config.path}`;
  const noun = () => capitalize(props.config.singular);
  const toPayload = (values: DatedItemSchema) => ({
    name: values.name,
    hintText: values.hintText,
    [props.config.dateKey]: values.date,
    prices: toPrices(values.prices, props.currencies),
  });

  const [createOpen, setCreateOpen] = createSignal(false);
  const [updateItem, setUpdateItem] = createSignal<DatedItem | null>(null);
  const [activeConfirm, setActiveConfirm] = createSignal<{
    target: DatedItem;
    active: boolean;
  } | null>(null);

  // Modals close right away, not when the request they started settles.
  function closeModal() {
    onFlush(() => {
      setCreateOpen(false);
      setUpdateItem(null);
    });
  }

  const createItem = action(function* (values: DatedItemSchema) {
    const prices = toPrices(values.prices, props.currencies);
    props.setItems((list) => {
      list.push({
        ...values,
        id: crypto.randomUUID(),
        sortOrder: list.length + 1,
        isActive: true,
        prices,
      });
    });
    yield request<null>(basePath(), Method.POST, { body: toPayload(values) });
    props.onRefresh();
  });

  const updateItemById = action(function* (
    id: string,
    values: DatedItemSchema,
  ) {
    const prices = toPrices(values.prices, props.currencies);
    props.setItems((list) => {
      const item = list.find((current) => current.id === id);
      if (item) Object.assign(item, values, { prices });
    });
    yield request<null>(`${basePath()}/${id}`, Method.PUT, {
      body: toPayload(values),
    });
    props.onRefresh();
  });

  const reorderItems = action(function* (values: DatedItem[]) {
    props.setItems(() => values);
    yield request<null>(`${basePath()}/order`, Method.PATCH, {
      body: {
        items: values.map((item, idx) => ({ id: item.id, order: idx + 1 })),
      },
    });
    props.onRefresh();
  });

  const setItemActive = action(function* (id: string, active: boolean) {
    props.setItems((list) => list.filter((item) => item.id !== id));
    yield request<null>(`${basePath()}/${id}/active`, Method.PATCH, {
      body: {
        active,
      },
    });
    props.onRefresh();
  });

  function handleCreate(values: DatedItemSchema) {
    closeModal();
    return runAction({
      action: () => createItem(values),
      successMessage: `${noun()} creada`,
      notify: notifications,
    });
  }

  function handleUpdate(values: DatedItemSchema) {
    const target = updateItem();
    if (!target) {
      return;
    }

    closeModal();
    return runAction({
      action: () => updateItemById(target.id, values),
      successMessage: `${noun()} actualizada`,
      notify: notifications,
    });
  }

  function handleReorder(values: DatedItem[]) {
    return runAction({
      action: () => reorderItems(values),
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
      action: () => setItemActive(target.id, active),
      successMessage: `${noun()} ${active ? "habilitada" : "deshabilitada"}`,
      notify: notifications,
    });
  }

  return (
    <Accordion title={props.config.title}>
      <div class="level">
        <div class="level-left">
          <ActiveTabs
            param={props.config.activeParam}
            label={props.config.title}
          />
        </div>

        <div class="level-right">
          <Show when={canWrite() && props.isActive}>
            <button
              type="button"
              class="button is-primary"
              onClick={() => setCreateOpen(true)}
            >
              Agregar {props.config.singular}
            </button>
          </Show>
        </div>
      </div>

      <DatedItemTable
        config={props.config}
        items={props.items}
        currencies={props.currencies}
        canWrite={canWrite()}
        isActive={props.isActive}
        onReorder={handleReorder}
        onUpdate={setUpdateItem}
        onSetActive={(target, active) => setActiveConfirm({ target, active })}
      />

      <DatedItemModal
        config={props.config}
        open={createOpen() || Boolean(updateItem())}
        item={updateItem()}
        currencies={props.currencies}
        onClose={() => {
          setCreateOpen(false);
          setUpdateItem(null);
        }}
        onSubmit={updateItem() ? handleUpdate : handleCreate}
      />

      <ActiveConfirmModal
        noun={props.config.singular}
        pending={activeConfirm()}
        name={activeConfirm()?.target.name ?? ""}
        onCancel={() => setActiveConfirm(null)}
        onConfirm={handleSetActive}
      />
    </Accordion>
  );
};
