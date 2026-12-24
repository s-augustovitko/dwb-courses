import { render, screen } from "@solidjs/testing-library";
import { describe, expect, it } from "vitest";
import { captureArtifact } from "~/test/diagnostics";
import PublicAboutView from "./AboutView";

describe("PublicAboutView", () => {
  it("shows the about page without reactivity diagnostics", async () => {
    const { artifact } = await captureArtifact(
      () => {
        render(() => <PublicAboutView />);
      },
      { scenario: "public-about" },
    );

    expect(
      screen.getByRole("heading", { name: "Sobre nosotros" }),
    ).toBeInTheDocument();
    expect(
      screen.getByText("Estamos preparando esta página"),
    ).toBeInTheDocument();
    expect(artifact).toHaveNoDiagnostics();
  });
});
