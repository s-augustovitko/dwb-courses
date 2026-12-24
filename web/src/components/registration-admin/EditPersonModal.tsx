import { createForm, Form } from "@formisch/solid/v2";
import { type Component, createMemo, Errored, Loading, Show } from "solid-js";
import { Modal, ModalFooter } from "~/components/global";
import { ModalPlaceholder } from "~/components/layout";
import {
  buildPersonPayload,
  DEFAULT_DIAL_CODE,
  fetchCountries,
  PersonFields,
  personSchema,
} from "~/components/registration";
import type { FormFields, PublicCountry, StaffRegistration } from "~/models";
import { dateToDateInput, errorText, Method } from "~/utils";
import { fetchStaffForm } from "./staffForm";
import { type ActionProps, sameRegistration } from "./types";

const TITLE = "Editar datos";

const personInput = (reg: StaffRegistration) => ({
  idTypeId: reg.idTypeId,
  documentNumber: reg.documentNumber,
  firstName: reg.firstName,
  lastName: reg.lastName,
  countryCode: reg.countryCode,
  phoneNumber: reg.phoneNumber,
  email: reg.email,
  arrivalDate: dateToDateInput(reg.arrivalDate),
  departureDate: dateToDateInput(reg.departureDate),
  insuranceProvider: reg.insuranceProvider,
  insurancePolicyNumber: reg.insurancePolicyNumber,
  emergencyContactName: reg.emergencyContactName,
  emergencyContactPhone: reg.emergencyContactPhone,
  emergencyContactCountryCode:
    reg.emergencyContactCountryCode || DEFAULT_DIAL_CODE,
  emergencyContactEmail: reg.emergencyContactEmail,
});

export const EditPersonModal: Component<ActionProps> = (props) => (
  <Show when={props.open}>
    <EditPersonLoader {...props} />
  </Show>
);

const EditPersonLoader: Component<ActionProps> = (props) => {
  const staffForm = createMemo(() => fetchStaffForm(props.reg.formId));
  const countries = createMemo(() => fetchCountries());

  return (
    <Errored
      fallback={(err) => (
        <ModalPlaceholder
          title={TITLE}
          submitLabel="Guardar"
          lines={6}
          error={errorText(err())}
          onClose={props.onClose}
        />
      )}
    >
      <Loading
        fallback={
          <ModalPlaceholder
            title={TITLE}
            submitLabel="Guardar"
            lines={6}
            onClose={props.onClose}
          />
        }
      >
        <Show when={staffForm()}>
          {(loaded) => (
            <PersonForm
              {...props}
              staffForm={loaded()}
              countries={countries()}
            />
          )}
        </Show>
      </Loading>
    </Errored>
  );
};

type FormProps = ActionProps & {
  staffForm: FormFields;
  countries: PublicCountry[];
};

const PersonForm: Component<FormProps> = (props) => {
  // Built for the registration as it is when the modal opens. Its saved travel dates stay
  // valid even outside the window.
  const reg = createMemo(() => props.reg, { equals: sameRegistration });
  const form = createMemo(() =>
    createForm({
      schema: personSchema(props.staffForm, {
        arrivalDate: dateToDateInput(reg().arrivalDate),
        departureDate: dateToDateInput(reg().departureDate),
      }),
      initialInput: personInput(reg()),
      validate: "change",
    }),
  );

  return (
    <Form
      of={form()}
      onSubmit={(person) =>
        props.onSave(
          "",
          Method.PATCH,
          buildPersonPayload(person, props.staffForm),
        )
      }
    >
      <Modal
        open
        title={TITLE}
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
        <PersonFields
          of={form()}
          form={props.staffForm}
          countries={props.countries}
          allowStoredDates
        />
      </Modal>
    </Form>
  );
};
