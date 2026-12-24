import { createRouter, memoryHistory } from "@solidjs/router";
import { render, screen, waitFor, within } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { Loading } from "solid-js";
import { describe, expect, it, vi } from "vitest";
import { Toast } from "~/components/layout";
import type { IdType } from "~/models";
import { NotificationProvider, SessionProvider } from "~/stores";
import { captureArtifact } from "~/test/diagnostics";
import { ApiError, Method, request } from "~/utils/api";
import AdminIdTypesView from "./IdTypesView";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

const DNI: IdType = {
  id: "dni",
  label: "DNI",
  sortOrder: 1,
  allowLetters: false,
  maxLen: 8,
};
const PASSPORT: IdType = {
  id: "passport",
  label: "Pasaporte",
  sortOrder: 2,
  allowLetters: true,
  maxLen: 12,
};

type Handler = (
  method: Method,
  body?: Record<string, unknown>,
) => Promise<unknown>;

function renderView(
  handlers: Record<string, Handler> = {},
  path = "/admin/id-types",
) {
  vi.mocked(request).mockImplementation((path, method, { body } = {}) => {
    if (path === "auth/validate") {
      return Promise.resolve({
        id: "u1",
        permissions: ["READ", "WRITE", "ADMIN"],
      });
    }
    const handler = handlers[`${method} ${path}`];
    if (handler) return handler(method, body);
    if (path === "id-type") return Promise.resolve([DNI, PASSPORT]);
    return Promise.resolve(null);
  });

  const Router = createRouter({
    routes: [{ path: "/admin/id-types", component: AdminIdTypesView }],
    history: memoryHistory(path),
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
    await screen.findByRole("button", {
      name: "Agregar tipo de identificación",
    }),
  );
  return screen.getByRole("dialog");
}

describe("AdminIdTypesView", () => {
  it("lists the enabled id types", async () => {
    renderView();

    expect(await screen.findByText("DNI")).toBeInTheDocument();
    expect(screen.getByText("Exactamente 8")).toBeInTheDocument();
    expect(screen.getByText("Máximo 12")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("id-type", Method.GET, {
      query: {
        active: "true",
      },
    });
  });

  it("keeps the page on screen while the other tab loads", async () => {
    let finish: (value: unknown) => void = () => undefined;
    renderView({
      "GET id-type": () =>
        vi.mocked(request).mock.calls.at(-1)?.[2]?.query?.active === "false"
          ? new Promise((resolve) => {
              finish = resolve;
            })
          : Promise.resolve([DNI, PASSPORT]),
    });
    await screen.findByText("DNI");
    // Links resolve against the document URL, which the memory history doesn't move.
    window.history.replaceState(null, "", "/admin/id-types");

    await userEvent.click(screen.getByRole("link", { name: "Deshabilitados" }));

    await waitFor(() =>
      expect(request).toHaveBeenCalledWith("id-type", Method.GET, {
        query: {
          active: "false",
        },
      }),
    );
    // The page stays (and keeps its scroll) until the other list lands.
    expect(screen.queryByLabelText("Cargando")).not.toBeInTheDocument();
    expect(screen.getByText("DNI")).toBeInTheDocument();

    finish([PASSPORT]);
    expect(await screen.findByText("Pasaporte")).toBeInTheDocument();
    expect(screen.queryByText("DNI")).not.toBeInTheDocument();
  });

  it.each([
    {
      name: "enabled",
      path: "/admin/id-types",
      want: "No hay tipos de identificación habilitados",
    },
    {
      name: "disabled",
      path: "/admin/id-types?active=false",
      want: "No hay tipos de identificación deshabilitados",
    },
  ])("shows the $name tab's empty text", async ({ path, want }) => {
    renderView({ "GET id-type": () => Promise.resolve([]) }, path);

    expect(await screen.findByText(want)).toBeInTheDocument();
  });

  it.each([
    {
      name: "empty name",
      input: { label: "", maxLen: "8" },
      want: "Este campo es requerido",
    },
    {
      name: "too long",
      input: { label: "RUC", maxLen: "40" },
      want: "Máximo 32",
    },
    {
      name: "missing length",
      input: { label: "RUC", maxLen: "" },
      want: "Debe ser un número",
    },
  ])("validates the create form in Spanish: $name", async ({ input, want }) => {
    renderView();
    const dialog = await openCreateModal();

    const label = within(dialog).getByLabelText(/Nombre/);
    await userEvent.clear(label);
    if (input.label) await userEvent.type(label, input.label);
    const maxLen = within(dialog).getByLabelText(/Longitud exacta/);
    await userEvent.clear(maxLen);
    if (input.maxLen) await userEvent.type(maxLen, input.maxLen);
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Crear" }),
    );

    expect(await within(dialog).findByText(want)).toBeInTheDocument();
    expect(request).not.toHaveBeenCalledWith("id-type", Method.POST, {
      body: expect.anything(),
    });
  });

  it("creates an id type, closing the modal before the request settles", async () => {
    let finish: (value: unknown) => void = () => undefined;
    renderView({
      "POST id-type": () =>
        new Promise((resolve) => {
          finish = resolve;
        }),
    });
    const dialog = await openCreateModal();

    await userEvent.type(within(dialog).getByLabelText(/Nombre/), "RUC");
    const maxLen = within(dialog).getByLabelText(/Longitud exacta/);
    await userEvent.clear(maxLen);
    await userEvent.type(maxLen, "11");
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Crear" }),
    );

    await waitFor(() =>
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument(),
    );
    expect(screen.getByText("RUC")).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("id-type", Method.POST, {
      body: {
        label: "RUC",
        maxLen: 11,
        allowLetters: false,
      },
    });

    finish({ ...DNI, id: "ruc", label: "RUC", maxLen: 11 });
    expect(
      await screen.findByText("Tipo de identificación creado"),
    ).toBeInTheDocument();
  });

  it("shows the API error and rolls back a failed create", async () => {
    renderView({
      "POST id-type": () => Promise.reject(new ApiError("DUPLICATE")),
    });
    const dialog = await openCreateModal();

    await userEvent.type(within(dialog).getByLabelText(/Nombre/), "DNI 2");
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Crear" }),
    );

    expect(
      await screen.findByText("Ya existe un elemento con esos datos"),
    ).toBeInTheDocument();
    await waitFor(() =>
      expect(screen.queryByText("DNI 2")).not.toBeInTheDocument(),
    );
  });

  it("edits an id type with its current values", async () => {
    renderView();
    await userEvent.click(
      await screen.findByRole("button", { name: "Editar DNI" }),
    );
    const dialog = screen.getByRole("dialog");

    expect(within(dialog).getByLabelText(/Nombre/)).toHaveValue("DNI");
    expect(within(dialog).getByLabelText(/Longitud exacta/)).toHaveValue(8);

    await userEvent.click(
      within(dialog).getByRole("button", { name: "Guardar" }),
    );

    expect(
      await screen.findByText("Tipo de identificación actualizado"),
    ).toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("id-type/dni", Method.PUT, {
      body: {
        label: "DNI",
        maxLen: 8,
        allowLetters: false,
      },
    });
  });

  it("disables an id type after confirming", async () => {
    renderView();
    vi.mocked(request).mockClear();
    await userEvent.click(
      await screen.findByRole("button", { name: "Deshabilitar DNI" }),
    );
    const dialog = screen.getByRole("dialog");
    expect(dialog).toHaveTextContent("¿Seguro que deseas deshabilitar DNI?");

    await userEvent.click(
      within(dialog).getByRole("button", { name: "Deshabilitar" }),
    );

    expect(
      await screen.findByText("Tipo de identificación deshabilitado"),
    ).toBeInTheDocument();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(request).toHaveBeenCalledWith("id-type/dni/active", Method.PATCH, {
      body: { active: false },
    });
  });

  it("loads, creates and edits without reactivity diagnostics", async () => {
    // The API keeps what was created, so the optimistic row matches the refreshed list.
    const saved = [DNI, PASSPORT];
    const { artifact } = await captureArtifact(
      async () => {
        renderView({
          "GET id-type": () => Promise.resolve([...saved]),
          "POST id-type": (_method, body) => {
            saved.push({ ...DNI, ...body, id: "ruc", sortOrder: 3 });
            return Promise.resolve(saved[2]);
          },
        });
        const dialog = await openCreateModal();
        await userEvent.type(within(dialog).getByLabelText(/Nombre/), "RUC");
        await userEvent.click(
          within(dialog).getByRole("button", { name: "Crear" }),
        );
        await screen.findByText("Tipo de identificación creado");
        await userEvent.click(
          screen.getByRole("button", { name: "Editar DNI" }),
        );
      },
      { scenario: "idtypes-create-edit" },
    );

    expect(artifact).toHaveNoDiagnostics({
      // The intended create: the optimistic row shows at
      // once, then the refreshed list (a new array, compared by identity) replaces it.
      allow: ["OPTIMISTIC_REVERTED"],
    });
  });
});
