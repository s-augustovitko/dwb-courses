import { createRouter, memoryHistory } from "@solidjs/router";
import { render, screen, waitFor } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { Loading } from "solid-js";
import { describe, expect, it, vi } from "vitest";
import { Toast } from "~/components/layout";
import type { PublicForm } from "~/models";
import { NotificationProvider, SessionProvider } from "~/stores";
import { captureArtifact } from "~/test/diagnostics";
import { ApiError, Method, request } from "~/utils/api";
import AdminNewRegistrationView from "./NewRegistrationView";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

const FORM: PublicForm = {
  id: "f1",
  title: "Curso de Meditación de Verano",
  description: "",
  showArrivalAndDeparture: false,
  showInsurance: false,
  showEmergencyContact: false,
  disableSessionSelection: true,
  disableMealSelection: true,
  disableDonation: true,
  maxDonationCents: 1_000_000,
  currencies: [
    { code: "PEN", displayName: "Soles (S/)", isDefault: true },
    { code: "USD", displayName: "Dólares (US$)", isDefault: false },
  ],
  idTypes: [{ id: "dni", label: "DNI", allowLetters: false, maxLen: 8 }],
  sessions: [
    {
      id: "s1",
      name: "Sesión de apertura",
      hintText: "",
      date: "2026-07-10T15:00:00Z",
      prices: [
        { currencyCode: "PEN", amountCents: 10000 },
        { currencyCode: "USD", amountCents: 3000 },
      ],
    },
  ],
  meals: [],
  discounts: [],
};
const LOCAL_ONLY: PublicForm = {
  ...FORM,
  id: "f2",
  title: "Retiro local",
  currencies: [FORM.currencies[0]],
};
const NO_CURRENCY: PublicForm = {
  ...FORM,
  id: "f3",
  title: "Sin monedas",
  currencies: [],
};
const PICK_SESSIONS: PublicForm = {
  ...LOCAL_ONLY,
  id: "f5",
  title: "Sesiones a elegir",
  disableSessionSelection: false,
  sessions: [
    FORM.sessions[0],
    { ...FORM.sessions[0], id: "s2", name: "Sesión de cierre" },
  ],
};
const NO_SESSIONS: PublicForm = {
  ...FORM,
  id: "f6",
  title: "Sin sesiones",
  sessions: [],
};
const FORMS = [FORM, LOCAL_ONLY, NO_CURRENCY, PICK_SESSIONS, NO_SESSIONS];
const BROKEN = "f4";

type Handler = (body?: Record<string, unknown>) => Promise<unknown>;

function renderView(
  handlers: Record<string, Handler> = {},
  permissions = ["READ", "WRITE"],
) {
  vi.mocked(request).mockImplementation((path, method, { body } = {}) => {
    if (path === "auth/validate") {
      return Promise.resolve({ id: "u1", permissions });
    }
    const handler = handlers[`${method} ${path}`];
    if (handler) return handler(body);
    if (path === "public/form") {
      return Promise.resolve(
        FORMS.map(({ id, title }) => ({ id, title })).concat({
          id: BROKEN,
          title: "Roto",
        }),
      );
    }
    if (path === `public/form/${BROKEN}`)
      return Promise.reject(new ApiError("UNEXPECTED"));
    const form = FORMS.find((f) => path === `public/form/${f.id}`);
    if (form) return Promise.resolve(form);
    if (path === "public/country") {
      return Promise.resolve([{ name: "Perú", dialCode: "+51", code: "PE" }]);
    }
    return Promise.resolve(null);
  });

  const Router = createRouter({
    routes: [
      { path: "/admin/registrations/new", component: AdminNewRegistrationView },
      { path: "/admin/registrations/:id", component: () => <p>Detalle</p> },
    ],
    history: memoryHistory("/admin/registrations/new"),
  });
  render(() => (
    <NotificationProvider>
      <SessionProvider>
        <Toast />
        <Loading fallback={<p>Cargando</p>}>
          <Router />
        </Loading>
      </SessionProvider>
    </NotificationProvider>
  ));
}

async function fillAndConfirm() {
  await fillPerson();
  await confirm();
}

const chooseForm = async (id: string) =>
  userEvent.selectOptions(await screen.findByLabelText("Formulario"), id);

async function fillPerson() {
  await userEvent.type(await screen.findByLabelText(/Nombres/), "Ana");
  await userEvent.type(screen.getByLabelText(/Apellidos/), "Quispe");
  await userEvent.selectOptions(
    screen.getByLabelText(/Tipo de documento/),
    "dni",
  );
  await userEvent.type(
    screen.getByLabelText(/Número de documento/),
    "12345678",
  );
  await userEvent.type(
    screen.getByLabelText(/Correo electrónico/),
    "ana@example.com",
  );
  await userEvent.type(screen.getByLabelText(/^Teléfono/), "987654321");
}

