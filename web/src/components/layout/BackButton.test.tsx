import { render, screen } from "@solidjs/testing-library";
import { describe, expect, it } from "vitest";
import { BackButton } from "./BackButton";

describe("BackButton", () => {
  it.each([
    { name: "with text", iconOnly: false },
    { name: "icon only", iconOnly: true },
  ])("names the link once: $name", ({ iconOnly }) => {
    render(() => <BackButton href="/forms" iconOnly={iconOnly} />);

    expect(screen.getByRole("link", { name: "Volver" })).toHaveAttribute(
      "href",
      "/forms",
    );
  });
});
