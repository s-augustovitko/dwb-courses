import { createForm, Field, Form } from "@formisch/solid/v2";
import { action, type Component } from "solid-js";
import * as v from "valibot";
import { BusyButton, Input } from "~/components/global";
import { useNotifications } from "~/stores";
import {
  emailField,
  Method,
  maxCodePoints,
  REQUIRED,
  request,
  runAction,
  singleLine,
  usePageTitle,
} from "~/utils";

type Props = {
  onSuccess: () => void;
};

export const LoginForm: Component<Props> = (props) => {
  const notifications = useNotifications();
  usePageTitle(() => "Iniciar sesión");

  const form = createForm({
    schema: loginFormSchema,
    initialInput: { email: "", password: "" },
    validate: "change",
  });
  const loading = () => form.isSubmitting;
  const logIn = action(function* (values: LoginFormSchema) {
    yield request<null>("auth/login", Method.POST, { body: values });
  });

  const handleSubmit = (values: LoginFormSchema) =>
    runAction({
      action: () => logIn(values),
      notify: notifications,
      onSuccess: props.onSuccess,
    });

  return (
    <div class="card container is-max-tablet">
      <div class="card-content">
        <h1 class="title">Administración</h1>
        <p class="subtitle">Iniciar sesión</p>

        <Form of={form} onSubmit={handleSubmit}>
          <Field of={form} path={["email"]}>
            {(field) => (
              <Input
                {...field.props}
                value={field.input}
                error={field.errors?.[0]}
                edited={field.isEdited}
                submitted={form.isSubmitted}
                required
                label="Correo"
                type="email"
                inputmode="email"
                autocomplete="username"
              />
            )}
          </Field>

          <Field of={form} path={["password"]}>
            {(field) => (
              <Input
                {...field.props}
                value={field.input}
                error={field.errors?.[0]}
                edited={field.isEdited}
                submitted={form.isSubmitted}
                required
                label="Contraseña"
                type="password"
                autocomplete="current-password"
              />
            )}
          </Field>

          <div class="field">
            <BusyButton
              class={[
                "button is-primary is-fullwidth",
                { "is-loading": loading() },
              ]}
              type="submit"
              busy={loading()}
            >
              Iniciar sesión
            </BusyButton>
          </div>
        </Form>
      </div>
    </div>
  );
};

const loginFormSchema = v.object({
  email: emailField(),
  password: v.pipe(
    v.string(),
    v.nonEmpty(REQUIRED),
    maxCodePoints(254),
    singleLine(),
  ),
});

type LoginFormSchema = v.InferOutput<typeof loginFormSchema>;
