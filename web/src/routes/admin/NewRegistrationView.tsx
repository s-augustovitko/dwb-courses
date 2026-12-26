import { useNavigate } from "@solidjs/router";
import {
  action,
  type Component,
  createMemo,
  createSignal,
  Errored,
  Loading,
  Show,
} from "solid-js";
import { Select } from "~/components/global";
import { AccessDenied, AdminWrapper, LinesSkeleton } from "~/components/layout";
import {
  AudiencePicker,
  audienceOptions,
  fetchCountries,
  fetchPublicForm,
  fetchPublicForms,
  RegistrationFields,
} from "~/components/registration";
import type {
  Audience,
  PublicCountry,
  PublicForm,
  StaffRegistration,
} from "~/models";
import { useNotifications, useSession } from "~/stores";
import { Method, request, runAction } from "~/utils";

const AdminNewRegistrationView: Component = () => {
  const { canWrite } = useSession();

  return (
    <Show
      when={canWrite()}
      fallback={<AccessDenied title="Nueva inscripción" />}
    >
      <NewRegistrationContent />
    </Show>
  );
};

export default AdminNewRegistrationView;

const NewRegistrationContent: Component = () => {
  const navigate = useNavigate();
  const notifications = useNotifications();

  const forms = createMemo(fetchPublicForms);
  const countries = createMemo(fetchCountries);

  const [formId, setFormId] = createSignal("");
  // Undefined until a form is chosen.
  const form = createMemo(() =>
    formId() ? fetchPublicForm(formId()) : undefined,
  );

  // The registration's page needs its order id, so creating waits for the API.
  const createRegistration = action(function* (
    payload: Record<string, unknown>,
  ) {
    const created: StaffRegistration = yield request<StaffRegistration>(
      "registration",
      Method.POST,
      { body: payload },
    );
    return created;
  });

  function handleSubmit(payload: Record<string, unknown>) {
    return runAction({
      action: () => createRegistration(payload),
      notify: notifications,
      onSuccess: (created) =>
        navigate(`/admin/registrations/${created.orderId}`),
      conflictMessage: "Ya existe una inscripción activa con este documento.",
    }).then(() => undefined);
  }

  return (
    <AdminWrapper title="Nueva inscripción" previous="/admin/registrations">
      <Select
        name="newRegistrationForm"
        label="Formulario"
        options={[
          { value: "", label: "Selecciona un formulario" },
          ...forms().map((item) => ({ value: item.id, label: item.title })),
        ]}
        value={formId()}
        onChange={(e) => setFormId(e.currentTarget.value)}
      />

      <Errored fallback={<FormLoadError />}>
        <Loading on={formId()} fallback={<LinesSkeleton lines={6} />}>
          <Show when={form()} keyed>
            {(current) => (
              <FormRegistration
                form={current}
                countries={countries()}
                onSubmit={handleSubmit}
              />
            )}
          </Show>
        </Loading>
      </Errored>
    </AdminWrapper>
  );
};

const FormLoadError: Component = () => (
  <p class="has-text-danger">
    No se pudo cargar el formulario. Intenta elegirlo de nuevo.
  </p>
);

type FormRegistrationProps = {
  form: PublicForm;
  countries: PublicCountry[];
  onSubmit: (payload: Record<string, unknown>) => Promise<void>;
};

/** The chosen form: its audience (asked only when it has two), then the registration fields. */
const FormRegistration: Component<FormRegistrationProps> = (props) => {
  const [picked, setPicked] = createSignal<Audience | null>(null);

  const audiences = () => audienceOptions(props.form);
  const audience = () =>
    picked() ?? (audiences().length === 1 ? audiences()[0] : null);

  const unavailableText = () =>
    props.form.sessions.length === 0
      ? "Este formulario aún no tiene sesiones disponibles."
      : "Este formulario no tiene monedas disponibles.";

  return (
    <Show
      when={audiences().length > 0 && props.form.sessions.length > 0}
      fallback={<p>{unavailableText()}</p>}
    >
      <Show
        when={audience()}
        fallback={<AudiencePicker form={props.form} onPick={setPicked} />}
      >
        {(chosen) => (
          <RegistrationFields
            form={props.form}
            countries={props.countries}
            audience={chosen()}
            submitLabel="Crear inscripción"
            showOverrides
            onSubmit={props.onSubmit}
          />
        )}
      </Show>
    </Show>
  );
};
