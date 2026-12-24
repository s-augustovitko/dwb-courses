import { createRouter, memoryHistory } from "@solidjs/router";
import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { Loading } from "solid-js";
import { describe, expect, it, vi } from "vitest";
import { BackButton } from "~/components/layout";
import type { PublicFormSummary } from "~/models";
import PublicLayout from "~/routes/PublicLayout";
import { captureArtifact } from "~/test/diagnostics";
import { request } from "~/utils/api";
import PublicFormsView from "./FormsView";

vi.mock(import("~/utils/api"), async (original) => ({
  ...(await original()),
  request: vi.fn(),
}));

const SUMMER: PublicFormSummary = { id: "f1", title: "Curso de Verano" };
const AUTUMN: PublicFormSummary = { id: "f2", title: "Retiro de Otoño" };

function renderView(forms: PublicFormSummary[]) {
  vi.mocked(request).mockResolvedValue(forms);

  const Router = createRouter({
    routes: [
      {
        path: "/",
        component: PublicLayout,
        children: [
          { path: "/forms", component: PublicFormsView },
          {
            path: "/forms/:id",
            component: () => (
              <>
                <BackButton href="/forms" state={{ stay: true }} />
                <p>Página del formulario</p>
              </>
            ),
          },
        ],
      },
    ],
    history: memoryHistory("/forms"),
  });
  render(() => (
    <Loading fallback={<p>Cargando</p>}>
      <Router />
    </Loading>
  ));
}

describe("PublicFormsView", () => {
  it("lists the open forms", async () => {
    renderView([SUMMER, AUTUMN]);

    expect(
      await screen.findByRole("link", { name: "Curso de Verano" }),
    ).toHaveAttribute("href", "/forms/f1");
    expect(
      screen.getByRole("link", { name: "Retiro de Otoño" }),
    ).toHaveAttribute("href", "/forms/f2");
  });

  it("says when no form is open", async () => {
    renderView([]);

    expect(
      await screen.findByText("No hay formularios disponibles por ahora."),
    ).toBeInTheDocument();
  });

  it("opens the only form right away", async () => {
    renderView([SUMMER]);

    expect(
      await screen.findByText("Página del formulario"),
    ).toBeInTheDocument();
  });

  it("stays on the list when coming back from the only form", async () => {
    const { artifact } = await captureArtifact(
      async () => {
        renderView([SUMMER]);
        await userEvent.click(
          await screen.findByRole("link", { name: /Volver/ }),
        );
        await screen.findByRole("link", { name: "Curso de Verano" });
      },
      { scenario: "public-forms" },
    );

    expect(screen.queryByText("Página del formulario")).not.toBeInTheDocument();
    expect(artifact).toHaveNoDiagnostics();
  });
});
