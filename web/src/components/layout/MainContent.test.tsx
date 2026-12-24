import { createRouter, memoryHistory, useNavigate } from "@solidjs/router";
import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import type { ParentComponent } from "solid-js";
import { describe, expect, it } from "vitest";
import { MainContent, SkipLink } from "./MainContent";

const Shell: ParentComponent = (props) => (
  <>
    <SkipLink />
    <nav aria-label="Navegación principal">
      <a href="/a">Inicio</a>
    </nav>
    <MainContent>{props.children}</MainContent>
  </>
);

const PageA = () => {
  const navigate = useNavigate();
  return (
    <button type="button" onClick={() => navigate("/b")}>
      Ir a B
    </button>
  );
};

function renderApp(path = "/a") {
  const Router = createRouter({
    routes: [
      {
        path: "/",
        component: Shell,
        children: [
          { path: "/", component: () => <h1>Inicio</h1> },
          { path: "/a", component: PageA },
          { path: "/b", component: () => <h1>Página B</h1> },
        ],
      },
    ],
    history: memoryHistory(path),
  });
  render(() => <Router />);
}

describe("MainContent", () => {
  it("skips the navigation to the main content", async () => {
    renderApp();

    await userEvent.tab();
    await userEvent.keyboard("{Enter}");

    expect(screen.getByRole("main")).toHaveFocus();
  });

  it("never marks the skip link as the current page", async () => {
    // jsdom's document is at "/", where the link's "#contenido" resolves.
    renderApp("/");

    const link = await screen.findByRole("link", {
      name: "Saltar al contenido",
    });

    expect(link).not.toHaveAttribute("aria-current");
  });

  it("moves focus to the main content after navigating", async () => {
    renderApp();

    await userEvent.click(
      await screen.findByRole("button", { name: "Ir a B" }),
    );

    expect(
      await screen.findByRole("heading", { name: "Página B" }),
    ).toBeInTheDocument();
    expect(screen.getByRole("main")).toHaveFocus();
  });
});
