import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { createMemo, Errored, Loading, Show } from "solid-js";
import { describe, expect, it, vi } from "vitest";
import { Toast } from "~/components/layout";
import { captureArtifact } from "~/test/diagnostics";
import { ApiError, Method, request, UNAUTHORIZED_EVENT } from "~/utils/api";
import { NotificationProvider } from "./notification";
import { SessionProvider, useSession } from "./session";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

const Status = () => {
  const session = useSession();
  return (
    <Show when={session.isLoggedIn()} fallback={<p>Sin sesión</p>}>
      <p>
        {session.userId()} escribe: {String(session.canWrite())} admin:{" "}
        {String(session.canAdmin())}
      </p>
      <button type="button" onClick={() => session.logOut(() => undefined)}>
        Salir
      </button>
    </Show>
  );
};

// The real request: Solid can't trace a read back to the page through a mock.
const { request: realRequest } =
  await vi.importActual<typeof import("~/utils/api")>("~/utils/api");

const Forms = () => {
  const forms = createMemo(() => realRequest<string>("form", Method.GET));
  return <p>{forms()}</p>;
};

const FormsPage = () => {
  const session = useSession();
  return (
    <Show when={session.isLoggedIn()} fallback={<p>Sin sesión</p>}>
      <Errored fallback={<p>Error</p>}>
        <Forms />
      </Errored>
    </Show>
  );
};

function renderSession() {
  render(() => (
    <NotificationProvider>
      <SessionProvider>
        <Toast />
        <Loading fallback={<p>Cargando</p>}>
          <Status />
        </Loading>
      </SessionProvider>
    </NotificationProvider>
  ));
}

describe("session", () => {
  it.each([
    { name: "reader", input: ["READ"], want: "u1 escribe: false admin: false" },
    {
      name: "writer",
      input: ["READ", "WRITE"],
      want: "u1 escribe: true admin: false",
    },
    {
      name: "admin",
      input: ["READ", "WRITE", "ADMIN"],
      want: "u1 escribe: true admin: true",
    },
  ])("exposes the permissions of a $name", async ({ input, want }) => {
    vi.mocked(request).mockResolvedValue({ id: "u1", permissions: input });

    renderSession();

    expect(await screen.findByText(want)).toBeInTheDocument();
  });

  it("is logged out when validation answers 401", async () => {
    vi.mocked(request).mockRejectedValue(new ApiError("UNAUTHORIZED"));

    renderSession();

    expect(await screen.findByText("Sin sesión")).toBeInTheDocument();
  });

  it("checks the session again when a request answers 401", async () => {
    let loggedIn = true;
    vi.mocked(request).mockImplementation(() =>
      loggedIn
        ? Promise.resolve({ id: "u1", permissions: ["READ"] })
        : Promise.reject(new ApiError("UNAUTHORIZED")),
    );
    renderSession();
    await screen.findByRole("button", { name: "Salir" });

    loggedIn = false;
    window.dispatchEvent(new Event(UNAUTHORIZED_EVENT));

    expect(await screen.findByText("Sin sesión")).toBeInTheDocument();
  });

  it("checks the session again without diagnostics when a page load answers 401", async () => {
    vi.mocked(request)
      .mockResolvedValueOnce({ id: "u1", permissions: ["READ"] })
      .mockRejectedValue(new ApiError("UNAUTHORIZED"));
    vi.stubGlobal("fetch", () =>
      Promise.resolve(
        Response.json(
          { success: false, message: "UNAUTHORIZED", data: null },
          { status: 401 },
        ),
      ),
    );

    const { artifact } = await captureArtifact(
      async () => {
        render(() => (
          <NotificationProvider>
            <SessionProvider>
              <Loading fallback={<p>Cargando</p>}>
                <FormsPage />
              </Loading>
            </SessionProvider>
          </NotificationProvider>
        ));
        await screen.findByText("Sin sesión");
      },
      { scenario: "session-expires-on-page-load" },
    );

    expect(artifact).toHaveNoDiagnostics();
  });

  it("logs out without checking the session again", async () => {
    vi.mocked(request).mockImplementation((path) =>
      Promise.resolve(
        path === "auth/validate" ? { id: "u1", permissions: ["READ"] } : null,
      ),
    );
    renderSession();

    await userEvent.click(await screen.findByRole("button", { name: "Salir" }));

    expect(await screen.findByText("Sin sesión")).toBeInTheDocument();
    expect(vi.mocked(request).mock.calls).toEqual([
      ["auth/validate", Method.GET],
      ["auth/logout", Method.DELETE],
    ]);
  });

  it("notifies a failed logout and stays logged in", async () => {
    vi.mocked(request).mockImplementation((path) =>
      path === "auth/logout"
        ? Promise.reject(new ApiError("UNEXPECTED"))
        : Promise.resolve({ id: "u1", permissions: ["READ"] }),
    );
    renderSession();

    await userEvent.click(await screen.findByRole("button", { name: "Salir" }));

    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Ocurrió un error inesperado, por favor inténtalo de nuevo más tarde",
    );
    expect(screen.getByRole("button", { name: "Salir" })).toBeInTheDocument();
  });
});
