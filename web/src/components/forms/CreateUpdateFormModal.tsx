import { createForm, Field, Form } from "@formisch/solid/v2";
import { type Component, createMemo, Show, snapshot } from "solid-js";
import * as v from "valibot";
import {
  Input,
  Modal,
  ModalFooter,
  MultiSelect,
  type SelectOption,
  Switch,
  TextArea,
} from "~/components/global";
import type { Form as FormModel } from "~/models";
import { currencyCode, multilineText, requiredText } from "~/utils";

// Currencies and the enabled flag are only sent on create; afterwards they have their own
// endpoints, and a form may be left without currencies.
const formSchema = (minCurrencies: number) =>
  v.object({
    title: requiredText(200),
    description: multilineText(2000),

    showArrivalAndDeparture: v.boolean(),
    showInsurance: v.boolean(),
    showEmergencyContact: v.boolean(),

    disableSessionSelection: v.boolean(),
    disableMealSelection: v.boolean(),
    disableDonation: v.boolean(),

    isEnabled: v.boolean(),
    currencies: v.pipe(
      v.array(currencyCode()),
      v.minLength(minCurrencies, "Selecciona al menos una moneda"),
      v.maxLength(20, "Máximo 20 monedas"),
      v.check(
        (items) => new Set(items).size === items.length,
        "Las monedas no deben repetirse",
      ),
    ),
  });

export type CreateFormSchema = v.InferOutput<ReturnType<typeof formSchema>>;
export type UpdateFormSchema = Omit<
  CreateFormSchema,
  "isEnabled" | "currencies"
>;

const toUpdate = ({
  isEnabled: _isEnabled,
  currencies: _currencies,
  ...update
}: CreateFormSchema): UpdateFormSchema => update;

type Props = {
  open: boolean;
  currencyOptions: SelectOption[];
  onClose: () => void;
} & (
  | { form: null; onSubmit: (values: CreateFormSchema) => Promise<unknown> }
  | {
      form: FormModel;
      onSubmit: (values: UpdateFormSchema) => Promise<unknown>;
    }
);

const initialInput = (form: FormModel | null) => ({
  title: form?.title ?? "",
  description: form?.description ?? "",
  showArrivalAndDeparture: form?.showArrivalAndDeparture ?? false,
  showInsurance: form?.showInsurance ?? false,
  showEmergencyContact: form?.showEmergencyContact ?? false,
  disableSessionSelection: form?.disableSessionSelection ?? false,
  disableMealSelection: form?.disableMealSelection ?? false,
  disableDonation: form?.disableDonation ?? false,
  isEnabled: form?.isEnabled ?? true,
  currencies: form?.currencies.map((currency) => currency.code) ?? [],
});

export const CreateUpdateFormModal: Component<Props> = (props) => (
  <Show when={props.open}>
    <FormDetailsForm {...props} />
  </Show>
);

const FormDetailsForm: Component<Props> = (props) => {
  // The form as it is when the modal opens: a reload meanwhile keeps the text typed.
  const saved = createMemo(() => props.form && snapshot(props.form), {
    equals: (a, b) => a?.id === b?.id,
  });
  const form = createMemo(() =>
    createForm({
      schema: formSchema(saved() ? 0 : 1),
      initialInput: initialInput(saved()),
      validate: "change",
    }),
  );
  const loading = () => form().isSubmitting;

  const handleSubmit = (output: CreateFormSchema) =>
    props.form === null
      ? props.onSubmit(output)
      : props.onSubmit(toUpdate(output));

  return (
    <Form of={form()} onSubmit={handleSubmit}>
      <Modal
        open
        title={props.form ? `Editar ${props.form.title}` : "Crear formulario"}
        onClose={props.onClose}
        loading={loading()}
        footer={
          <ModalFooter
            submitLabel={props.form ? "Guardar" : "Crear"}
            loading={loading()}
            onCancel={props.onClose}
          />
        }
      >
        <Show when={!props.form}>
          <Field of={form()} path={["isEnabled"]}>
            {(field) => (
              <Switch
                {...field.props}
                checked={field.input}
                error={field.errors?.[0]}
                edited={field.isEdited}
                submitted={form().isSubmitted}
                color="success"
                label="Crear formulario como activo"
              />
            )}
          </Field>
        </Show>

        <Field of={form()} path={["title"]}>
          {(field) => (
            <Input
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              required
              label="Título"
            />
          )}
        </Field>

        <Field of={form()} path={["description"]}>
          {(field) => (
            <TextArea
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              label="Descripción"
            />
          )}
        </Field>

        <Show when={!props.form}>
          <Field of={form()} path={["currencies"]}>
            {(field) => (
              <MultiSelect
                {...field.props}
                value={field.input}
                error={field.errors?.[0]}
                edited={field.isEdited}
                submitted={form().isSubmitted}
                required
                label="Monedas"
                options={props.currencyOptions}
              />
            )}
          </Field>
        </Show>

        <h2 class="subtitle">Opciones avanzadas</h2>

        <Field of={form()} path={["disableSessionSelection"]}>
          {(field) => (
            <Switch
              {...field.props}
              checked={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              color="danger"
              label="Deshabilitar selección de sesiones"
            />
          )}
        </Field>

        <Field of={form()} path={["disableMealSelection"]}>
          {(field) => (
            <Switch
              {...field.props}
              checked={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              color="danger"
              label="Deshabilitar selección de comidas"
            />
          )}
        </Field>

        <Field of={form()} path={["disableDonation"]}>
          {(field) => (
            <Switch
              {...field.props}
              checked={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              color="danger"
              label="Deshabilitar donaciones"
            />
          )}
        </Field>

        <h2 class="subtitle">Cursos internacionales</h2>

        <Field of={form()} path={["showArrivalAndDeparture"]}>
          {(field) => (
            <Switch
              {...field.props}
              checked={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              label="Mostrar campo de fechas de llegada y partida"
            />
          )}
        </Field>

        <Field of={form()} path={["showInsurance"]}>
          {(field) => (
            <Switch
              {...field.props}
              checked={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              label="Mostrar campos de seguro"
            />
          )}
        </Field>

        <Field of={form()} path={["showEmergencyContact"]}>
          {(field) => (
            <Switch
              {...field.props}
              checked={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={form().isSubmitted}
              label="Mostrar campos de contacto de emergencia"
            />
          )}
        </Field>
      </Modal>
    </Form>
  );
};
