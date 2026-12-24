import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Toast } from "~/components/layout";
import { NotificationProvider } from "~/stores";
import { ApiError, Method, request } from "~/utils/api";
import { LoginForm } from "./LoginForm";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

function renderLogin() {
  const onSuccess = vi.fn();
  render(() => (
    <NotificationProvider>
      <Toast />
      <LoginForm onSuccess={onSuccess} />
    </NotificationProvider>
  ));
  return onSuccess;
}

async function submit(email: string, password: string) {
  if (email) await userEvent.type(screen.getByLabelText(/Correo/), email);
  if (password)
    await userEvent.type(screen.getByLabelText(/Contraseña/), password);
  await userEvent.click(screen.getByRole("button", { name: "Iniciar sesión" }));
}

describe("LoginForm", () => {
  it.each([
    { name: "email", label: /Correo/, want: "username" },
    { name: "password", label: /Contraseña/, want: "current-password" },
  ])("lets the browser autofill the $name", ({ label, want }) => {
    renderLogin();

    expect(screen.getByLabelText(label)).toHaveAttribute("autocomplete", want);
  });

  it("shows the error of an edited field, not of an untouched one, before submitting", async () => {
    renderLogin();

    await userEvent.type(screen.getByLabelText(/Correo/), "ana");
    await userEvent.tab();

    expect(screen.getByLabelText(/Correo/)).toHaveAccessibleErrorMessage(
      "Correo inválido",
    );
    expect(screen.getByLabelText(/Contraseña/)).toHaveAttribute(
      "aria-invalid",
      "false",
    );
  });

  it.each([
    {
      name: "empty fields",
      input: { email: "", password: "" },
      want: {
        email: "Este campo es requerido",
        password: "Este campo es requerido",
      },
    },
    {
      name: "invalid email",
      input: { email: "ana", password: "secreta" },
      want: { email: "Correo inválido", password: undefined },
    },
  ])("validates in Spanish: $name", async ({ input, want }) => {
    renderLogin();

    await submit(input.email, input.password);

    const email = screen.getByLabelText(/Correo/);
    const password = screen.getByLabelText(/Contraseña/);
    expect(email).toHaveAccessibleErrorMessage(want.email);
    if (want.password)
      expect(password).toHaveAccessibleErrorMessage(want.password);
    else expect(password).toHaveAttribute("aria-invalid", "false");
    expect(request).not.toHaveBeenCalled();
  });

  it("focuses the first invalid field after a failed submit", async () => {
    renderLogin();

    await submit("", "secreta");

    expect(screen.getByLabelText(/Correo/)).toHaveFocus();
  });

  it("logs in with the trimmed, lowercased email", async () => {
    vi.mocked(request).mockResolvedValue(null);
    const onSuccess = renderLogin();

    await submit(" Ana@Example.com ", "secreta");

    await vi.waitFor(() => expect(onSuccess).toHaveBeenCalledOnce());
    expect(request).toHaveBeenCalledWith("auth/login", Method.POST, {
      body: {
        email: "ana@example.com",
        password: "secreta",
      },
    });
  });

  it("keeps the focus in the form while logging in", async () => {
    vi.mocked(request).mockReturnValue(new Promise(() => undefined));
    renderLogin();
    await userEvent.type(screen.getByLabelText(/Correo/), "ana@example.com");

    await userEvent.type(screen.getByLabelText(/Contraseña/), "secreta{Enter}");

    await vi.waitFor(() => expect(request).toHaveBeenCalled());
    expect(screen.getByLabelText(/Contraseña/)).toHaveFocus();
    expect(screen.getByLabelText(/Contraseña/)).toBeEnabled();
  });

  it("shows the API error and stays on the form", async () => {
    vi.mocked(request).mockRejectedValue(new ApiError("INVALID_LOGIN"));
    const onSuccess = renderLogin();

    await submit("ana@example.com", "mala");

    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Correo o contraseña inválidos",
    );
    expect(onSuccess).not.toHaveBeenCalled();
    expect(
      screen.getByRole("button", { name: "Iniciar sesión" }),
    ).toBeEnabled();
  });
});
