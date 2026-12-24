import { createForm, Field, Form } from "@formisch/solid/v2";
import { type Component, createMemo, Show } from "solid-js";
import * as v from "valibot";
import { Modal, ModalFooter, Switch } from "~/components/global";
import { formatCents, Method } from "~/utils";
import { type ActionProps, sameRegistration } from "./types";

const cancelSchema = (receivedMoney: boolean) =>
  v.object({
    confirmReceivedMoney: v.pipe(
      v.boolean(),
      v.check(
        (confirmed) => confirmed || !receivedMoney,
        "Confirma que se recibió dinero",
      ),
    ),
  });

export const CancelModal: Component<ActionProps> = (props) => (
  <Show when={props.open}>
    <CancelForm {...props} />
  </Show>
);

const CancelForm: Component<ActionProps> = (props) => {
  // Built for the registration as it is when the modal opens.
  const reg = createMemo(() => props.reg, { equals: sameRegistration });
  const hasMoney = () => reg().paidCents > 0;
  const form = createMemo(() =>
    createForm({
      schema: cancelSchema(hasMoney()),
      initialInput: { confirmReceivedMoney: false },
      validate: "change",
    }),
  );

  return (
    <Form
      of={form()}
      onSubmit={(output) =>
        props.onSave("/cancel", Method.POST, {
          confirmReceivedMoney: output.confirmReceivedMoney,
        })
      }
    >
      <Modal
        open
        title="Cancelar inscripción"
        onClose={props.onClose}
        loading={form().isSubmitting}
        footer={
          <ModalFooter
            submitLabel="Cancelar inscripción"
            danger
            loading={form().isSubmitting}
            onCancel={props.onClose}
          />
        }
      >
        <p>
          ¿Cancelar la inscripción de{" "}
          <strong>
            {props.reg.firstName} {props.reg.lastName}
          </strong>
          ? Su enlace público dejará de funcionar y podrá inscribirse de nuevo.
        </p>
        <Show when={hasMoney()}>
          <div class="notification is-warning mt-3">
            Esta inscripción recibió{" "}
            {formatCents(props.reg.currencyCode, props.reg.paidCents)}. Registra
            primero un reembolso si corresponde.
          </div>
          <Field of={form()} path={["confirmReceivedMoney"]}>
            {(field) => (
              <Switch
                {...field.props}
                checked={field.input}
                error={field.errors?.[0]}
                edited={field.isEdited}
                submitted={form().isSubmitted}
                label="Entiendo que se recibió dinero"
              />
            )}
          </Field>
        </Show>
      </Modal>
    </Form>
  );
};
