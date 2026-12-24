import { useParams } from "@solidjs/router";
import { type Component, createMemo, createSignal, Show } from "solid-js";
import { BackButton } from "~/components/layout";
import { fetchCart, fetchPaymentConfig } from "~/components/registration";
import type { Cart } from "~/models";
import { undefinedIfNotFound, usePageTitle } from "~/utils";
import { CartContent } from "./CartContent";

const PublicCartView: Component = () => {
  const params = useParams<{ token: string }>();
  usePageTitle(() => "Tu inscripción");

  const [cart, setCart] = createSignal<Cart | undefined>(() =>
    fetchCart(params.token).catch(undefinedIfNotFound),
  );
  // A failed refresh keeps the last cart on screen; only a failed first load is the page error.
  const [refreshFailed, setRefreshFailed] = createSignal(false);
  async function reloadCart() {
    try {
      setCart(await fetchCart(params.token).catch(undefinedIfNotFound));
      setRefreshFailed(false);
    } catch {
      setRefreshFailed(true);
    }
  }

  // Asked beside the cart, not after it. null when it fails: the cart then says online
  // payment is unavailable and still offers paying in person.
  const paymentConfig = createMemo(() =>
    fetchPaymentConfig().catch(() => null),
  );

  return (
    <div>
      <BackButton
        href={cart()?.formId ? `/forms/${cart()?.formId}` : "/forms"}
      />

      <h1 class="title">Tu inscripción</h1>

      <Show
        when={cart()}
        fallback={<p>Este enlace no es válido o ya venció.</p>}
      >
        {(current) => (
          <CartContent
            token={params.token}
            cart={current()}
            paymentConfig={paymentConfig()}
            refreshFailed={refreshFailed()}
            onChange={(next) => setCart(next)}
            onRefresh={reloadCart}
          />
        )}
      </Show>
    </div>
  );
};

export default PublicCartView;