async function confirm() {
  await userEvent.click(
    screen.getByRole("button", { name: "Revisar inscripción" }),
  );
  await userEvent.click(
    await screen.findByRole("button", { name: "Crear inscripción" }),
  );
}

describe("AdminNewRegistrationView", () => {
  it("is only for staff who can write", async () => {
    renderView({}, ["READ"]);

    expect(
      await screen.findByText("No tienes acceso a esta sección"),
    ).toBeInTheDocument();
  });

  it.each([
    { name: "two audiences ask which one", form: FORM.id, want: "Extranjero" },
    {
      name: "one audience goes straight to the fields",
      form: LOCAL_ONLY.id,
      want: "Revisar inscripción",
    },
    {
      name: "no currency explains it",
      form: NO_CURRENCY.id,
      want: "Este formulario no tiene monedas disponibles.",
    },
    {
      name: "no session explains it",
      form: NO_SESSIONS.id,
      want: "Este formulario aún no tiene sesiones disponibles.",
    },
    {
      name: "a form that fails to load",
      form: BROKEN,
      want: "No se pudo cargar el formulario. Intenta elegirlo de nuevo.",
    },
  ])("shows the chosen form: $name", async ({ form, want }) => {
    renderView();

    await chooseForm(form);

    expect(await screen.findByText(want)).toBeInTheDocument();
  });

  it("shows another form after one failed to load", async () => {
    renderView();
    await chooseForm(BROKEN);
    await screen.findByText(
      "No se pudo cargar el formulario. Intenta elegirlo de nuevo.",
    );

    await chooseForm(LOCAL_ONLY.id);

    expect(
      await screen.findByRole("button", { name: "Revisar inscripción" }),
    ).toBeInTheDocument();
    expect(
      screen.queryByText(/No se pudo cargar el formulario/),
    ).not.toBeInTheDocument();
  });

  it("asks the audience again when another form is chosen", async () => {
    renderView();
    await chooseForm(FORM.id);
    await userEvent.click(await screen.findByRole("button", { name: /Local/ }));
    expect(await screen.findByLabelText(/Nombres/)).toBeInTheDocument();

    await chooseForm(LOCAL_ONLY.id);
    await chooseForm(FORM.id);

    expect(
      await screen.findByRole("button", { name: /Extranjero/ }),
    ).toBeInTheDocument();
  });

  it("creates the registration and opens it", async () => {
    renderView({
      "POST registration": () => Promise.resolve({ orderId: "o9" }),
    });
    await chooseForm(LOCAL_ONLY.id);

    await fillAndConfirm();

    expect(await screen.findByText("Detalle")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("registration", Method.POST, {
      body: expect.objectContaining({
        formId: LOCAL_ONLY.id,
        audience: "LOCAL",
        currencyCode: "PEN",
        documentNumber: "12345678",
      }),
    });
  });

  it("ignores an invalid price typed for a session unselected again", async () => {
    renderView({
      "POST registration": () => Promise.resolve({ orderId: "o9" }),
    });
    await chooseForm(PICK_SESSIONS.id);
    await fillPerson();
    await userEvent.selectOptions(
      screen.getByLabelText(/Sesiones/),
      "Por sesión",
    );
    await userEvent.click(
      screen.getByRole("checkbox", { name: /Sesión de apertura/ }),
    );
    await userEvent.click(
      screen.getByRole("checkbox", { name: /Sesión de cierre/ }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: /Editar precio por sesión/ }),
    );
    await userEvent.type(
      screen.getByRole("textbox", { name: /^Sesión de cierre/ }),
      "9999999",
    );
    await userEvent.click(
      screen.getByRole("checkbox", { name: /Sesión de cierre/ }),
    );

    await confirm();

    expect(await screen.findByText("Detalle")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("registration", Method.POST, {
      body: expect.objectContaining({ sessionIds: ["s1"], overrides: [] }),
    });
  });

  it("explains a document that already has an active registration", async () => {
    renderView({
      "POST registration": () => Promise.reject(new ApiError("CONFLICT")),
    });
    await chooseForm(LOCAL_ONLY.id);

    await fillAndConfirm();

    expect(
      await screen.findByText(
        "Ya existe una inscripción activa con este documento.",
      ),
    ).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Crear inscripción" }),
    ).toBeEnabled();
  });

  it("loads and picks forms without reactivity diagnostics", async () => {
    const { artifact } = await captureArtifact(
      async () => {
        renderView();
        await chooseForm(FORM.id);
        await userEvent.click(
          await screen.findByRole("button", { name: /Local/ }),
        );
        await screen.findByLabelText(/Nombres/);
        await chooseForm(LOCAL_ONLY.id);
        await waitFor(() =>
          expect(
            screen.queryByRole("button", { name: /Extranjero/ }),
          ).not.toBeInTheDocument(),
        );
        await screen.findByLabelText(/Nombres/);
      },
      { scenario: "new-registration-pick-form" },
    );

    expect(artifact).toHaveNoDiagnostics();
  });
});
