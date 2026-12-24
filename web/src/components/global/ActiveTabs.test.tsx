import { createRouter, memoryHistory } from "@solidjs/router";
import { render, screen } from "@solidjs/testing-library";
import { describe, expect, it } from "vitest";
import { ActiveTabs } from "./ActiveTabs";

function renderTabs(url: string) {
  const Router = createRouter({
    routes: [
      {
        path: "/admin",
        component: () => <ActiveTabs param="active" label="Monedas" />,
      },
    ],
    history: memoryHistory(url),
  });
  render(() => <Router />);
}

describe("ActiveTabs", () => {
  it.each([
    { name: "no param", url: "/admin", want: "Habilitados" },
    { name: "enabled", url: "/admin?active=true", want: "Habilitados" },
    { name: "disabled", url: "/admin?active=false", want: "Deshabilitados" },
  ])(
    "marks the shown tab as the current page: $name",
    async ({ url, want }) => {
      renderTabs(url);

      const current = await screen.findByRole("link", { current: "page" });
      expect(current).toHaveTextContent(want);
    },
  );

  it("names the tab set after its section", async () => {
    renderTabs("/admin");

    expect(
      await screen.findByRole("navigation", { name: "Monedas" }),
    ).toHaveTextContent("HabilitadosDeshabilitados");
  });
});
