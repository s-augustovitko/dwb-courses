import { Field, type FormStore } from "@formisch/solid/v2";
import type { Component } from "solid-js";
import { Input, Select, type SelectOption } from "~/components/global";
import { DigitsInput } from "./PersonInputs";
import type { PersonSchema } from "./validation";

export const EmergencyContactFields: Component<{
  of: FormStore<PersonSchema>;
  countries: SelectOption[];
}> = (props) => (
  <>
    <h2 class="title is-5 mt-5">Contacto de emergencia</h2>
    <Field of={props.of} path={["emergencyContactName"]}>
      {(field) => (
        <Input
          {...field.props}
          value={field.input}
          error={field.errors?.[0]}
          edited={field.isEdited}
          submitted={props.of.isSubmitted}
          label="Nombre (opcional)"
          autocomplete="off"
        />
      )}
    </Field>
    <div class="field grid is-col-min-10">
      <div class="cell">
        <Field of={props.of} path={["emergencyContactCountryCode"]}>
          {(field) => (
            <Select
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={props.of.isSubmitted}
              label="País (código)"
              autocomplete="off"
              options={props.countries}
            />
          )}
        </Field>
      </div>
      <div class="cell">
        <Field of={props.of} path={["emergencyContactPhone"]}>
          {(field) => (
            <DigitsInput
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              edited={field.isEdited}
              submitted={props.of.isSubmitted}
              label="Teléfono (opcional)"
              autocomplete="off"
            />
          )}
        </Field>
      </div>
    </div>
    <Field of={props.of} path={["emergencyContactEmail"]}>
      {(field) => (
        <Input
          {...field.props}
          value={field.input}
          error={field.errors?.[0]}
          edited={field.isEdited}
          submitted={props.of.isSubmitted}
          label="Correo (opcional)"
          autocomplete="off"
          type="email"
          inputmode="email"
        />
      )}
    </Field>
  </>
);
