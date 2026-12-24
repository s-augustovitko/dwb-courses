import { createForm, Field, FieldArray, Form } from "@formisch/solid/v2";
import dayjs from "dayjs";
import { type Component, createMemo, For, Show } from "solid-js";
import * as v from "valibot";
import {
  DatePicker,
  Input,
  Modal,
  ModalFooter,
  MoneyInput,
} from "~/components/global";
import type { CurrencyRef } from "~/models";
import {
  optionalText,
  priceField,
  priceInputs,
  requiredDate,
  requiredText,
} from "~/utils";
import type { DatedItem, DatedItemConfig } from "./config";

const datedItemSchema = (savedDate?: string) =>
  v.object({
    name: requiredText(100),
    hintText: optionalText(64),
    date: requiredDate(savedDate),
    prices: v.array(priceField()),
  });

export type DatedItemSchema = v.InferOutput<ReturnType<typeof datedItemSchema>>;

type Props = {
  config: DatedItemConfig;
  open: boolean;
  item: DatedItem | null;
  currencies: CurrencyRef[];

  onClose: () => void;
  onSubmit: (values: DatedItemSchema) => Promise<unknown> | undefined;
};

const initialInput = (item: DatedItem | null, currencies: CurrencyRef[]) => ({
  name: item?.name ?? "",
  hintText: item?.hintText ?? "",
  date: item?.date ?? "",
  prices: priceInputs(currencies, item),
});

export const DatedItemModal: Component<Props> = (props) => (
  <Show when={props.open}>
    <DatedItemForm {...props} />
  </Show>
);

const DatedItemForm: Component<Props> = (props) => {
  // Every opening starts from the item being edited, or from empty values.
  const form = createMemo(() =>
    createForm({
      schema: datedItemSchema(props.item?.date),
      initialInput: initialInput(props.item, props.currencies),
      validate: "change",
    }),
  );
  const loading = () => form().isSubmitting;

  return (
    <Form of={form()} onSubmit={(output) => props.onSubmit(output)}>
      <Modal
        open
        title={
          props.item
            ? `Editar ${props.item.name}`
            : `Agregar ${props.config.singular}`
        }
        onClose={props.onClose}
        loading={loading()}
        footer={
          <ModalFooter
            submitLabel={props.item ? "Guardar" : "Crear"}
            loading={loading()}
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
              label="Nombre"
            />
          )}
        </Field>

        <Field of={form()} path={["hintText"]}>
          {(field) => (
            <Input
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              label="Texto de ayuda"
            />
          )}
        </Field>

        <Field of={form()} path={["date"]}>
          {(field) => (
            <DatePicker
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              label="Fecha"
              minDate={dayjs().subtract(1, "year")}
              maxDate={dayjs().add(1, "year")}
              required
              withTime={props.config.withTime}
            />
          )}
        </Field>

        <h2 class="subtitle">Precios</h2>

        <FieldArray of={form()} path={["prices"]}>
          {(prices) => (
            <For each={prices.items}>
              {(_, index) => (
                <Field of={form()} path={["prices", index()]}>
                  {(field) => (
                    <MoneyInput
                      {...field.props}
                      value={field.input}
                      error={field.errors?.[0]}
                      edited={field.isEdited}
                      submitted={form().isSubmitted}
                      required
                      label={`Precio (${props.currencies[index()]?.displayName})`}
                    />
                  )}
                </Field>
              )}
            </For>
          )}
        </FieldArray>
      </Modal>
    </Form>
  );
};
