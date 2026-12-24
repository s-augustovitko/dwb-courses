import { createForm, Field, Form } from "@formisch/solid/v2";
import { type Component, createMemo, Show } from "solid-js";
import * as v from "valibot";
import { Input, Modal, ModalFooter, Select } from "~/components/global";
import { type Role, roleMap, roleOptions } from "~/models";
import { emailField, requiredText } from "~/utils";

type Props = {
  open: boolean;
  onClose: () => void;
  onSubmit: (values: CreateUserSchema) => Promise<void> | void;
};

const createUserSchema = v.object({
  name: requiredText(100),
  email: emailField(),
  role: v.picklist(Object.keys(roleMap) as Role[], "Selecciona un rol válido"),
});

export type CreateUserSchema = v.InferOutput<typeof createUserSchema>;

const initialInput = (): CreateUserSchema => ({
  name: "",
  email: "",
  role: "READER",
});

export const CreateUserModal: Component<Props> = (props) => (
  <Show when={props.open}>
    <CreateUserForm {...props} />
  </Show>
);

const CreateUserForm: Component<Props> = (props) => {
  // Every opening starts from an empty form.
  const form = createMemo(() =>
    createForm({
      schema: createUserSchema,
      initialInput: initialInput(),
      validate: "change",
    }),
  );

  return (
    <Form of={form()} onSubmit={(output) => props.onSubmit(output)}>
      <Modal
        open
        title="Crear usuario"
        onClose={props.onClose}
        loading={form().isSubmitting}
        footer={
          <ModalFooter
            submitLabel="Crear"
            loading={form().isSubmitting}
            onCancel={props.onClose}
          />
        }
      >
        <Field of={form()} path={["name"]}>
          {(field) => (
            <Input
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              required
              label="Nombre completo"
            />
          )}
        </Field>

        <Field of={form()} path={["email"]}>
          {(field) => (
            <Input
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              required
              label="Correo"
              type="email"
              inputmode="email"
            />
          )}
        </Field>

        <Field of={form()} path={["role"]}>
          {(field) => (
            <Select
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              required
              label="Rol"
              options={roleOptions}
            />
          )}
        </Field>
      </Modal>
    </Form>
  );
};
