import { type Component, For, Show } from "solid-js";
import { RemoveButton } from "~/components/global";
import type { CurrencyRef } from "~/models";

type Props = {
  currencies: CurrencyRef[];
  canAdmin: boolean;
  onRemove: (currency: CurrencyRef) => void;
};

export const FormCurrenciesTable: Component<Props> = (props) => (
  <div class="table-container">
    <table class="table is-fullwidth is-hoverable">
      <thead>
        <tr>
          <th>Código</th>
          <th>Nombre</th>
          <Show when={props.canAdmin}>
            <th>Acciones</th>
          </Show>
        </tr>
      </thead>

      <tbody>
        <For
          each={props.currencies}
          fallback={
            <tr>
              <td colspan={props.canAdmin ? 3 : 2}>
                Este formulario no tiene monedas configuradas
              </td>
            </tr>
          }
        >
          {(currency) => (
            <tr>
              <td>{currency.code}</td>
              <td>{currency.displayName}</td>
              <Show when={props.canAdmin}>
                <td>
                  <Show
                    when={props.currencies.length > 1}
                    fallback={
                      <span class="has-text-grey is-size-7">
                        Un formulario necesita al menos una moneda
                      </span>
                    }
                  >
                    <RemoveButton
                      verb="Quitar"
                      name={currency.displayName}
                      title="Quitar moneda"
                      onClick={() => props.onRemove(currency)}
                    />
                  </Show>
                </td>
              </Show>
            </tr>
          )}
        </For>
      </tbody>
    </table>
  </div>
);
