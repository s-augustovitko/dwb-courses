import { createForm, Field, Form } from "@formisch/solid/v2";
import { type Component, createMemo, Show } from "solid-js";
import * as v from "valibot";
import { Modal, ModalFooter, MoneyInput, TextArea } from "~/components/global";
import {
  amountField,
  centsToDecimal,
  formatCents,
  Method,
  minCodePoints,
  multilineText,
  parseMoneyToCents,
  REQUIRED,
} from "~/utils";
import { type ActionProps, sameRegistration } from "./types";

const MIN_NOTE_LEN = 3;
const MAX_NOTE_LEN = 500;

const refundSchema = (paidCents: number, currencyCode: string) =>
  v.object({
    amount: amountField({
      maxCents: paidCents,
      maxMessage: `No puede superar lo recibido (${formatCents(currencyCode, paidCents)})`,
    }),

    note: v.pipe(
      multilineText(MAX_NOTE_LEN),
      v.nonEmpty(REQUIRED),
      minCodePoints(
        MIN_NOTE_LEN,
        `El motivo debe tener al menos ${MIN_NOTE_LEN} caracteres`,
      ),
    ),
  });

export const RefundModal: Component<ActionProps> = (props) => (
  <Show when={props.open}>
    <RefundForm {...props} />
  </Show>
);

const RefundForm: Component<ActionProps> = (props) => {
  // Built for the registration as it is when the modal opens.
  const reg = createMemo(() => props.reg, { equals: sameRegistration });
  const form = createMemo(() =>
    createForm({
      schema: refundSchema(reg().paidCents, reg().currencyCode),
      initialInput: { amount: centsToDecimal(reg().paidCents), note: "" },
      validate: "change",
    }),
  );

  return (
    <Form
      of={form()}
      onSubmit={(output) =>
        props.onSave("/refunds", Method.POST, {
          amountCents: parseMoneyToCents(output.amount),
          note: output.note,
          expectedPaidCents: reg().paidCents,
        })
      }
    >
      <Modal
        open
        title="Registrar reembolso"
        onClose={props.onClose}
        loading={form().isSubmitting}
        footer={
          <ModalFooter
            submitLabel="Registrar reembolso"
            danger
            loading={form().isSubmitting}
            onCancel={props.onClose}
          />
        }
      >
        <p class="mb-3">
          Esto solo deja constancia; no devuelve dinero por ningún medio de
          pago.
        </p>
        <Field of={form()} path={["amount"]}>
          {(field) => (
            <MoneyInput
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              required
              label={`Monto (${props.reg.currencyCode})`}
            />
          )}
        </Field>
        <Field of={form()} path={["note"]}>
          {(field) => (
            <TextArea
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              required
              label="Motivo"
              hint={`Al menos ${MIN_NOTE_LEN} caracteres`}
            />
          )}
        </Field>
      </Modal>
    </Form>
  );
};
