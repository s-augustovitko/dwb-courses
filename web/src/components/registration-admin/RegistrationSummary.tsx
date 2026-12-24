import { type Component, createUniqueId, Show } from "solid-js";
import { IconEdit } from "~/components/icons";
import type { StaffRegistration } from "~/models";
import { formatCents, formatShortDate } from "~/utils";
import { StatusTag } from "./StatusTag";

export type ModalName =
  | "person"
  | "items"
  | "donation"
  | "discount"
  | "payment"
  | "refund"
  | "cancel";

type Props = {
  reg: StaffRegistration;
  canWrite: boolean;
  canAdmin: boolean;
  onOpen: (modal: ModalName) => void;
  onRefresh: () => void;
};

// The server refuses staff changes on drafts and while an online payment is pending;
// refunds are also allowed on cancelled orders that still hold money.
const canChange = (reg: StaffRegistration) =>
  reg.status !== "DRAFT" && !reg.paymentPending;

/** Staff may change the items, money and person of the registration. */
export const canEditRegistration = (reg: StaffRegistration) =>
  canChange(reg) && reg.status !== "CANCELLED";

const Stat: Component<{ label: string; value: string; accent?: string }> = (
  props,
) => {
  const labelId = createUniqueId();

  return (
    <div class="level-item has-text-centered">
      <section aria-labelledby={labelId}>
        <p class="heading" id={labelId}>
          {props.label}
        </p>
        <p class={["title is-4", props.accent]}>{props.value}</p>
      </section>
    </div>
  );
};

/** The registration's header: who, status, totals and the staff actions it allows. */
export const RegistrationSummary: Component<Props> = (props) => {
  const isCancelled = () => props.reg.status === "CANCELLED";
  const canEdit = () => canEditRegistration(props.reg);
  const refundable = () => canChange(props.reg) && props.reg.paidCents > 0;

  const money = (cents: number) => formatCents(props.reg.currencyCode, cents);

  const titleId = createUniqueId();

  return (
    <section class="box" aria-labelledby={titleId}>
      <div class="is-flex is-justify-content-space-between is-align-items-center is-flex-wrap-wrap is-gap-2 mb-2">
        <h2 class="title is-4 wrap-anywhere mb-0" id={titleId}>
          {props.reg.firstName} {props.reg.lastName}
        </h2>
        <StatusTag status={props.reg.status} />
      </div>
      <p class="subtitle is-6 wrap-anywhere">
        Formulario:{" "}
        <a href={`/admin/forms/${props.reg.formId}`}>{props.reg.formTitle}</a>
      </p>

      <Show when={props.reg.paymentPending}>
        <div class="notification is-warning is-light">
          Hay un pago en línea sin confirmar. Antes de registrar pagos o cambiar
          la inscripción, revisa el cargo en el panel de Culqi: el sistema lo
          registrará solo cuando Culqi lo confirme.
          <button
            type="button"
            class="button is-small is-warning mt-2 is-block"
            onClick={() => props.onRefresh()}
          >
            Actualizar estado
          </button>
        </div>
      </Show>

      <Show when={isCancelled()}>
        <div class="notification is-danger is-light">
          Cancelada
          <Show when={props.reg.cancelledAt}>
            {(at) => <> el {formatShortDate(at())}</>}
          </Show>
          . Solo admite registrar reembolsos.
        </div>
      </Show>

      <div class="level box has-background-light">
        <Stat label="Total" value={money(props.reg.totalCents)} />
        <Stat label="Pagado" value={money(props.reg.paidCents)} />
        <Show when={!isCancelled()}>
          <Stat
            label="Saldo"
            value={money(props.reg.balanceCents)}
            accent={
              props.reg.balanceCents > 0
                ? "has-text-danger"
                : "has-text-success-on-scheme"
            }
          />
        </Show>
      </div>

      <Show
        when={(canEdit() && props.canWrite) || (props.canAdmin && refundable())}
      >
        <div class="buttons">
          <Show when={canEdit() && props.canWrite}>
            <button
              type="button"
              class="button is-primary"
              disabled={props.reg.balanceCents <= 0}
              onClick={() => props.onOpen("payment")}
            >
              Registrar pago
            </button>
            <button
              type="button"
              class="button"
              onClick={() => props.onOpen("discount")}
            >
              Agregar descuento
            </button>
            <button
              type="button"
              class="button"
              onClick={() => props.onOpen("items")}
            >
              <IconEdit title="Editar" class="mr-1" decorative />
              Sesiones y comidas
            </button>
            <Show
              when={!props.reg.disableDonation || props.reg.donationCents > 0}
            >
              <button
                type="button"
                class="button"
                onClick={() => props.onOpen("donation")}
              >
                <IconEdit title="Editar" class="mr-1" decorative />
                Donación
              </button>
            </Show>
            <button
              type="button"
              class="button"
              onClick={() => props.onOpen("person")}
            >
              <IconEdit title="Editar" class="mr-1" decorative />
              Datos personales
            </button>
          </Show>
          <Show when={props.canAdmin && refundable()}>
            <button
              type="button"
              class="button is-warning is-light"
              onClick={() => props.onOpen("refund")}
            >
              Reembolso
            </button>
          </Show>
          <Show when={props.canAdmin && canEdit()}>
            <button
              type="button"
              class="button is-danger is-light"
              onClick={() => props.onOpen("cancel")}
            >
              Cancelar inscripción
            </button>
          </Show>
        </div>
      </Show>
    </section>
  );
};
