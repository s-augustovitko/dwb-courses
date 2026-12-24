import { render, screen } from "@solidjs/testing-library";
import { describe, expect, it } from "vitest";
import { captureArtifact } from "~/test/diagnostics";
import PublicHomeView from "./HomeView";

describe("PublicHomeView", () => {
  it("shows the home page without reactivity diagnostics", async () => {
    const { artifact } = await captureArtifact(
      () => {
        render(() => <PublicHomeView />);
      },
      { scenario: "public-home" },
    );

    expect(screen.getByRole("heading", { name: "Inicio" })).toBeInTheDocument();
    expect(
      screen.getByText("Estamos preparando esta página"),
    ).toBeInTheDocument();
    expect(artifact).toHaveNoDiagnostics();
  });
});
