import { useNavigate, useParams } from "@solidjs/router";
import {
  action,
  type Component,
  createMemo,
  createSignal,
  Show,
} from "solid-js";
import { BackButton } from "~/components/layout";
import {
  AudiencePicker,
  audienceOptions,
  fetchCountries,
  fetchPublicForm,
  RegistrationFields,
} from "~/components/registration";
import type {
  Audience,
  CreateRegistrationResponse,
  PublicCountry,
  PublicForm,
} from "~/models";
import { useNotifications } from "~/stores";
import {
  Method,
  request,
  runAction,
  undefinedIfNotFound,
  usePageTitle,
} from "~/utils";

const PublicFormView: Component = () => {
  const params = useParams<{ id: string }>();

  const form = createMemo(() =>
    fetchPublicForm(params.id).catch(undefinedIfNotFound),
  );
  const countries = createMemo(() => fetchCountries());

  return (
    <Show when={form()} fallback={<p>No se encontró el formulario.</p>}>
      {(current) => <FormContent form={current()} countries={countries()} />}
    </Show>
  );
};

export default PublicFormView;

const FormContent: Component<{
  form: PublicForm;
  countries: PublicCountry[];
}> = (props) => {
  const navigate = useNavigate();
  const notifications = useNotifications();
  usePageTitle(() => props.form.title);

  const [picked, setPicked] = createSignal<Audience | null>(null);
  const [reviewing, setReviewing] = createSignal(false);

  const audiences = () => audienceOptions(props.form);
  const audience = () =>
    picked() ?? (audiences().length === 1 ? audiences()[0] : null);

  // A registration needs a session unless the form hides sessions, in which case it needs a meal.
  const hasSelectableItems = () =>
    props.form.disableSessionSelection
      ? !props.form.disableMealSelection && props.form.meals.length > 0
      : props.form.sessions.length > 0;

  const available = () => audiences().length > 0 && hasSelectableItems();

  const unavailableText = () => {
    if (audiences().length === 0) {
      return "Este formulario no está disponible por ahora.";
    }
    if (props.form.disableSessionSelection && props.form.disableMealSelection) {
      return "Este formulario aún no tiene sesiones ni comidas disponibles.";
    }
    if (!props.form.disableSessionSelection) {
      return "Este formulario aún no tiene sesiones disponibles.";
    }
    return "Este formulario aún no tiene comidas disponibles.";
  };

  // The cart's page needs the new token, so registering waits for the API.
  const register = action(function* (payload: Record<string, unknown>) {
    const created: CreateRegistrationResponse =
      yield request<CreateRegistrationResponse>(
        "public/registration",
        Method.POST,
        {
          body: payload,
        },
      );
    return created;
  });

  async function handleSubmit(payload: Record<string, unknown>) {
    await runAction({
      action: () => register(payload),
      notify: notifications,
      onSuccess: (created) => navigate(`/registrations/${created.token}`),
      conflictMessage:
        "Ya existe una inscripción con este documento. Si es tuya, usa el enlace que te enviamos por correo o contacta al equipo organizador.",
    });
  }

  return (
    <div>
      <Show when={!reviewing()}>
        <BackButton
          href={picked() ? `/forms/${props.form.id}` : "/forms"}
          onSelect={picked() ? () => setPicked(null) : undefined}
          state={{ stay: true }}
        />
      </Show>

      <h1 class="title mb-2">{props.form.title}</h1>
      <Show when={props.form.description}>
        <p class="has-text-grey mb-5 wrap-anywhere keep-line-breaks">
          {props.form.description}
        </p>
      </Show>

      <Show when={available()} fallback={<p>{unavailableText()}</p>}>
        <Show
          when={audience()}
          fallback={<AudiencePicker form={props.form} onPick={setPicked} />}
        >
          {(current) => (
            <RegistrationFields
              form={props.form}
              countries={props.countries}
              audience={current()}
              submitLabel="Confirmar y continuar"
              requirePrivacyConsent
              autofill
              onSubmit={handleSubmit}
              onReviewChange={setReviewing}
            />
          )}
        </Show>
      </Show>
    </div>
  );
};
