import { createForm, Field, Form } from "@formisch/solid/v2";
import { type Component, createMemo, Show } from "solid-js";
import * as v from "valibot";
import { Modal, ModalFooter, MoneyInput } from "~/components/global";
import type { StaffRegistration } from "~/models";
import {
  centsToDecimal,
  Method,
  optionalMoneyField,
  parseMoneyToCents,
} from "~/utils";
import { type ActionProps, sameRegistration } from "./types";

const donationSchema = (reg: StaffRegistration) =>
  v.object({
    amount: v.pipe(
      optionalMoneyField(reg.maxDonationCents),
      v.check(
        (text) => !reg.disableDonation || !parseMoneyToCents(text),
        "Este formulario no acepta donaciones",
      ),
    ),
  });

export const DonationModal: Component<ActionProps> = (props) => (
  <Show when={props.open}>
    <DonationForm {...props} />
  </Show>
);

const DonationForm: Component<ActionProps> = (props) => {
  // Built for the registration as it is when the modal opens.
  const reg = createMemo(() => props.reg, { equals: sameRegistration });
  const form = createMemo(() =>
    createForm({
      schema: donationSchema(reg()),
      initialInput: {
        amount:
          reg().donationCents > 0 ? centsToDecimal(reg().donationCents) : "",
      },
      validate: "change",
    }),
  );

  return (
    <Form
      of={form()}
      onSubmit={(output) =>
        props.onSave("/donation", Method.PUT, {
          donationCents: parseMoneyToCents(output.amount) ?? 0,
        })
      }
    >
      <Modal
        open
        title="Editar donación"
        onClose={props.onClose}
        loading={form().isSubmitting}
        footer={
          <ModalFooter
            submitLabel="Guardar"
            loading={form().isSubmitting}
            onCancel={props.onClose}
          />
        }
      >
        <Field of={form()} path={["amount"]}>
          {(field) => (
            <MoneyInput
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              label={`Monto (${props.reg.currencyCode})`}
              hint={
                props.reg.disableDonation
                  ? "Este formulario no acepta donaciones; déjalo vacío para quitarla"
                  : "Déjalo vacío para quitar la donación"
              }
            />
          )}
        </Field>
      </Modal>
    </Form>
  );
};
