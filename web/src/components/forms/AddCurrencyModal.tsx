import { createForm, Field, Form } from "@formisch/solid/v2";
import { type Component, createMemo, Errored, Loading, Show } from "solid-js";
import * as v from "valibot";
import { Modal, ModalFooter, Select } from "~/components/global";
import { ModalPlaceholder } from "~/components/layout";
import type { Currency, CurrencyRef } from "~/models";
import { currencyCode, errorText } from "~/utils";

type Props = {
  open: boolean;
  /** The active currencies the form does not have yet; may still be loading. */
  currencies: Currency[];

  onClose: () => void;
  onSubmit: (currency: CurrencyRef) => void;
};

const TITLE = "Agregar moneda";

const addCurrencySchema = v.object({
  code: currencyCode("Selecciona una moneda"),
});

export const AddCurrencyModal: Component<Props> = (props) => (
  <Show when={props.open}>
    <AddCurrencyLoader {...props} />
  </Show>
);

// Reads props.currencies under its own boundaries, so a failed load shows in the modal.
const AddCurrencyLoader: Component<Props> = (props) => (
  <Errored
    fallback={(err) => (
      <ModalPlaceholder
        title={TITLE}
        submitLabel="Agregar"
        lines={1}
        error={errorText(err())}
        onClose={props.onClose}
      />
    )}
  >
    <Loading
      fallback={
        <ModalPlaceholder
          title={TITLE}
          submitLabel="Agregar"
          lines={1}
          onClose={props.onClose}
        />
      }
    >
      <Show when={props.currencies}>
        {(loaded) => <AddCurrencyForm {...props} currencies={loaded()} />}
      </Show>
    </Loading>
  </Errored>
);

const AddCurrencyForm: Component<Props> = (props) => {
  // Every opening starts from the first currency the form does not have yet.
  const form = createMemo(() =>
    createForm({
      schema: addCurrencySchema,
      initialInput: { code: props.currencies[0]?.code ?? "" },
      validate: "change",
    }),
  );

  function submit(output: v.InferOutput<typeof addCurrencySchema>) {
    const match = props.currencies.find((c) => c.code === output.code);
    props.onSubmit({
      code: output.code,
      displayName: match?.displayName ?? output.code,
    });
  }

  return (
    <Form of={form()} onSubmit={submit}>
      <Modal
        open
        title={TITLE}
        onClose={props.onClose}
        loading={form().isSubmitting}
        footer={
          <ModalFooter
            submitLabel="Agregar"
            loading={form().isSubmitting}
            onCancel={props.onClose}
          />
        }
      >
        <Field of={form()} path={["code"]}>
          {(field) => (
            <Select
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              required
              label="Moneda"
              options={props.currencies.map((currency) => ({
                value: currency.code,
                label: currency.displayName,
              }))}
            />
          )}
        </Field>
      </Modal>
    </Form>
  );
};
