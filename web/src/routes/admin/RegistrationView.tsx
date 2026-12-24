import { useParams } from "@solidjs/router";
import {
  action,
  type Component,
  createMemo,
  createOptimistic,
  createSignal,
  onFlush,
  refresh,
  Show,
} from "solid-js";
import { ConfirmModal } from "~/components/global";
import { AdminWrapper } from "~/components/layout";
import { OrderTable } from "~/components/registration";
import {
  CancelModal,
  canEditRegistration,
  DiscountModal,
  DonationModal,
  EditItemsModal,
  EditPersonModal,
  fetchRegistration,
  type ModalName,
  PaymentDetailsModal,
  PaymentModal,
  PaymentsTable,
  PersonDetails,
  RefundModal,
  RegistrationSummary,
  registrationPath,
} from "~/components/registration-admin";
import type { CartLine, StaffPayment, StaffRegistration } from "~/models";
import { useNotifications, useSession } from "~/stores";
import { Method, request, runAction } from "~/utils";

const AdminRegistrationView: Component = () => {
  const params = useParams<{ id: string }>();
  const { canWrite, canAdmin } = useSession();
  const notifications = useNotifications();

  const registration = createMemo(() => fetchRegistration(params.id));

  const [modal, setModal] = createSignal<ModalName | null>(null);
  const [discountToRemove, setDiscountToRemove] = createSignal<CartLine | null>(
    null,
  );
  const [paymentToView, setPaymentToView] = createSignal<StaffPayment | null>(
    null,
  );

  // The server answers with the new totals, so the page shows them after re-fetching instead of
  // guessing them; the modal closes together with the new data.
  const changeRegistration = action(function* (
    orderId: string,
    suffix: string,
    method: Method,
    body?: Record<string, unknown>,
  ) {
    yield request<StaffRegistration>(
      registrationPath(orderId, suffix),
      method,
      { body },
    );
    refresh(registration);
    setModal(null);
  });

  // The row disappears at once and comes back if the removal fails; totals wait for the re-fetch.
  const [removingDiscountId, setRemovingDiscountId] = createOptimistic<
    string | null
  >(null);
  const removeDiscount = action(function* (orderId: string, lineId: string) {
    setRemovingDiscountId(lineId);
    yield request<StaffRegistration>(
      registrationPath(orderId, `/discounts/${encodeURIComponent(lineId)}`),
      Method.DELETE,
    );
    refresh(registration);
  });

  // A 409 means the page is stale: close everything and load it again.
  function handleConflict() {
    setModal(null);
    setDiscountToRemove(null);
    refresh(registration);
  }

  function handleSave(
    orderId: string,
    suffix: string,
    method: Method,
    body?: Record<string, unknown>,
  ) {
    return runAction({
      action: () => changeRegistration(orderId, suffix, method, body),
      notify: notifications,
      onConflict: handleConflict,
    });
  }

  async function handleRemoveDiscount(orderId: string) {
    const line = discountToRemove();
    if (!line) {
      return;
    }

    onFlush(() => setDiscountToRemove(null));
    await runAction({
      action: () => removeDiscount(orderId, line.lineId),
      notify: notifications,
      onConflict: handleConflict,
    });
  }

  return (
    <AdminWrapper title="Inscripción" previous="/admin/registrations">
      <Show
        when={registration()}
        fallback={<p>No se encontró la inscripción.</p>}
      >
        {(reg) => {
          const modalProps = () => ({
            reg: reg(),
            onClose: () => setModal(null),
            onSave: (
              suffix: string,
              method: Method,
              body?: Record<string, unknown>,
            ) => handleSave(reg().orderId, suffix, method, body),
          });

          return (
            <>
              <RegistrationSummary
                reg={reg()}
                canWrite={canWrite()}
                canAdmin={canAdmin()}
                onOpen={setModal}
                onRefresh={() => refresh(registration)}
              />

              {/* mb-3: Bulma pulls up a last .columns; keep the gap above the footer. */}
              <div class="columns mb-3">
                <div class="column">
                  <div class="box">
                    <h3 class="title is-5">Datos</h3>
                    <PersonDetails reg={reg()} />
                  </div>
                </div>
                <div class="column">
                  <div class="box">
                    <h3 class="title is-5">Resumen</h3>
                    <OrderTable
                      order={{
                        ...reg(),
                        discounts: reg().discounts.filter(
                          (line) => line.lineId !== removingDiscountId(),
                        ),
                      }}
                      onRemoveDiscount={
                        canWrite() && canEditRegistration(reg())
                          ? setDiscountToRemove
                          : undefined
                      }
                    />
                  </div>
                  <div class="box">
                    <h3 class="title is-5">Pagos</h3>
                    <PaymentsTable
                      payments={reg().payments}
                      currency={reg().currencyCode}
                      onViewDetails={setPaymentToView}
                    />
                  </div>
                </div>
              </div>

              <EditPersonModal {...modalProps()} open={modal() === "person"} />
              <EditItemsModal {...modalProps()} open={modal() === "items"} />
              <DonationModal {...modalProps()} open={modal() === "donation"} />
              <DiscountModal {...modalProps()} open={modal() === "discount"} />
              <PaymentModal {...modalProps()} open={modal() === "payment"} />
              <RefundModal {...modalProps()} open={modal() === "refund"} />
              <CancelModal {...modalProps()} open={modal() === "cancel"} />
              <PaymentDetailsModal
                payment={paymentToView()}
                onClose={() => setPaymentToView(null)}
              />
              <ConfirmModal
                open={Boolean(discountToRemove())}
                title="Quitar descuento"
                message={`¿Quitar el descuento "${discountToRemove()?.name ?? ""}" de esta inscripción? El total aumentará.`}
                confirmLabel="Quitar"
                danger
                onCancel={() => setDiscountToRemove(null)}
                onConfirm={() => handleRemoveDiscount(reg().orderId)}
              />
            </>
          );
        }}
      </Show>
    </AdminWrapper>
  );
};

export default AdminRegistrationView;
