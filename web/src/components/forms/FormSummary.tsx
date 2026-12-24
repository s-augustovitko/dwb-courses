import { type Component, Show } from "solid-js";
import type { Form } from "~/models";

type Props = {
  form: Form;
  canWrite: boolean;

  onSetEnabled: (enabled: boolean) => void;
  onEdit: () => void;
};

export const FormSummary: Component<Props> = (props) => (
  <div class="columns block">
    <div class="column">
      <div>
        <p class="wrap-anywhere">
          <strong>Título:</strong> {props.form.title}
        </p>
        <p class="wrap-anywhere keep-line-breaks">
          <strong>Descripción:</strong> {props.form.description || "-"}
        </p>

        <div class="tags mt-4">
          <Show when={props.form.showArrivalAndDeparture}>
            <span class="tag">Llegada/partida</span>
          </Show>
          <Show when={props.form.showInsurance}>
            <span class="tag">Seguro</span>
          </Show>
          <Show when={props.form.showEmergencyContact}>
            <span class="tag">Contacto de emergencia</span>
          </Show>
          <Show when={props.form.disableSessionSelection}>
            <span class="tag is-danger">Sesiones deshabilitadas</span>
          </Show>
          <Show when={props.form.disableMealSelection}>
            <span class="tag is-danger">Comidas deshabilitadas</span>
          </Show>
          <Show when={props.form.disableDonation}>
            <span class="tag is-danger">Donaciones deshabilitadas</span>
          </Show>
        </div>
      </div>
    </div>

    <div class="column is-narrow">
      <div class="buttons">
        <Show when={props.canWrite}>
          <button
            type="button"
            class={["button is-info", { "is-light": !props.form.isEnabled }]}
            onClick={() => props.onSetEnabled(!props.form.isEnabled)}
          >
            {props.form.isEnabled ? "Deshabilitar" : "Habilitar"}
          </button>

          <button
            type="button"
            class="button is-primary"
            onClick={() => props.onEdit()}
          >
            Editar
          </button>
        </Show>
      </div>
    </div>
  </div>
);
