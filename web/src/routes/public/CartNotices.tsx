import { type Component, Loading, Show } from "solid-js";
import {
  cartBalance,
  cartSettled,
  PaymentPendingNotice,
} from "~/components/registration";
import type { Cart, PaymentConfig, PublicForm } from "~/models";

/** Explains, below the cart's buttons, what is missing or not possible now. */
export const CartNotices: Component<{
  cart: Cart;
  paymentConfig: PaymentConfig | null;
  /** undefined: the form was disabled; null: it failed to load. */
  form: PublicForm | null | undefined;
  /** The selection has changes to save. */
  dirty: boolean;
}> = (props) => {
  const isDraft = () => props.cart.status === "DRAFT";
  const formClosed = () => isDraft() && props.form === undefined;

  const payable = () =>
    !props.cart.paymentPending &&
    !cartSettled(props.cart) &&
    cartBalance(props.cart) > 0 &&
    !formClosed();

  // Always mounted, so screen readers announce each notice as it appears.
  return (
    <div role="status">
      <Loading>
        <Show when={props.dirty}>
          <p class="help">
            Pulsa "Actualizar" para guardar tus cambios antes de continuar.
          </p>
        </Show>
        <Show when={formClosed()}>
          <p class="notification is-warning is-light">
            Este formulario ya no acepta inscripciones.
          </p>
        </Show>
        <Show when={isDraft() && props.form === null}>
          <p class="notification is-warning is-light">
            No se puede cambiar tu selección en este momento.
          </p>
        </Show>
        <Show
          when={props.paymentConfig && !props.cart.onlinePayable && payable()}
        >
          <p class="help">
            El pago en línea no está disponible para esta inscripción. Puedes
            pagar en persona.
          </p>
        </Show>
        <Show when={props.paymentConfig === null && payable()}>
          <p class="notification is-warning is-light">
            El pago en línea no está disponible en este momento.
          </p>
        </Show>
      </Loading>
      <PaymentPendingNotice cart={props.cart} />
    </div>
  );
};
