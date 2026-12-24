import { createForm, Field, Form, getInput } from "@formisch/solid/v2";
import { type Component, createMemo, Show } from "solid-js";
import * as v from "valibot";
import { Input, Modal, ModalFooter, Switch } from "~/components/global";
import type { IdType } from "~/models";
import { MIN_LETTER_DOCUMENT_LEN, requiredText } from "~/utils";

type Props = {
  open: boolean;
  idType: IdType | null;

  onClose: () => void;
  onSubmit: (values: CreateUpdateIdTypeSchema) => Promise<void> | void;
};

const createUpdateIdTypeSchema = v.pipe(
  v.object({
    label: requiredText(100),
    maxLen: v.pipe(
      v.number("Debe ser un número"),
      v.integer("Debe ser un número entero"),
      v.minValue(1, "Mínimo 1"),
      v.maxValue(32, "Máximo 32"),
    ),
    allowLetters: v.boolean(),
  }),
  v.forward(
    v.partialCheck(
      [["allowLetters"], ["maxLen"]],
      (input) => !input.allowLetters || input.maxLen >= MIN_LETTER_DOCUMENT_LEN,
      `Con letras, mínimo ${MIN_LETTER_DOCUMENT_LEN}`,
    ),
    ["maxLen"],
  ),
);

export type CreateUpdateIdTypeSchema = v.InferOutput<
  typeof createUpdateIdTypeSchema
>;

const initialInput = (idType: IdType | null) => ({
  label: idType?.label ?? "",
  maxLen: idType?.maxLen ?? 20,
  allowLetters: idType?.allowLetters ?? false,
});

// A number input's text as the schema's number: empty is undefined, so the schema asks for one.
const toNumber = (input: HTMLInputElement) =>
  input.value === "" ? undefined : input.valueAsNumber;

export const CreateUpdateIdTypeModal: Component<Props> = (props) => (
  <Show when={props.open}>
    <IdTypeForm {...props} />
  </Show>
);

const IdTypeForm: Component<Props> = (props) => {
  // Every opening starts from the id type being edited, or from the defaults.
  const form = createMemo(() =>
    createForm({
      schema: createUpdateIdTypeSchema,
      initialInput: initialInput(props.idType),
      validate: "change",
    }),
  );
  const allowLetters = () => getInput(form(), { path: ["allowLetters"] });

  return (
    <Form of={form()} onSubmit={(output) => props.onSubmit(output)}>
      <Modal
        open
        title={
          props.idType
            ? `Editar ${props.idType.label}`
            : "Agregar tipo de identificación"
        }
        onClose={props.onClose}
        loading={form().isSubmitting}
        footer={
          <ModalFooter
            submitLabel={props.idType ? "Guardar" : "Crear"}
            loading={form().isSubmitting}
            onCancel={props.onClose}
          />
        }
      >
        <Field of={form()} path={["label"]}>
          {(field) => (
            <Input
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              required
              label="Nombre"
              hint="Ej. DNI, Pasaporte, RUC"
            />
          )}
        </Field>

        <Field of={form()} path={["maxLen"]}>
          {(field) => (
            <Input
              {...field.props}
              onInput={(event) => field.onInput(toNumber(event.currentTarget))}
              value={field.input?.toString() ?? ""}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              required
              type="number"
              step="1"
              label={allowLetters() ? "Longitud máxima" : "Longitud exacta"}
              hint={
                allowLetters()
                  ? `Entre ${MIN_LETTER_DOCUMENT_LEN} y 32; el documento puede tener desde ${MIN_LETTER_DOCUMENT_LEN} caracteres hasta este máximo`
                  : "Entre 1 y 32 dígitos; el documento debe tener exactamente esa cantidad"
              }
            />
          )}
        </Field>

        <Field of={form()} path={["allowLetters"]}>
          {(field) => (
            <Switch
              {...field.props}
              checked={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              label="Permite letras (no solo números)"
            />
          )}
        </Field>
      </Modal>
    </Form>
  );
};
