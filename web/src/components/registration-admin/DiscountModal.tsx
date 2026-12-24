import { createForm, Field, Form, getInput } from "@formisch/solid/v2";
import { type Component, createMemo, Errored, Loading, Show } from "solid-js";
import * as v from "valibot";
import { Modal, ModalFooter, MoneyInput, Select } from "~/components/global";
import { ModalPlaceholder } from "~/components/layout";
import { sumCents } from "~/components/registration";
import type { Discount, StaffRegistration } from "~/models";
import {
  amountField,
  errorText,
  formatCents,
  MAX_CENTS,
  Method,
  moneyError,
  parseMoneyToCents,
} from "~/utils";
import { fetchManualDiscounts } from "./requests";
import { type ActionProps, sameRegistration } from "./types";

/** The server refuses manual discounts that would eat the donation. */
const maxDiscountCents = (reg: StaffRegistration) =>
  Math.max(
    sumCents(reg.sessions) + sumCents(reg.meals) - sumCents(reg.discounts),
    0,
  );

const catalogPrice = (
  discounts: Discount[],
  discountId: string,
  currencyCode: string,
) =>
  discounts
    .find((item) => item.id === discountId)
    ?.prices.find((price) => price.currencyCode === currencyCode);

const discountSchema = (reg: StaffRegistration, discounts: Discount[]) => {
  const roomCents = maxDiscountCents(reg);
  const catalogCents = (discountId: string) =>
    catalogPrice(discounts, discountId, reg.currencyCode)?.amountCents;

  return v.pipe(
    v.object({
      discountId: v.pipe(v.string(), v.nonEmpty("Selecciona un descuento")),
      amount: amountField({
        maxCents: MAX_CENTS,
        maxMessage: moneyError(MAX_CENTS),
        optional: true,
      }),
    }),

    v.forward(
      v.partialCheck(
        [["discountId"], ["amount"]],
        (input) =>
          input.amount !== "" || catalogCents(input.discountId) !== undefined,
        `Este descuento no tiene precio en ${reg.currencyCode}; escribe el monto`,
      ),
      ["amount"],
    ),

    v.forward(
      v.partialCheck(
        [["discountId"], ["amount"]],
        (input) =>
          (input.amount
            ? (parseMoneyToCents(input.amount) ?? 0)
            : (catalogCents(input.discountId) ?? 0)) <= roomCents,
        `No puede superar lo que queda por descontar de sesiones y comidas (${formatCents(reg.currencyCode, roomCents)})`,
      ),
      ["amount"],
    ),
  );
};

export const DiscountModal: Component<ActionProps> = (props) => (
  <Show when={props.open}>
    <DiscountLoader {...props} />
  </Show>
);

const TITLE = "Agregar descuento";

const DiscountLoader: Component<ActionProps> = (props) => {
  const discounts = createMemo(() => fetchManualDiscounts(props.reg.formId));

  return (
    <Errored
      fallback={(err) => (
        <ModalPlaceholder
          title={TITLE}
          submitLabel="Agregar"
          lines={2}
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
            lines={2}
            onClose={props.onClose}
          />
        }
      >
        <Show when={discounts()}>
          {(loaded) => <DiscountForm {...props} discounts={loaded()} />}
        </Show>
      </Loading>
    </Errored>
  );
};

type FormProps = ActionProps & {
  discounts: Discount[];
};

const DiscountForm: Component<FormProps> = (props) => {
  // Built for the registration and its form's discounts as they are when the modal opens.
  const reg = createMemo(() => props.reg, { equals: sameRegistration });
  const form = createMemo(() =>
    createForm({
      schema: discountSchema(reg(), props.discounts),
      initialInput: { discountId: "", amount: "" },
      validate: "change",
    }),
  );

  const options = () => [
    { value: "", label: "Selecciona un descuento manual" },
    ...props.discounts.map((item) => ({ value: item.id, label: item.name })),
  ];

  const catalogHint = () => {
    const discountId = getInput(form(), { path: ["discountId"] });
    if (!discountId) return "Déjalo vacío para usar el precio del catálogo";
    const price = catalogPrice(
      props.discounts,
      discountId,
      props.reg.currencyCode,
    );
    return price
      ? `Si lo dejas vacío se usa ${formatCents(props.reg.currencyCode, price.amountCents)}`
      : `Sin precio de catálogo en ${props.reg.currencyCode}`;
  };

  function submit(output: { discountId: string; amount: string }) {
    const cents = output.amount ? parseMoneyToCents(output.amount) : null;
    return props.onSave("/discounts", Method.POST, {
      discountId: output.discountId,
      ...(cents === null ? {} : { amountCents: cents }),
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
        <Field of={form()} path={["discountId"]}>
          {(field) => (
            <Select
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              required
              label="Descuento"
              options={options()}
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
              label={`Monto (${props.reg.currencyCode}, opcional)`}
              hint={catalogHint()}
            />
          )}
        </Field>
      </Modal>
    </Form>
  );
};
