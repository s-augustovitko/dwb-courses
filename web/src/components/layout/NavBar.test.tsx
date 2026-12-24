import { createRouter, memoryHistory } from "@solidjs/router";
import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { Loading } from "solid-js";
import { describe, expect, it, vi } from "vitest";
import { NotificationProvider, SessionProvider } from "~/stores";
import { request } from "~/utils/api";
import { NavBar } from "./NavBar";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

function renderNavBar() {
  vi.mocked(request).mockResolvedValue({ id: "u1", permissions: ["READ"] });
  const Router = createRouter({
    routes: [
      {
        path: "/admin",
        component: () => (
          <NavBar
            basePath="/admin"
            routes={[
              { name: "Inicio", path: "/" },
              {
                name: "Configuración",
                children: [{ name: "Monedas", path: "/currencies" }],
              },
            ]}
          />
        ),
      },
    ],
    history: memoryHistory("/admin"),
  });
  render(() => (
    <NotificationProvider>
      <SessionProvider>
        <Loading fallback={<p>Cargando</p>}>
          <Router />
        </Loading>
      </SessionProvider>
    </NotificationProvider>
  ));
}

describe("NavBar", () => {
  it("names the logout button with text, not only its icon", async () => {
    renderNavBar();

    const logout = await screen.findByRole("button", { name: "Cerrar sesión" });
    // The text shows in the mobile menu, where the items are a list of words.
    expect(logout).toHaveTextContent("Cerrar sesión");
  });

  it("tells whether the dropdown is open and which menu it controls", async () => {
    renderNavBar();
    const toggle = await screen.findByRole("button", { name: "Configuración" });
    const menu = document.getElementById(
      toggle.getAttribute("aria-controls") ?? "",
    );

    expect(toggle).toHaveAttribute("aria-expanded", "false");
    expect(menu).toContainElement(
      screen.getByRole("link", { name: "Monedas" }),
    );

    await userEvent.click(toggle);

    expect(toggle).toHaveAttribute("aria-expanded", "true");

    await userEvent.click(toggle);

    expect(toggle).toHaveAttribute("aria-expanded", "false");
  });
});
