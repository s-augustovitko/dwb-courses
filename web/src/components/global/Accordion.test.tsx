import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { Accordion } from "./Accordion";

describe("Accordion", () => {
  it("names its toggle by the title and reports whether it is expanded", async () => {
    render(() => (
      <Accordion title="Monedas">
        <p>Contenido</p>
      </Accordion>
    ));
    const toggle = screen.getByRole("button", { name: "Monedas" });
    expect(toggle).toHaveAttribute("aria-expanded", "false");

    await userEvent.click(toggle);

    expect(toggle).toHaveAttribute("aria-expanded", "true");
    expect(screen.getByText("Contenido")).toBeVisible();
  });
});
