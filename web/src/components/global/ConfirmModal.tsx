import { action, type Component, createOptimistic } from "solid-js";
import { BusyButton } from "./BusyButton";
import { Modal } from "./Modal";

type Props = {
  open: boolean;
  title: string;
  message: string;
  confirmLabel?: string;
  /** Red confirm button, only for destructive actions. */
  danger: boolean;
  onCancel: () => void;
  onConfirm: () => Promise<void>;
};

export const ConfirmModal: Component<Props> = (props) => {
  // True while the confirmation runs; reverts on its own when it settles.
  const [loading, setLoading] = createOptimistic(false);
  const confirm = action(function* () {
    setLoading(true);
    yield props.onConfirm();
  });

  return (
    <Modal
      open={props.open}
      title={props.title}
      onClose={props.onCancel}
      loading={loading()}
      footer={
        <div class="buttons">
          <BusyButton
            type="button"
            class="button"
            busy={loading()}
            onClick={props.onCancel}
          >
            Cancelar
          </BusyButton>

          <BusyButton
            type="button"
            class={[
              "button",
              props.danger ? "is-danger" : "is-primary",
              { "is-loading": loading() },
            ]}
            busy={loading()}
            onClick={() => confirm()}
          >
            {props.confirmLabel ?? "Confirmar"}
          </BusyButton>
        </div>
      }
    >
      <p>{props.message}</p>
    </Modal>
  );
};

type ActiveConfirmProps = {
  /** Lowercase noun for the title, e.g. "moneda". */
  noun: string;

  /** Set while confirming: active false disables, active true enables. */
  pending: { active: boolean } | null;
  name: string;
  disableWarning?: string;

  onCancel: () => void;
  onConfirm: () => Promise<void>;
};

export const ActiveConfirmModal: Component<ActiveConfirmProps> = (props) => {
  const label = () => (props.pending?.active ? "Habilitar" : "Deshabilitar");
  const message = () => {
    const question = `¿Seguro que deseas ${label().toLowerCase()} ${props.name}?`;
    return !props.pending?.active && props.disableWarning
      ? `${question} ${props.disableWarning}`
      : question;
  };

  return (
    <ConfirmModal
      open={Boolean(props.pending)}
      title={`${label()} ${props.noun}`}
      message={message()}
      confirmLabel={label()}
      danger={!props.pending?.active}
      onCancel={props.onCancel}
      onConfirm={props.onConfirm}
    />
  );
};
