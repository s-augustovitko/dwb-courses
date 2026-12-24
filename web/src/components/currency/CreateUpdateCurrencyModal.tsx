import { createForm, Field, Form } from "@formisch/solid/v2";
import { type Component, createMemo, Show } from "solid-js";
import * as v from "valibot";
import { Input, Modal, ModalFooter } from "~/components/global";
import type { Currency } from "~/models";
import { currencyCode, REQUIRED, requiredText } from "~/utils";

type Props = {
  open: boolean;
  currency: Currency | null;

  onClose: () => void;
  onSubmit: (values: CreateUpdateCurrencySchema) => Promise<void> | void;
};

const createUpdateCurrencySchema = v.object({
  code: v.pipe(
    v.string(),
    v.nonEmpty(REQUIRED),
    currencyCode("Debe ser un código ISO 4217 de 3 letras mayúsculas, ej. USD"),
  ),
  displayName: requiredText(100),
});

export type CreateUpdateCurrencySchema = v.InferOutput<
  typeof createUpdateCurrencySchema
>;

const initialInput = (currency: Currency | null) => ({
  code: currency?.code ?? "",
  displayName: currency?.displayName ?? "",
});

export const CreateUpdateCurrencyModal: Component<Props> = (props) => (
  <Show when={props.open}>
    <CurrencyForm {...props} />
  </Show>
);

const CurrencyForm: Component<Props> = (props) => {
  const isUpdate = () => Boolean(props.currency);

  // Every opening starts from the currency being edited, or from an empty form.
  const form = createMemo(() =>
    createForm({
      schema: createUpdateCurrencySchema,
      initialInput: initialInput(props.currency),
      validate: "change",
    }),
  );

  return (
    <Form of={form()} onSubmit={(output) => props.onSubmit(output)}>
      <Modal
        open
        title={
          isUpdate()
            ? `Editar ${props.currency?.displayName}`
            : "Agregar moneda"
        }
        onClose={props.onClose}
        loading={form().isSubmitting}
        footer={
          <ModalFooter
            submitLabel={isUpdate() ? "Guardar" : "Crear"}
            loading={form().isSubmitting}
            onCancel={props.onClose}
          />
        }
      >
        <Field of={form()} path={["code"]}>
          {(field) => (
            <Input
              {...field.props}
              onInput={(event) =>
                field.onInput(event.currentTarget.value.toUpperCase())
              }
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              required
              label="Código"
              hint="Código ISO 4217 de 3 letras, ej. USD"
              disabled={isUpdate()}
            />
          )}
        </Field>

        <Field of={form()} path={["displayName"]}>
          {(field) => (
            <Input
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              required
              label="Nombre"
            />
          )}
        </Field>
      </Modal>
    </Form>
  );
};
