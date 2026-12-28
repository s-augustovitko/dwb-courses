import { createForm, getInput } from "@formisch/solid/v2";
import { useNavigate } from "@solidjs/router";
import {
  action,
  type Component,
  createEffect,
  createMemo,
  createOptimistic,
  createSignal,
  Loading,
  refresh,
  Show,
} from "solid-js";
import { BusyButton } from "~/components/global";
import {
  buildSelectionPayload,
  CartEditForm,
  CartSummary,
  cartBalance,
  cartPath,
  cartSelectionInput,
  createCardCheckout,
  currenciesFor,
  fetchPublicForm,
  inOfferedCurrency,
  offeredSelection,
  type Selection,
  type SelectionValues,
  selectionDiffers,
  selectionSchema,
} from "~/components/registration";
import type {
  Cart,
  PaymentConfig,
  PayResponse,
  PublicForm,
  SubmitRegistrationResponse,
} from "~/models";
import { type CardPayment, createPaymentProvider } from "~/payments";
import { useNotifications } from "~/stores";
import { formatCents, isApiError, Method, request, runAction } from "~/utils";
import { CartNotices } from "./CartNotices";

const PENDING_POLL_MS = 5000;

export const CartContent: Component<{
  token: string;
  cart: Cart;
  /** null: the config failed to load, so online payment is unavailable. */
  paymentConfig: PaymentConfig | null;
  /** The last refresh failed: the cart shown may be stale and is asked for again. */
  refreshFailed: boolean;
  onChange: (cart: Cart) => void;
  onRefresh: () => void;
}> = (props) => {
  const navigate = useNavigate();
  const notifications = useNotifications();

  // Without the form the page only lacks the selection to change: undefined when it was
  // disabled or lost the person's currencies after registering, null when it failed to load.
  const formId = createMemo(() => props.cart.formId);
  const audience = createMemo(() => props.cart.audience);
  const form = createMemo(() => {
    const current = audience();
    return fetchPublicForm(formId()).then(
      (loaded) =>
        currenciesFor(loaded, current).length > 0 ? loaded : undefined,
      (err: unknown) => (isApiError(err, "NOT_FOUND") ? undefined : null),
    );
  });

  const provider = createMemo(() =>
    props.paymentConfig ? createPaymentProvider(props.paymentConfig) : null,
  );
  const currencies = () => {
    const loaded = form();
    return loaded ? currenciesFor(loaded, audience()) : [];
  };

  // The changes to keep when the cart or the form's catalog reloads after a conflict.
  const [unsaved, setUnsaved] = createSignal<SelectionValues>();

  // A new form for every cart the server answers, once the form's catalog loads.
  const editForm = createMemo(() => {
    const loaded = form();
    if (!loaded) return undefined;
    const changes = unsaved();
    return createForm({
      schema: selectionSchema(loaded),
      initialInput: inOfferedCurrency(
        changes
          ? offeredSelection(changes, loaded)
          : cartSelectionInput(props.cart),
        currencies(),
      ),
      validate: "change",
    });
  });

  // True while updating or submitting; reverts on its own when that settles.
  const [busy, setBusy] = createOptimistic(false);
  const checkout = createCardCheckout();
  const paying = () => checkout.paying();

  const isDraft = () => props.cart.status === "DRAFT";
  const balance = () => cartBalance(props.cart);

  const dirty = () => {
    const edit = editForm();
    const loaded = form();
    if (!isDraft() || !edit || !loaded) return false;
    return selectionDiffers(getInput(edit), props.cart, loaded);
  };

  const formClosed = () => isDraft() && form() === undefined;

  const onlineAvailable = () =>
    Boolean(provider()) &&
    props.cart.onlinePayable &&
    !dirty() &&
    !formClosed();

  const polling = createMemo(
    () => props.cart.paymentPending || props.refreshFailed,
  );
  createEffect(
    () => polling(),
    (active) => {
      if (!active) return;
      const timer = setInterval(() => props.onRefresh(), PENDING_POLL_MS);
      return () => clearInterval(timer);
    },
  );

  // A conflict means the cart or the form's catalog changed: ask for both again.
  function reloadAfterConflict() {
    const edit = editForm();
    setUnsaved(
      edit && dirty() ? (getInput(edit) as SelectionValues) : undefined,
    );
    refresh(form);
    props.onRefresh();
  }

  const updateCart = action(function* (selection: Selection) {
    setBusy(true);
    const updated: Cart = yield request<Cart>(
      cartPath(props.token),
      Method.PUT,
      { body: buildSelectionPayload(selection) },
    );
    return updated;
  });

  const submitCart = action(function* () {
    setBusy(true);
    yield request<SubmitRegistrationResponse>(
      cartPath(props.token, "/submit"),
      Method.POST,
    );
  });

  // Items the form stopped offering are hidden in the list, so they are dropped here.
  function handleUpdate(values: Selection, loaded: PublicForm) {
    return runAction({
      action: () => updateCart(offeredSelection(values, loaded)),
      notify: notifications,
      onSuccess: (updated) => {
        setUnsaved(undefined);
        props.onChange(updated);
      },
      successMessage: "Inscripción actualizada",
      onConflict: reloadAfterConflict,
    });
  }

  function handlePayInPerson() {
    return runAction({
      action: submitCart,
      notify: notifications,
      onSuccess: () => navigate(`/registrations/${props.token}/qr`),
      onConflict: reloadAfterConflict,
    });
  }

  const submitCardPayment = (payment: CardPayment) =>
    request<PayResponse>(cartPath(props.token, "/pay"), Method.POST, {
      body: payment,
    });

  function handlePaymentResult(result: PayResponse) {
    if (result.status === "PAID") {
      navigate(`/registrations/${props.token}/qr`);
      return;
    }
    if (result.status === "PROCESSING") {
      notifications.info(result.message);
      props.onRefresh();
      return;
    }
    notifications.error(result.message);
  }

  async function handlePayOnline() {
    const active = provider();
    if (!active) {
      return;
    }

    await runAction({
      action: () =>
        checkout.pay(
          active,
          {
            title: "Inscripción",
            amountCents: balance(),
            currencyCode: props.cart.currencyCode,
          },
          submitCardPayment,
        ),
      notify: notifications,
      onSuccess: handlePaymentResult,
      onConflict: reloadAfterConflict,
    });
  }

  return (
    <>
      <div role="status">
        <Show when={props.refreshFailed}>
          <p class="notification is-warning is-light">
            No se pudo actualizar la inscripción, reintentando…
          </p>
        </Show>
      </div>
      <CartSummary cart={props.cart} />

      <Show when={isDraft()}>
        <Loading>
          <Show when={form()}>
            {(loaded) => (
              <Show when={editForm()}>
                {(edit) => (
                  <CartEditForm
                    of={edit()}
                    form={loaded()}
                    currencies={currencies()}
                    busy={busy() || paying()}
                    disabled={props.cart.paymentPending}
                    onSubmit={(values) => handleUpdate(values, loaded())}
                  />
                )}
              </Show>
            )}
          </Show>
        </Loading>
      </Show>

      <div class="buttons">
        {/* Inside the boundary: whether the selection was changed needs the loaded form. */}
        <Loading>
          <Show
            when={isDraft()}
            fallback={
              <a
                class="button is-primary"
                href={`/registrations/${props.token}/qr`}
              >
                Ver mi código QR
              </a>
            }
          >
            {/* A disabled form takes no more registrations. */}
            <Show when={form() !== undefined}>
              <BusyButton
                type="button"
                class={["button is-primary", { "is-loading": busy() }]}
                busy={busy() || paying()}
                disabled={props.cart.paymentPending || dirty()}
                onClick={handlePayInPerson}
              >
                Pagar en persona
              </BusyButton>
            </Show>
          </Show>
        </Loading>

        <Loading>
          <Show when={onlineAvailable()}>
            <BusyButton
              type="button"
              class={["button is-link", { "is-loading": paying() }]}
              busy={busy() || paying()}
              onClick={handlePayOnline}
            >
              Pagar en línea ({formatCents(props.cart.currencyCode, balance())})
            </BusyButton>
            <Show when={checkout.cancellable()}>
              <button
                type="button"
                class="button is-light"
                onClick={() => checkout.cancel()}
              >
                Cancelar pago
              </button>
            </Show>
          </Show>
        </Loading>
      </div>

      <CartNotices
        cart={props.cart}
        paymentConfig={props.paymentConfig}
        form={form()}
        dirty={dirty()}
      />
    </>
  );
};
