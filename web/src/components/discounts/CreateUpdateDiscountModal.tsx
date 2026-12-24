import {
  createForm,
  Field,
  FieldArray,
  Form,
  getInput,
} from "@formisch/solid/v2";
import dayjs from "dayjs";
import { type Component, createMemo, For, Show } from "solid-js";
import {
  DatePicker,
  Input,
  Modal,
  ModalFooter,
  MoneyInput,
  Select,
} from "~/components/global";
import { type CurrencyRef, type Discount, discountTypeOptions } from "~/models";
import { priceInputs } from "~/utils";
import {
  type CreateUpdateDiscountSchema,
  discountSchema,
} from "./discountSchema";

type Props = {
  open: boolean;
  discount: Discount | null;
  currencies: CurrencyRef[];

  onClose: () => void;
  onSubmit: (
    values: CreateUpdateDiscountSchema,
  ) => Promise<unknown> | undefined;
};

const initialInput = (
  discount: Discount | null,
  currencies: CurrencyRef[],
) => ({
  discountType: discount?.discountType ?? "ALL_SESSIONS",
  name: discount?.name ?? "",
  hintText: discount?.hintText ?? "",
  cutoffDate: discount?.cutoffDate ?? "",
  prices: priceInputs(currencies, discount),
});

export const CreateUpdateDiscountModal: Component<Props> = (props) => (
  <Show when={props.open}>
    <DiscountForm {...props} />
  </Show>
);

const DiscountForm: Component<Props> = (props) => {
  // Every opening starts from the discount being edited, or from the defaults.
  const form = createMemo(() =>
    createForm({
      schema: discountSchema(() => props.discount?.cutoffDate ?? ""),
      initialInput: initialInput(props.discount, props.currencies),
      validate: "change",
    }),
  );
  const loading = () => form().isSubmitting;
  const discountType = () => getInput(form(), { path: ["discountType"] });

  return (
    <Form of={form()} onSubmit={(output) => props.onSubmit(output)}>
      <Modal
        open
        title={
          props.discount ? `Editar ${props.discount.name}` : "Agregar descuento"
        }
        onClose={props.onClose}
        loading={loading()}
        footer={
          <ModalFooter
            submitLabel={props.discount ? "Guardar" : "Crear"}
            loading={loading()}
            onCancel={props.onClose}
          />
        }
      >
        <Field of={form()} path={["discountType"]}>
          {(field) => (
            <Select
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              label="Tipo de descuento"
              options={discountTypeOptions}
              required
            />
          )}
        </Field>

        <Field of={form()} path={["name"]}>
          {(field) => (
            <Input
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              label="Nombre"
              required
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

        <Show when={discountType() === "EARLY_BIRD"}>
          <Field of={form()} path={["cutoffDate"]}>
            {(field) => (
              <DatePicker
                {...field.props}
                value={field.input}
                error={field.errors?.[0]}
                edited={field.isEdited}
                submitted={form().isSubmitted}
                label="Fecha límite"
                minDate={dayjs()}
                maxDate={dayjs().add(1, "year")}
                required
                withTime
              />
            )}
          </Field>
        </Show>

        <Show when={discountType() !== "MEALS_INCLUDED"}>
          <h2 class="subtitle">Monto a descontar</h2>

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
                        label={`Monto (${props.currencies[index()]?.displayName})`}
                        required
                      />
                    )}
                  </Field>
                )}
              </For>
            )}
          </FieldArray>
        </Show>
      </Modal>
    </Form>
  );
};
