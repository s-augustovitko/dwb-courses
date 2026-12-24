import {
  action,
  type Component,
  createSignal,
  onFlush,
  Show,
  type StoreSetter,
} from "solid-js";
import { Accordion, ActiveConfirmModal, ActiveTabs } from "~/components/global";
import type { CurrencyRef, Discount } from "~/models";
import { useNotifications, useSession } from "~/stores";
import { Method, request, runAction, toPrices } from "~/utils";
import { CreateUpdateDiscountModal } from "./CreateUpdateDiscountModal";
import { DiscountTable } from "./DiscountTable";
import type { CreateUpdateDiscountSchema } from "./discountSchema";

type Props = {
  formId: string;
  /** The `discountsActive` tab, read by the page. */
  isActive: boolean;
  currencies: CurrencyRef[];

  /** The page loads the discounts, so it can check their prices. */
  discounts: Discount[];
  setDiscounts: StoreSetter<Discount[]>;
  onRefresh: () => void;
};

export const DiscountsSection: Component<Props> = (props) => {
  const notifications = useNotifications();
  const { canWrite } = useSession();

  const basePath = () => `form/${props.formId}/discount`;

  const toDiscountPayload = (values: CreateUpdateDiscountSchema) => ({
    discountType: values.discountType,
    name: values.name,
    hintText: values.hintText,
    cutoffDate:
      values.discountType === "EARLY_BIRD" ? values.cutoffDate : undefined,
    prices: toPrices(values.prices, props.currencies),
  });

  const [createOpen, setCreateOpen] = createSignal(false);
  const [updateDiscount, setUpdateDiscount] = createSignal<Discount | null>(
    null,
  );
  const [activeConfirm, setActiveConfirm] = createSignal<{
    target: Discount;
    active: boolean;
  } | null>(null);

  // Modals close right away, not when the request they started settles.
  function closeModal() {
    onFlush(() => {
      setCreateOpen(false);
      setUpdateDiscount(null);
    });
  }

  const createDiscount = action(function* (
    payload: ReturnType<typeof toDiscountPayload>,
  ) {
    props.setDiscounts((list) => {
      list.push({
        ...payload,
        id: crypto.randomUUID(),
        sortOrder: list.length + 1,
        isActive: true,
      });
    });
    yield request<Discount>(basePath(), Method.POST, { body: payload });
    props.onRefresh();
  });

  const updateDiscountById = action(function* (
    id: string,
    payload: ReturnType<typeof toDiscountPayload>,
  ) {
    props.setDiscounts((list) => {
      const discount = list.find((item) => item.id === id);
      if (discount) Object.assign(discount, payload);
    });
    yield request<null>(`${basePath()}/${id}`, Method.PUT, { body: payload });
    props.onRefresh();
  });

  const reorderDiscounts = action(function* (values: Discount[]) {
    props.setDiscounts(() => values);
    yield request<null>(`${basePath()}/order`, Method.PATCH, {
      body: {
        items: values.map((item, idx) => ({ id: item.id, order: idx + 1 })),
      },
    });
    props.onRefresh();
  });

  const setDiscountActive = action(function* (id: string, active: boolean) {
    props.setDiscounts((list) => list.filter((discount) => discount.id !== id));
    yield request<null>(`${basePath()}/${id}/active`, Method.PATCH, {
      body: {
        active,
      },
    });
    props.onRefresh();
  });

  function handleCreate(values: CreateUpdateDiscountSchema) {
    closeModal();
    return runAction({
      action: () => createDiscount(toDiscountPayload(values)),
      successMessage: "Descuento creado",
      notify: notifications,
    });
  }

  function handleUpdate(values: CreateUpdateDiscountSchema) {
    const target = updateDiscount();
    if (!target) {
      return;
    }

    closeModal();
    return runAction({
      action: () => updateDiscountById(target.id, toDiscountPayload(values)),
      successMessage: "Descuento actualizado",
      notify: notifications,
    });
  }

  function handleReorder(values: Discount[]) {
    return runAction({
      action: () => reorderDiscounts(values),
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
      action: () => setDiscountActive(target.id, active),
      successMessage: `Descuento ${active ? "habilitado" : "deshabilitado"}`,
      notify: notifications,
    });
  }

  return (
    <Accordion title="Descuentos">
      <div class="level">
        <div class="level-left">
          <ActiveTabs param="discountsActive" label="Descuentos" />
        </div>

        <div class="level-right">
          <Show when={canWrite() && props.isActive}>
            <button
              type="button"
              class="button is-primary"
              onClick={() => setCreateOpen(true)}
            >
              Agregar descuento
            </button>
          </Show>
        </div>
      </div>

      <DiscountTable
        discounts={props.discounts}
        currencies={props.currencies}
        canWrite={canWrite()}
        isActive={props.isActive}
        onReorder={handleReorder}
        onUpdate={setUpdateDiscount}
        onSetActive={(target, active) => setActiveConfirm({ target, active })}
      />

      <CreateUpdateDiscountModal
        open={createOpen() || Boolean(updateDiscount())}
        discount={updateDiscount()}
        currencies={props.currencies}
        onClose={() => {
          setCreateOpen(false);
          setUpdateDiscount(null);
        }}
        onSubmit={updateDiscount() ? handleUpdate : handleCreate}
      />

      <ActiveConfirmModal
        noun="descuento"
        pending={activeConfirm()}
        name={activeConfirm()?.target.name ?? ""}
        onCancel={() => setActiveConfirm(null)}
        onConfirm={handleSetActive}
      />
    </Accordion>
  );
};
