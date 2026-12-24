import { useNavigate } from "@solidjs/router";
import { type Component, For, Show } from "solid-js";
import { EmptyTableText } from "~/components/global";
import { Amount } from "~/components/registration";
import type { RegistrationListItem } from "~/models";
import { formatCents, formatShortDate } from "~/utils";
import { StatusTag } from "./StatusTag";

const detailPath = (item: RegistrationListItem) =>
  `/admin/registrations/${item.orderId}`;

function balanceCents(item: RegistrationListItem): number {
  return item.totalCents - item.paidCents;
}

export const RegistrationTable: Component<{
  items: RegistrationListItem[];
  /** True while newer rows load; the current ones stay on screen meanwhile. */
  busy: boolean;
}> = (props) => {
  const navigate = useNavigate();

  return (
    <div class="table-container">
      <table
        class="table is-fullwidth is-hoverable mb-0"
        aria-busy={props.busy ? "true" : undefined}
      >
        <thead>
          <tr>
            <th>Nombre</th>
            <th>Documento</th>
            <th>Formulario</th>
            <th>Estado</th>
            <th class="has-text-right">Total</th>
            <th class="has-text-right">Saldo</th>
            <th>Creada</th>
          </tr>
        </thead>
        <tbody>
          <For each={props.items}>
            {(item) => (
              <tr
                class="is-clickable"
                onClick={(event) => {
                  // The name's link navigates on its own.
                  if (!(event.target as Element).closest("a")) {
                    navigate(detailPath(item));
                  }
                }}
              >
                <td>
                  <a href={detailPath(item)} class="has-text-weight-bold">
                    {item.firstName} {item.lastName}
                  </a>
                  <br />
                  <small class="has-text-grey">{item.email}</small>
                </td>
                <td>{item.documentNumber}</td>
                <td>{item.formTitle}</td>
                <td>
                  <StatusTag status={item.status} />
                </td>
                <Amount cents={item.totalCents} currency={item.currencyCode} />
                <td class="has-text-right no-wrap">
                  <Show
                    when={balanceCents(item) > 0 && item.status !== "CANCELLED"}
                    fallback={<span class="has-text-grey">—</span>}
                  >
                    <span class="has-text-weight-semibold">
                      {formatCents(item.currencyCode, balanceCents(item))}
                    </span>
                  </Show>
                </td>
                <td>{formatShortDate(item.createdAt)}</td>
              </tr>
            )}
          </For>
        </tbody>
      </table>
      <EmptyTableText
        empty={props.items.length === 0}
        text="No hay inscripciones con estos filtros"
      />
    </div>
  );
};
