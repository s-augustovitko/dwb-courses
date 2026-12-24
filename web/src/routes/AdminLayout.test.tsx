import { createRouter, memoryHistory } from "@solidjs/router";
import { render, screen, waitFor } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { createMemo, Loading } from "solid-js";
import { describe, expect, it, vi } from "vitest";
import { NotificationProvider } from "~/stores";
import { captureArtifact } from "~/test/diagnostics";
import { ApiError, Method, request, UNAUTHORIZED_EVENT } from "~/utils/api";
import AdminLayout from "./AdminLayout";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

const Panel = () => {
  const forms = createMemo(() => request<string>("form", Method.GET));
  return <h1>Panel {forms()}</h1>;
};

const Search = () => (
  <label>
    Buscar <input />
  </label>
);

function renderLayout(path: string, loggedIn: boolean) {
  let session = loggedIn;
  vi.mocked(request).mockImplementation((url) => {
    if (url === "auth/login") session = true;
    if (url === "auth/logout") session = false;
    if (url !== "auth/validate") return Promise.resolve(null);
    return session
      ? Promise.resolve({ id: "u1", permissions: ["READ"] })
      : Promise.reject(new ApiError("UNAUTHORIZED"));
  });

  const history = memoryHistory(path);
  const Router = createRouter({
    routes: [
      {
        path: "/admin",
        component: AdminLayout,
        children: [
          { path: "/", component: Panel },
          { path: "/forms", component: Search },
        ],
      },
    ],
    history,
  });
  render(() => (
    <NotificationProvider>
      <Loading fallback={<p>Cargando</p>}>
        <Router />
      </Loading>
    </NotificationProvider>
  ));
  return history;
}

async function logIn() {
  await userEvent.type(
    await screen.findByLabelText(/Correo/),
    "ana@example.com",
  );
  await userEvent.type(screen.getByLabelText(/Contraseña/), "secreta");
  await userEvent.click(screen.getByRole("button", { name: "Iniciar sesión" }));
}

async function logOut() {
  await userEvent.click(
    await screen.findByRole("button", { name: "Cerrar sesión" }),
  );
  await screen.findByRole("button", { name: "Iniciar sesión" });
}

describe("AdminLayout", () => {
  it("leaves the focus at the top of the page on the first load", async () => {
    renderLayout("/admin", true);

    await screen.findByRole("heading", { name: "Panel" });

    expect(document.body).toHaveFocus();
  });

  it("keeps the focus when the session is checked again and still valid", async () => {
    renderLayout("/admin/forms", true);
    const search = await screen.findByLabelText("Buscar");
    await userEvent.click(search);

    vi.mocked(request).mockResolvedValue({
      id: "u1",
      permissions: ["READ", "ADMIN"],
    });
    window.dispatchEvent(new Event(UNAUTHORIZED_EVENT));

    // Only admins get this link: the second check has landed.
    await screen.findByRole("link", { name: "Usuarios" });
    expect(search).toHaveFocus();
  });

  it("moves focus to the main content after logging in", async () => {
    renderLayout("/admin", false);

    await logIn();

    expect(
      await screen.findByRole("heading", { name: "Panel" }),
    ).toBeInTheDocument();
    await waitFor(() => expect(screen.getByRole("main")).toHaveFocus());
  });

  it("logs out to the login page without the previous query", async () => {
    const history = renderLayout("/admin?formIds=f1", true);

    await logOut();

    await waitFor(() => expect(history.get()).toBe("/admin"));
    await waitFor(() => expect(screen.getByRole("main")).toHaveFocus());
  });

  it("logs out from another page without loading the home page", async () => {
    renderLayout("/admin/forms", true);

    await logOut();

    expect(request).not.toHaveBeenCalledWith("form", Method.GET);
  });

  it("logs in again after logging out", async () => {
    renderLayout("/admin", true);

    await logOut();
    await logIn();

    expect(
      await screen.findByRole("heading", { name: "Panel" }),
    ).toBeInTheDocument();
  });

  it("logs in and out without reactivity diagnostics", async () => {
    const { artifact } = await captureArtifact(
      async () => {
        renderLayout("/admin", false);
        await logIn();
        await screen.findByRole("heading", { name: "Panel" });
        await logOut();
      },
      { scenario: "admin-layout" },
    );

    expect(artifact).toHaveNoDiagnostics();
  });
});
