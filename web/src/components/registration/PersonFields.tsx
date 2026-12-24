import { Field, type FormStore } from "@formisch/solid/v2";
import { type Component, Show } from "solid-js";
import { DatePicker, Input, Select } from "~/components/global";
import type { FormFields, PublicCountry } from "~/models";
import { calendarDateToLocal } from "~/utils";
import { EmergencyContactFields } from "./EmergencyContactFields";
import { DigitsInput, UppercaseInput } from "./PersonInputs";
import { type PersonSchema, travelDateRange } from "./validation";

type Props = {
  of: FormStore<PersonSchema>;
  form: FormFields;
  countries: PublicCountry[];
  /** Set when staff edit a registration: its saved dates may lie outside the window. */
  allowStoredDates?: boolean;
  /** Lets the browser fill in the person's own data; staff type someone else's. */
  autofill?: boolean;
};

export const PersonFields: Component<Props> = (props) => {
  const dateRange = () => {
    if (props.allowStoredDates) return { min: undefined, max: undefined };
    const { min, max } = travelDateRange();
    return { min: calendarDateToLocal(min), max: calendarDateToLocal(max) };
  };

  const autocomplete = (token: string) => (props.autofill ? token : "off");

  const idTypeOptions = () => [
    { value: "", label: "Selecciona" },
    ...props.form.idTypes.map((idType) => ({
      value: idType.id,
      label: idType.label,
    })),
  ];

  const countryOptions = () =>
    props.countries.map((country) => ({
      value: country.dialCode,
      label: `${country.name} (${country.dialCode})`,
    }));

  return (
    <>
      <div class="field grid is-col-min-10">
        <div class="cell">
          <Field of={props.of} path={["firstName"]}>
            {(field) => (
              <Input
                {...field.props}
                value={field.input}
                error={field.errors?.[0]}
                edited={field.isEdited}
                submitted={props.of.isSubmitted}
                required
                label="Nombres"
                autocomplete={autocomplete("given-name")}
              />
            )}
          </Field>
        </div>
        <div class="cell">
          <Field of={props.of} path={["lastName"]}>
            {(field) => (
              <Input
                {...field.props}
                value={field.input}
                error={field.errors?.[0]}
                edited={field.isEdited}
                submitted={props.of.isSubmitted}
                required
                label="Apellidos"
                autocomplete={autocomplete("family-name")}
              />
            )}
          </Field>
        </div>
      </div>

      <div class="field grid is-col-min-10">
        <div class="cell">
          <Field of={props.of} path={["idTypeId"]}>
            {(field) => (
              <Select
                {...field.props}
                value={field.input}
                error={field.errors?.[0]}
                edited={field.isEdited}
                submitted={props.of.isSubmitted}
                required
                label="Tipo de documento"
                options={idTypeOptions()}
              />
            )}
          </Field>
        </div>
        <div class="cell">
          <Field of={props.of} path={["documentNumber"]}>
            {(field) => (
              <UppercaseInput
                {...field.props}
                value={field.input}
                error={field.errors?.[0]}
                edited={field.isEdited}
                submitted={props.of.isSubmitted}
                required
                label="Número de documento"
              />
            )}
          </Field>
        </div>
      </div>

      <Field of={props.of} path={["email"]}>
        {(field) => (
          <Input
            {...field.props}
            value={field.input}
            error={field.errors?.[0]}
            edited={field.isEdited}
            submitted={props.of.isSubmitted}
            required
            label="Correo electrónico"
            autocomplete={autocomplete("email")}
            type="email"
            inputmode="email"
          />
        )}
      </Field>

      <div class="field grid is-col-min-10">
        <div class="cell">
          <Field of={props.of} path={["countryCode"]}>
            {(field) => (
              <Select
                {...field.props}
                value={field.input}
                error={field.errors?.[0]}
                edited={field.isEdited}
                submitted={props.of.isSubmitted}
                required
                label="País (código)"
                autocomplete={autocomplete("tel-country-code")}
                options={countryOptions()}
              />
            )}
          </Field>
        </div>
        <div class="cell">
          <Field of={props.of} path={["phoneNumber"]}>
            {(field) => (
              <DigitsInput
                {...field.props}
                value={field.input}
                error={field.errors?.[0]}
                edited={field.isEdited}
                submitted={props.of.isSubmitted}
                required
                label="Teléfono"
                autocomplete={autocomplete("tel-national")}
              />
            )}
          </Field>
        </div>
      </div>

      <Show when={props.form.showArrivalAndDeparture}>
        <div class="field grid is-col-min-10">
          <div class="cell">
            <Field of={props.of} path={["arrivalDate"]}>
              {(field) => (
                <DatePicker
                  {...field.props}
                  value={field.input}
                  error={field.errors?.[0]}
                  edited={field.isEdited}
                  submitted={props.of.isSubmitted}
                  label="Fecha de llegada (opcional)"
                  minDate={dateRange().min}
                  maxDate={dateRange().max}
                />
              )}
            </Field>
          </div>
          <div class="cell">
            <Field of={props.of} path={["departureDate"]}>
              {(field) => (
                <DatePicker
                  {...field.props}
                  value={field.input}
                  error={field.errors?.[0]}
                  edited={field.isEdited}
                  submitted={props.of.isSubmitted}
                  label="Fecha de salida (opcional)"
                  minDate={dateRange().min}
                  maxDate={dateRange().max}
                />
              )}
            </Field>
          </div>
        </div>
      </Show>

      <Show when={props.form.showInsurance}>
        <div class="field grid is-col-min-10">
          <div class="cell">
            <Field of={props.of} path={["insuranceProvider"]}>
              {(field) => (
                <Input
                  {...field.props}
                  value={field.input}
                  error={field.errors?.[0]}
                  edited={field.isEdited}
                  submitted={props.of.isSubmitted}
                  label="Seguro médico (opcional)"
                />
              )}
            </Field>
          </div>
          <div class="cell">
            <Field of={props.of} path={["insurancePolicyNumber"]}>
              {(field) => (
                <Input
                  {...field.props}
                  value={field.input}
                  error={field.errors?.[0]}
                  edited={field.isEdited}
                  submitted={props.of.isSubmitted}
                  label="Número de póliza (opcional)"
                />
              )}
            </Field>
          </div>
        </div>
      </Show>

      <Show when={props.form.showEmergencyContact}>
        <EmergencyContactFields of={props.of} countries={countryOptions()} />
      </Show>
    </>
  );
};
