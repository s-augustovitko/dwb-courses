import { createRouter, memoryHistory } from "@solidjs/router";
import { render, screen, waitFor } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { Loading } from "solid-js";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { Toast } from "~/components/layout";
import { TEST_CART, TEST_FORM } from "~/components/registration/testdata";
import type { PublicCountry, PublicForm } from "~/models";
import PublicLayout from "~/routes/PublicLayout";
import { NotificationProvider } from "~/stores";
import { captureArtifact } from "~/test/diagnostics";
import { ApiError, Method, request } from "~/utils/api";
import PublicFormView from "./FormView";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

const COUNTRIES: PublicCountry[] = [
  { name: "Perú", dialCode: "+51", code: "PE" },
  { name: "Estados Unidos", dialCode: "+1", code: "US" },
];

// Foreigners choose between dollars and euros; every session has a euro price.
const EURO_FORM: PublicForm = {
  ...TEST_FORM,
  currencies: [
    ...TEST_FORM.currencies,
    { code: "EUR", displayName: "Euros (€)", isDefault: false },
  ],
  sessions: TEST_FORM.sessions.map((session) => ({
    ...session,
    prices: [...session.prices, { currencyCode: "EUR", amountCents: 3000 }],
  })),
};

type Handler = (body?: Record<string, unknown>) => Promise<unknown>;

function renderView(
  handlers: Record<string, Handler> = {},
  form: PublicForm = TEST_FORM,
) {
  vi.mocked(request).mockImplementation((path, method, { body } = {}) => {
    const handler = handlers[`${method} ${path}`];
    if (handler) return handler(body);
    if (path === `public/form/${form.id}`) return Promise.resolve(form);
    if (path === "public/country") return Promise.resolve(COUNTRIES);
    return Promise.reject(new ApiError("NOT_FOUND"));
  });

  const Router = createRouter({
    routes: [
      {
        path: "/",
        component: PublicLayout,
        children: [
          { path: "/forms/:id", component: PublicFormView },
          {
            path: "/registrations/:token",
            component: () => <p>Página del carrito</p>,
          },
        ],
      },
    ],
    history: memoryHistory(`/forms/${form.id}`),
  });
  render(() => (
    <NotificationProvider>
      <Toast />
      <Loading fallback={<p>Cargando</p>}>
        <Router />
      </Loading>
    </NotificationProvider>
  ));
}

async function pickLocal() {
  await userEvent.click(await screen.findByRole("button", { name: /Local/ }));
}

async function fillPerson() {
  await userEvent.type(screen.getByLabelText(/Nombres/), "Ana María");
  await userEvent.type(screen.getByLabelText(/Apellidos/), "Quispe");
  await userEvent.selectOptions(
    screen.getByLabelText(/Tipo de documento/),
    "DNI",
  );
  await userEvent.type(
    screen.getByLabelText(/Número de documento/),
    "12345678",
  );
  await userEvent.type(
    screen.getByLabelText(/Correo electrónico/),
    "Ana@Example.com",
  );
  await userEvent.type(screen.getByLabelText(/Teléfono/), "987-654-321");
}

async function fillSelection() {
  await userEvent.selectOptions(
    screen.getByLabelText(/Sesiones/),
    "Todas las sesiones",
  );
  await userEvent.selectOptions(
    screen.getByLabelText(/Comidas/),
    "Sin comidas",
  );
}

async function review() {
  await userEvent.click(
    screen.getByRole("button", { name: "Revisar inscripción" }),
  );
}

const estimatedTotal = () =>
  screen.getByRole("row", { name: /^Total estimado/ });

