import { action, createOptimistic, onSettled } from "solid-js";
import type { PayResponse } from "~/models";
import {
  type CardPayment,
  type CheckoutRequest,
  chargeCard,
  hideLocation,
  type PaymentProvider,
} from "~/payments";

/**
 * Runs card payments through a provider: hides the token from the URL while its scripts run,
 * lets the person cancel while its own UI is open, and cancels when the page goes away.
 */
export function createCardCheckout() {
  // Both revert to false on their own when the payment settles.
  const [paying, setPaying] = createOptimistic(false);
  const [cancellable, setCancellable] = createOptimistic(false);
  let cardCancel: AbortController | undefined;
  let restoreLocation: (() => void) | undefined;

  // Restores the page URL once; a second call after navigating away would put the stale URL back.
  function restoreUrl() {
    restoreLocation?.();
    restoreLocation = undefined;
  }

  onSettled(() => () => {
    cardCancel?.abort();
    restoreUrl();
  });

  const pay = action(function* (
    provider: PaymentProvider,
    checkout: CheckoutRequest,
    submit: (payment: CardPayment) => Promise<PayResponse>,
  ) {
    const cancel = new AbortController();
    cardCancel = cancel;
    restoreLocation = hideLocation();
    setPaying(true);
    try {
      const result: PayResponse = yield chargeCard(provider, checkout, submit, {
        signal: cancel.signal,
        onCancellable: setCancellable,
      });
      return result;
    } finally {
      restoreUrl();
    }
  });

  return {
    paying,
    cancellable,
    pay,
    cancel: () => cardCancel?.abort(),
  };
}
