import { type Component, For, Show } from "solid-js";
import { IconInfo } from "~/components/icons";
import { Amount } from "~/components/registration";
import { paymentMethodLabels, type StaffPayment } from "~/models";
import { formatDateTime } from "~/utils";

/** Payments and refunds recorded for a registration, oldest first. */
export const PaymentsTable: Component<{
  payments: StaffPayment[];
  currency: string;
  onViewDetails: (payment: StaffPayment) => void;
}> = (props) => (
  <div class="table-container">
    <table class="table is-fullwidth">
      <thead>
        <tr>
          <th>Fecha</th>
          <th>Método</th>
          <th class="has-text-right">Monto</th>
          <th>
            <span class="is-sr-only">Detalles</span>
          </th>
        </tr>
      </thead>
      <tbody>
        <For
          each={props.payments}
          // Payments have no id and are only ever appended, so a row is its position.
          keyed={false}
          fallback={
            <tr>
              <td colspan={4}>Aún no hay pagos</td>
            </tr>
          }
        >
          {(payment) => (
            <tr>
              <td>{formatDateTime(payment().createdAt)}</td>
              <td>{paymentMethodLabels[payment().method]}</td>
              <Amount
                cents={payment().amountCents}
                currency={props.currency}
                minus={payment().method === "REFUND" ? "refund" : undefined}
              />
              <td class="has-text-right">
                <Show when={payment().providerReference || payment().note}>
                  <button
                    type="button"
                    aria-label={`Ver detalles del pago del ${formatDateTime(payment().createdAt)}`}
                    onClick={() => props.onViewDetails(payment())}
                  >
                    <IconInfo
                      title="Ver detalles"
                      class="has-text-info-on-scheme"
                    />
                  </button>
                </Show>
              </td>
            </tr>
          )}
        </For>
      </tbody>
    </table>
  </div>
);
