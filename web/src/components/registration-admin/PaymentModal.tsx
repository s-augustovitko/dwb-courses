import { createForm, Field, Form } from "@formisch/solid/v2";
import { type Component, createMemo, Show } from "solid-js";
import * as v from "valibot";
import {
  Input,
  Modal,
  ModalFooter,
  MoneyInput,
  Select,
  TextArea,
} from "~/components/global";
import { manualPaymentMethods, paymentMethodLabels } from "~/models";
import {
  amountField,
  centsToDecimal,
  formatCents,
  Method,
  multilineText,
  optionalText,
  parseMoneyToCents,
} from "~/utils";
import { type ActionProps, sameRegistration } from "./types";

const METHOD_OPTIONS = manualPaymentMethods.map((value) => ({
  value,
  label: paymentMethodLabels[value],
}));

const paymentSchema = (balanceCents: number, currencyCode: string) =>
  v.object({
    method: v.picklist(manualPaymentMethods, "Selecciona un método"),
    amount: amountField({
      maxCents: balanceCents,
      maxMessage: `No puede superar el saldo (${formatCents(currencyCode, balanceCents)})`,
    }),
    providerReference: optionalText(100),
    note: multilineText(500),
  });

type Payment = v.InferOutput<ReturnType<typeof paymentSchema>>;

const paymentPayload = (payment: Payment) => ({
  method: payment.method,
  amountCents: parseMoneyToCents(payment.amount),
  note: payment.note || null,
  providerReference: payment.providerReference || null,
});

export const PaymentModal: Component<ActionProps> = (props) => (
  <Show when={props.open}>
    <PaymentForm {...props} />
  </Show>
);

const PaymentForm: Component<ActionProps> = (props) => {
  // Built for the registration as it is when the modal opens.
  const reg = createMemo(() => props.reg, { equals: sameRegistration });
  const form = createMemo(() =>
    createForm({
      schema: paymentSchema(reg().balanceCents, reg().currencyCode),
      initialInput: {
        method: "CASH" as const,
        amount: centsToDecimal(reg().balanceCents),
        providerReference: "",
        note: "",
      },
      validate: "change",
    }),
  );

  return (
    <Form
      of={form()}
      onSubmit={(output) =>
        props.onSave("/payments", Method.POST, {
          ...paymentPayload(output),
          expectedPaidCents: reg().paidCents,
        })
      }
    >
      <Modal
        open
        title="Registrar pago"
        onClose={props.onClose}
        loading={form().isSubmitting}
        footer={
          <ModalFooter
            submitLabel="Registrar"
            loading={form().isSubmitting}
            onCancel={props.onClose}
          />
        }
      >
        <Field of={form()} path={["method"]}>
          {(field) => (
            <Select
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              required
              label="Método"
              options={METHOD_OPTIONS}
            />
          )}
        </Field>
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
        <Field of={form()} path={["providerReference"]}>
          {(field) => (
            <Input
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              label="Referencia (opcional)"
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
              label="Nota (opcional)"
            />
          )}
        </Field>
      </Modal>
    </Form>
  );
};
