import { createForm, Field, Form } from "@formisch/solid/v2";
import { type Component, createMemo, Show } from "solid-js";
import * as v from "valibot";
import { Modal, ModalFooter, Select } from "~/components/global";
import { type Role, roleMap, roleOptions, type User } from "~/models";

type Props = {
  open: boolean;
  user: User | null;
  onClose: () => void;
  onSubmit: (values: UpdateUserRoleSchema) => Promise<void> | void;
};

const updateUserRoleSchema = v.object({
  role: v.picklist(Object.keys(roleMap) as Role[], "Selecciona un rol válido"),
});

export type UpdateUserRoleSchema = v.InferOutput<typeof updateUserRoleSchema>;

const initialInput = (user: User | null): UpdateUserRoleSchema => ({
  role: user?.role ?? "READER",
});

export const UpdateRoleModal: Component<Props> = (props) => (
  <Show when={props.open}>
    <UpdateRoleForm {...props} />
  </Show>
);

const UpdateRoleForm: Component<Props> = (props) => {
  // Every opening starts from the role of the user being edited.
  const form = createMemo(() =>
    createForm({
      schema: updateUserRoleSchema,
      initialInput: initialInput(props.user),
      validate: "change",
    }),
  );

  return (
    <Form of={form()} onSubmit={(output) => props.onSubmit(output)}>
      <Modal
        open
        title={`Editar rol de ${props.user?.name ?? ""}`}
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
