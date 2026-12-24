import type { Component } from "solid-js";
import { BusyButton } from "./BusyButton";

type Props = {
  submitLabel: string;
  loading?: boolean;
  disabled?: boolean;
  danger?: boolean;
  onCancel: () => void;
};

export const ModalFooter: Component<Props> = (props) => (
  <div class="buttons">
    <BusyButton
      type="button"
      class="button"
      busy={Boolean(props.loading)}
      onClick={() => props.onCancel()}
    >
      Cancelar
    </BusyButton>

    <BusyButton
      type="submit"
      class={[
        "button",
        {
          "is-success": !props.danger,
          "is-danger": props.danger,
          "is-loading": props.loading,
        },
      ]}
      busy={Boolean(props.loading)}
      disabled={props.disabled}
    >
      {props.submitLabel}
    </BusyButton>
  </div>
);