describe("PublicFormView", () => {
  beforeEach(() => {
    // jsdom does not implement scrolling.
    vi.spyOn(window, "scrollTo").mockImplementation(() => undefined);
  });

  it.each([
    { name: "every session included", form: { disableSessionSelection: true } },
    {
      name: "every session and meal included",
      form: { disableSessionSelection: true, disableMealSelection: true },
    },
    {
      name: "every session included and no meals",
      form: { disableSessionSelection: true, meals: [] },
    },
    { name: "sessions to pick and no meals", form: { meals: [] } },
  ])("offers a form with $name", async ({ form }) => {
    renderView({}, { ...TEST_FORM, ...form });

    expect(
      await screen.findByRole("button", { name: /Local/ }),
    ).toBeInTheDocument();
  });

  it.each([
    {
      name: "without sessions to pick",
      form: { sessions: [] },
      want: "Este formulario aún no tiene sesiones disponibles.",
    },
    {
      name: "that includes every session but has none",
      form: { sessions: [], disableSessionSelection: true },
      want: "Este formulario aún no tiene sesiones disponibles.",
    },
    {
      name: "that includes every session but none has a price",
      form: {
        disableSessionSelection: true,
        sessions: TEST_FORM.sessions.map((s) => ({ ...s, prices: [] })),
      },
      want: "Este formulario no está disponible por ahora.",
    },
    {
      name: "without currencies",
      form: { currencies: [] },
      want: "Este formulario no está disponible por ahora.",
    },
  ])("does not offer a form $name", async ({ form, want }) => {
    renderView({}, { ...TEST_FORM, ...form });

    expect(await screen.findByText(want)).toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: /Local/ }),
    ).not.toBeInTheDocument();
  });

  it.each([
    { name: "first name", label: /Nombres/, want: "given-name" },
    { name: "last name", label: /Apellidos/, want: "family-name" },
    { name: "email", label: /Correo electrónico/, want: "email" },
    { name: "dial code", label: /País \(código\)/, want: "tel-country-code" },
    { name: "phone", label: /Teléfono/, want: "tel-national" },
  ])("lets the browser autofill the $name", async ({ label, want }) => {
    renderView();
    await pickLocal();

    expect(screen.getByLabelText(label)).toHaveAttribute("autocomplete", want);
  });

  it("names the group of sessions picked one by one", async () => {
    renderView();
    await pickLocal();

    await userEvent.selectOptions(
      screen.getByLabelText(/Sesiones/),
      "Por sesión",
    );

    expect(screen.getByRole("group", { name: "Sesiones" })).toBeInTheDocument();
  });

  it("announces that fields need a correction", async () => {
    renderView();
    await pickLocal();

    await review();

    const notice = screen.getByText("Revisa los campos marcados en rojo.");
    expect(notice.closest("[role=status]")).toBeInTheDocument();
  });

  it("asks for the audience, then shows the registration fields", async () => {
    renderView();

    expect(
      await screen.findByRole("heading", { name: TEST_FORM.title }),
    ).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /Extranjero/ })).toBeVisible();

    await pickLocal();

    expect(screen.getByLabelText(/Nombres/)).toBeInTheDocument();
    expect(screen.getByText("Soles (S/)")).toBeInTheDocument();
    expect(screen.getByText("Total estimado")).toBeInTheDocument();
  });

  it("says when the form does not exist", async () => {
    renderView({
      [`GET public/form/${TEST_FORM.id}`]: () =>
        Promise.reject(new ApiError("NOT_FOUND")),
    });

    expect(
      await screen.findByText("No se encontró el formulario."),
    ).toBeInTheDocument();
  });

  it("shows the red-fields line once an edited field is invalid, before submitting", async () => {
    renderView();
    await pickLocal();
    const email = screen.getByLabelText(/Correo electrónico/);

    await userEvent.type(email, "ana@example.com");
    await userEvent.tab();
    expect(
      screen.queryByText("Revisa los campos marcados en rojo."),
    ).not.toBeInTheDocument();

    await userEvent.clear(email);
    await userEvent.type(email, "ana");
    await userEvent.tab();
    expect(
      screen.getByText("Revisa los campos marcados en rojo."),
    ).toBeInTheDocument();
  });

  it("marks the missing fields in Spanish and sends nothing", async () => {
    renderView();
    await pickLocal();

    await review();

    expect(
      await screen.findByText("Revisa los campos marcados en rojo."),
    ).toBeInTheDocument();
    expect(screen.getByLabelText(/Nombres/)).toHaveAccessibleErrorMessage(
      "Este campo es requerido",
    );
    expect(screen.getByLabelText(/Teléfono/)).toHaveAccessibleErrorMessage(
      "Entre 6 y 15 dígitos",
    );
    expect(screen.getByLabelText(/Sesiones/)).toHaveAccessibleErrorMessage(
      "Este campo es requerido",
    );
    expect(screen.getByLabelText(/Nombres/)).toHaveFocus();
    expect(request).not.toHaveBeenCalledWith(
      "public/registration",
      Method.POST,
      { body: expect.anything() },
    );
  });

  it("validates the document against its type", async () => {
    renderView();
    await pickLocal();
    await fillPerson();
    const document = screen.getByLabelText(/Número de documento/);
    await userEvent.clear(document);
    await userEvent.type(document, "1234567");

    await review();

    expect(document).toHaveAccessibleErrorMessage("Exactamente 8 dígitos");
  });

  it("asks for the dietary preference once meals are chosen", async () => {
    renderView();
    await pickLocal();
    await fillPerson();
    await fillSelection();
    await userEvent.selectOptions(
      screen.getByLabelText(/Comidas/),
      "Todas las comidas",
    );

    await review();

    expect(
      await screen.findByText("Selecciona la preferencia de comida"),
    ).toBeInTheDocument();
  });

  // Days are the person's local calendar days; Lima puts each test session on its stated date.
  it("selects the sessions of the picked days", async () => {
    vi.stubEnv("TZ", "America/Lima");
    renderView();
    await pickLocal();

    await userEvent.selectOptions(
      screen.getByLabelText(/Sesiones/),
      "Por días",
    );
    await userEvent.click(screen.getByRole("checkbox", { name: /10 de jul/ }));

    expect(estimatedTotal()).toHaveTextContent("S/ 100.00");
  });

  // Switching the mode selects the sessions itself; that is not the person editing them.
  it.each([
    {
      name: "after switching to days and choosing the meals",
      act: () =>
        userEvent.selectOptions(
          screen.getByLabelText(/Comidas/),
          "Sin comidas",
        ),
      want: false,
    },
    { name: "after submitting", act: review, want: true },
    {
      name: "after unticking a day",
      act: async () => {
        const day = screen.getByRole("checkbox", { name: /10 de jul/ });
        await userEvent.click(day);
        await userEvent.click(day);
      },
      want: true,
    },
  ])("shows the missing sessions error $name: $want", async ({ act, want }) => {
    vi.stubEnv("TZ", "America/Lima");
    renderView();
    await pickLocal();
    const mode = screen.getByLabelText(/Sesiones/);
    await userEvent.selectOptions(mode, "Todas las sesiones");
    await userEvent.selectOptions(mode, "Por días");

    await act();

    await waitFor(() =>
      expect(
        Boolean(screen.queryByText("Selecciona al menos una sesión")),
      ).toBe(want),
    );
  });

  it("selects all sessions again in another currency", async () => {
    renderView({}, EURO_FORM);
    await userEvent.click(
      await screen.findByRole("button", { name: /Extranjero/ }),
    );
    await userEvent.selectOptions(
      screen.getByLabelText(/Sesiones/),
      "Todas las sesiones",
    );
    expect(estimatedTotal()).toHaveTextContent("USD 30.00");

    await userEvent.selectOptions(screen.getByLabelText(/Moneda/), "Euros (€)");

    expect(estimatedTotal()).toHaveTextContent("EUR 60.00");
  });

  it("clears the sessions picked one by one in another currency", async () => {
    renderView({}, EURO_FORM);
    await userEvent.click(
      await screen.findByRole("button", { name: /Extranjero/ }),
    );
    await userEvent.selectOptions(
      screen.getByLabelText(/Sesiones/),
      "Por sesión",
    );
    await userEvent.click(
      screen.getByRole("checkbox", { name: /Sesión de apertura/ }),
    );
    expect(estimatedTotal()).toHaveTextContent("USD 30.00");

    await userEvent.selectOptions(screen.getByLabelText(/Moneda/), "Euros (€)");

    expect(estimatedTotal()).toHaveTextContent("EUR 0.00");
    expect(
      screen.getByRole("checkbox", { name: /Sesión de apertura/ }),
    ).not.toBeChecked();
  });

  it("reviews and submits the registration, then opens the cart", async () => {
    renderView({
      "POST public/registration": () =>
        Promise.resolve({ token: "tok", cart: TEST_CART }),
    });
    await pickLocal();
    await fillPerson();
    await fillSelection();
    await userEvent.type(screen.getByLabelText(/Donación/), "20");
    await review();

    expect(
      await screen.findByRole("heading", { name: "Revisa tu inscripción" }),
    ).toBeInTheDocument();
    expect(screen.getByText("Ana María Quispe")).toBeInTheDocument();
    expect(screen.getByText("DNI 12345678")).toBeInTheDocument();
    expect(screen.getByText("+51 987654321")).toBeInTheDocument();
    expect(
      screen.queryByRole("link", { name: "Volver" }),
    ).not.toBeInTheDocument();

    await userEvent.click(
      screen.getByRole("checkbox", { name: /política de privacidad/ }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Confirmar y continuar" }),
    );

    expect(await screen.findByText("Página del carrito")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("public/registration", Method.POST, {
      body: {
        idTypeId: "dni",
        documentNumber: "12345678",
        firstName: "Ana María",
        lastName: "Quispe",
        countryCode: "+51",
        phoneNumber: "987654321",
        email: "ana@example.com",
        arrivalDate: null,
        departureDate: null,
        insuranceProvider: null,
        insurancePolicyNumber: null,
        emergencyContactName: null,
        emergencyContactPhone: null,
        emergencyContactCountryCode: null,
        emergencyContactEmail: null,
        formId: TEST_FORM.id,
        audience: "LOCAL",
        currencyCode: "PEN",
        sessionIds: ["s1", "s2"],
        mealIds: [],
        dietaryPreference: "",
        donationCents: 2000,
      },
    });
  });

  it("requires the privacy policy before submitting", async () => {
    renderView();
    await pickLocal();
    await fillPerson();
    await fillSelection();
    await review();

    await userEvent.click(
      await screen.findByRole("button", { name: "Confirmar y continuar" }),
    );

    expect(
      await screen.findByText("Debes aceptar la política de privacidad"),
    ).toBeInTheDocument();
    expect(request).not.toHaveBeenCalledWith(
      "public/registration",
      Method.POST,
      { body: expect.anything() },
    );
  });

  it("moves the focus to the page when the review opens and closes", async () => {
    renderView();
    await pickLocal();
    await fillPerson();
    await fillSelection();

    await review();
    await screen.findByText("Revisa tu inscripción");
    expect(screen.getByRole("main")).toHaveFocus();

    await userEvent.click(screen.getByRole("button", { name: "Editar" }));
    expect(screen.getByRole("main")).toHaveFocus();
  });

  it("goes back to the fields with their values", async () => {
    renderView();
    await pickLocal();
    await fillPerson();
    await fillSelection();
    await review();

    await userEvent.click(
      await screen.findByRole("button", { name: "Editar" }),
    );

    expect(screen.getByLabelText(/Nombres/)).toHaveValue("Ana María");
    expect(screen.getByLabelText(/Sesiones/)).toHaveValue("ALL");
  });

  it("explains a duplicate registration", async () => {
    renderView({
      "POST public/registration": () =>
        Promise.reject(new ApiError("CONFLICT")),
    });
    await pickLocal();
    await fillPerson();
    await fillSelection();
    await review();
    await userEvent.click(
      await screen.findByRole("checkbox", { name: /política de privacidad/ }),
    );

    await userEvent.click(
      screen.getByRole("button", { name: "Confirmar y continuar" }),
    );

    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Ya existe una inscripción con este documento.",
    );
    await waitFor(() =>
      expect(
        screen.getByRole("button", { name: "Confirmar y continuar" }),
      ).toBeEnabled(),
    );
  });

  it("registers without reactivity diagnostics", async () => {
    const { artifact } = await captureArtifact(
      async () => {
        renderView({
          "POST public/registration": () =>
            Promise.resolve({ token: "tok", cart: TEST_CART }),
        });
        await pickLocal();
        await review();
        await fillPerson();
        await fillSelection();
        await review();
        await userEvent.click(
          await screen.findByRole("checkbox", {
            name: /política de privacidad/,
          }),
        );
        await userEvent.click(
          screen.getByRole("button", { name: "Confirmar y continuar" }),
        );
        await screen.findByText("Página del carrito");
      },
      { scenario: "public-registration" },
    );

    expect(artifact).toHaveNoDiagnostics();
  });

  it("picks days without reactivity diagnostics", async () => {
    vi.stubEnv("TZ", "America/Lima");
    const { artifact } = await captureArtifact(
      async () => {
        renderView();
        await pickLocal();
        await userEvent.selectOptions(
          screen.getByLabelText(/Sesiones/),
          "Por días",
        );
        const first = screen.getByRole("checkbox", { name: /10 de jul/ });
        await userEvent.click(first);
        await userEvent.click(
          screen.getByRole("checkbox", { name: /11 de jul/ }),
        );
        await userEvent.click(first);
      },
      { scenario: "public-days" },
    );

    expect(artifact).toHaveNoDiagnostics();
  });

  it("keeps the discount hints while the sessions change", async () => {
    const twoDiscounts: PublicForm = {
      ...TEST_FORM,
      discounts: [
        {
          id: "d1",
          discountType: "ALL_SESSIONS",
          name: "Todas las sesiones",
          hintText: "",
          prices: [{ currencyCode: "PEN", amountCents: 3000 }],
        },
        {
          id: "d2",
          discountType: "EARLY_BIRD",
          name: "Preventa",
          hintText: "",
          cutoffDate: "2099-12-31T05:00:00Z",
          prices: [{ currencyCode: "PEN", amountCents: 1000 }],
        },
      ],
    };
    const { artifact } = await captureArtifact(
      async () => {
        renderView({}, twoDiscounts);
        await pickLocal();
        await userEvent.selectOptions(
          screen.getByLabelText(/Sesiones/),
          "Por sesión",
        );
        await userEvent.click(
          screen.getByRole("checkbox", { name: /Sesión de apertura/ }),
        );
      },
      { scenario: "public-discount-hints" },
    );

    expect(screen.getAllByText(/^Elige todas las sesiones/)).toHaveLength(2);
    expect(artifact).toHaveNoDiagnostics();
  });
});
