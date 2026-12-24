import { createRouter, memoryHistory } from "@solidjs/router";
import { render, screen, waitFor, within } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { Loading } from "solid-js";
import { describe, expect, it, vi } from "vitest";
import { Toast } from "~/components/layout";
import type { User } from "~/models";
import { NotificationProvider, SessionProvider } from "~/stores";
import { captureArtifact } from "~/test/diagnostics";
import { ApiError, Method, request } from "~/utils/api";
import AdminUsersView from "./UsersView";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

const ME: User = {
  id: "u1",
  name: "Salvador Admin",
  email: "admin@example.com",
  role: "ADMIN",
  createdAt: "2026-01-02T10:00:00Z",
};
const ANA: User = {
  id: "u2",
  name: "Ana Quispe",
  email: "ana@example.com",
  role: "READER",
  createdAt: "2026-03-04T10:00:00Z",
};
const LUIS: User = {
  id: "u3",
  name: "Luis Pérez",
  email: "luis@example.com",
  role: "WRITER",
  createdAt: "2026-05-06T10:00:00Z",
};

type Handler = (
  method: Method,
  body?: Record<string, unknown>,
) => Promise<unknown>;

function renderView(
  handlers: Record<string, Handler> = {},
  permissions = ["READ", "WRITE", "ADMIN"],
) {
  vi.mocked(request).mockImplementation((path, method, { body } = {}) => {
    if (path === "auth/validate") {
      return Promise.resolve({ id: "u1", permissions });
    }
    const handler = handlers[`${method} ${path}`];
    if (handler) return handler(method, body);
    if (path === "user") return Promise.resolve([ME, ANA, LUIS]);
    return Promise.resolve(null);
  });

  const Router = createRouter({
    routes: [{ path: "/admin/users", component: AdminUsersView }],
    history: memoryHistory("/admin/users"),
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

async function openCreateModal() {
  await userEvent.click(
    await screen.findByRole("button", { name: "Crear usuario" }),
  );
  return screen.getByRole("dialog");
}

describe("AdminUsersView", () => {
  it("lists the users with their roles", async () => {
    renderView();

    expect(await screen.findByText("Ana Quispe")).toBeInTheDocument();
    expect(screen.getByText("Lector")).toBeInTheDocument();
    expect(screen.getByText("Editor")).toBeInTheDocument();
    expect(screen.getByText("Administrador")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("user", Method.GET);
  });

  it.each([
    { name: "reader", permissions: ["READ"] },
    { name: "writer", permissions: ["READ", "WRITE"] },
  ])("denies access to a $name", async ({ permissions }) => {
    renderView({}, permissions);

    expect(
      await screen.findByText("No tienes acceso a esta sección"),
    ).toBeInTheDocument();
    expect(request).not.toHaveBeenCalledWith("user", Method.GET);
  });

  it("hides the actions on the logged-in user's own row", async () => {
    renderView();
    await screen.findByText("Ana Quispe");

    expect(
      screen.getByRole("button", { name: "Editar rol de Ana Quispe" }),
    ).toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: "Editar rol de Salvador Admin" }),
    ).not.toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: "Eliminar Salvador Admin" }),
    ).not.toBeInTheDocument();
  });

  it("shows the empty text when there are no users", async () => {
    renderView({ "GET user": () => Promise.resolve([]) });

    expect(await screen.findByText("No hay usuarios")).toBeInTheDocument();
  });

  it.each([
    { name: "by name", input: "luis", want: "Luis Pérez" },
    { name: "by email", input: "ana@", want: "Ana Quispe" },
    { name: "by role label", input: "editor", want: "Luis Pérez" },
  ])("searches $name", async ({ input, want }) => {
    renderView();
    await screen.findByText("Ana Quispe");

    await userEvent.type(screen.getByLabelText("Buscar"), input);

    const rows = screen.getAllByRole("row");
    expect(rows).toHaveLength(2);
    expect(rows[1]).toHaveTextContent(want);
  });

  it("says when a search matches nothing", async () => {
    renderView();
    await screen.findByText("Ana Quispe");

    await userEvent.type(screen.getByLabelText("Buscar"), "zoe");

    expect(
      screen.getByText('No hay resultados para "zoe"'),
    ).toBeInTheDocument();
  });

  it("sorts by a column and back", async () => {
    renderView();
    await screen.findByText("Ana Quispe");
    const names = () =>
      screen
        .getAllByRole("row")
        .slice(1)
        .map((row) => within(row).getAllByRole("cell")[0].textContent);

    await userEvent.click(screen.getByRole("button", { name: /Nombre/ }));
    expect(names()).toEqual(["Ana Quispe", "Luis Pérez", "Salvador Admin"]);

    await userEvent.click(screen.getByRole("button", { name: /Nombre/ }));
    expect(names()).toEqual(["Salvador Admin", "Luis Pérez", "Ana Quispe"]);
  });

  it.each([
    {
      name: "empty fields",
      input: { name: "", email: "" },
      want: "Este campo es requerido",
    },
    {
      name: "invalid email",
      input: { name: "Rosa", email: "rosa" },
      want: "Correo inválido",
    },
  ])("validates the create form in Spanish: $name", async ({ input, want }) => {
    renderView();
    const dialog = await openCreateModal();

    if (input.name) {
      await userEvent.type(
        within(dialog).getByLabelText(/Nombre completo/),
        input.name,
      );
    }
    if (input.email) {
      await userEvent.type(
        within(dialog).getByLabelText(/Correo/),
        input.email,
      );
    }
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Crear" }),
    );

    expect((await within(dialog).findAllByText(want)).length).toBeGreaterThan(
      0,
    );
    expect(request).not.toHaveBeenCalledWith("auth/create-user", Method.POST, {
      body: expect.anything(),
    });
  });

  it("creates a user, keeping the modal open until the API answers", async () => {
    let finish: (value: unknown) => void = () => undefined;
    renderView({
      "POST auth/create-user": () =>
        new Promise((resolve) => {
          finish = resolve;
        }),
    });
    const dialog = await openCreateModal();

    await userEvent.type(
      within(dialog).getByLabelText(/Nombre completo/),
      "Rosa Mamani",
    );
    await userEvent.type(
      within(dialog).getByLabelText(/Correo/),
      " Rosa@Example.com ",
    );
    await userEvent.selectOptions(
      within(dialog).getByLabelText(/Rol/),
      "WRITER",
    );
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Crear" }),
    );

    expect(request).toHaveBeenCalledWith("auth/create-user", Method.POST, {
      body: { name: "Rosa Mamani", email: "rosa@example.com", role: "WRITER" },
    });
    expect(screen.getByRole("dialog")).toBeInTheDocument();

    finish({
      ...ANA,
      id: "u4",
      name: "Rosa Mamani",
      email: "rosa@example.com",
      role: "WRITER",
    });
    expect(
      await screen.findByText(
        "Usuario creado, se envió un correo con sus credenciales",
      ),
    ).toBeInTheDocument();
    await waitFor(() =>
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument(),
    );
  });

  it("keeps the create modal open when the API fails", async () => {
    renderView({
      "POST auth/create-user": () => Promise.reject(new ApiError("DUPLICATE")),
    });
    const dialog = await openCreateModal();

    await userEvent.type(
      within(dialog).getByLabelText(/Nombre completo/),
      "Ana Quispe",
    );
    await userEvent.type(
      within(dialog).getByLabelText(/Correo/),
      "ana@example.com",
    );
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Crear" }),
    );

    expect(
      await screen.findByText("Ya existe un elemento con esos datos"),
    ).toBeInTheDocument();
    expect(screen.getByRole("dialog")).toBeInTheDocument();
  });

  it("reopens the create modal empty after cancelling it", async () => {
    renderView();
    const dialog = await openCreateModal();
    await userEvent.type(
      within(dialog).getByLabelText(/Nombre completo/),
      "Rosa Mamani",
    );
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Cancelar" }),
    );

    const reopened = await openCreateModal();

    expect(within(reopened).getByLabelText(/Nombre completo/)).toHaveValue("");
  });

  it("updates a role starting from the current one", async () => {
    renderView();
    await userEvent.click(
      await screen.findByRole("button", { name: "Editar rol de Ana Quispe" }),
    );
    const dialog = screen.getByRole("dialog");
    expect(dialog).toHaveTextContent("Editar rol de Ana Quispe");
    const role = within(dialog).getByLabelText(/Rol/);
    expect(role).toHaveValue("READER");

    await userEvent.selectOptions(role, "ADMIN");
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Guardar" }),
    );

    expect(await screen.findByText("Rol actualizado")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("user/u2/role", Method.PATCH, {
      body: { role: "ADMIN" },
    });
  });

  it("rolls back a delete refused for the last admin", async () => {
    renderView({
      "DELETE user/u2": () => Promise.reject(new ApiError("LAST_ADMIN")),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Eliminar Ana Quispe" }),
    );
    const dialog = screen.getByRole("dialog");
    expect(dialog).toHaveTextContent(
      "¿Seguro que deseas eliminar a Ana Quispe?",
    );

    await userEvent.click(
      within(dialog).getByRole("button", { name: "Eliminar" }),
    );

    await waitFor(() =>
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument(),
    );
    expect(
      await screen.findByText(
        "No se puede modificar o eliminar al último administrador",
      ),
    ).toBeInTheDocument();
    expect(await screen.findByText("Ana Quispe")).toBeInTheDocument();
  });

  it("deletes a user after confirming", async () => {
    renderView();
    await userEvent.click(
      await screen.findByRole("button", { name: "Eliminar Ana Quispe" }),
    );
    await userEvent.click(
      within(screen.getByRole("dialog")).getByRole("button", {
        name: "Eliminar",
      }),
    );

    expect(await screen.findByText("Usuario eliminado")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("user/u2", Method.DELETE);
  });

  it("loads, creates and edits a role without reactivity diagnostics", async () => {
    const saved = [ME, ANA, LUIS];
    const { artifact } = await captureArtifact(
      async () => {
        renderView({
          "GET user": () => Promise.resolve([...saved]),
          "POST auth/create-user": (_method, body) => {
            saved.push({ ...ANA, ...body, id: "u4" });
            return Promise.resolve(saved[3]);
          },
        });
        const dialog = await openCreateModal();
        await userEvent.type(
          within(dialog).getByLabelText(/Nombre completo/),
          "Rosa Mamani",
        );
        await userEvent.type(
          within(dialog).getByLabelText(/Correo/),
          "rosa@example.com",
        );
        await userEvent.click(
          within(dialog).getByRole("button", { name: "Crear" }),
        );
        await screen.findByText(
          "Usuario creado, se envió un correo con sus credenciales",
        );
        await userEvent.click(
          screen.getByRole("button", { name: "Editar rol de Ana Quispe" }),
        );
      },
      { scenario: "users-create-edit" },
    );

    expect(artifact).toHaveNoDiagnostics();
  });
});
