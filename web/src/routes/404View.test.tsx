import { render, screen } from "@solidjs/testing-library";
import { describe, expect, it } from "vitest";
import { captureArtifact } from "~/test/diagnostics";
import NotFound from "./404View";

describe("NotFound", () => {
  it("says the page does not exist without reactivity diagnostics", async () => {
    const { artifact } = await captureArtifact(
      async () => {
        render(() => <NotFound />);
        await screen.findByRole("heading", { name: "404: No encontrado" });
      },
      { scenario: "not-found" },
    );

    expect(
      screen.getByText("No se encuentra la página que buscas"),
    ).toBeInTheDocument();
    expect(artifact).toHaveNoDiagnostics();
  });
});
