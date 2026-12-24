import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { flush } from "solid-js";
import { describe, expect, it } from "vitest";
import { IconEdit } from "./Edit";

function renderButton() {
  render(() => (
    <button type="button" aria-label="Editar DNI">
      <IconEdit title="Editar" />
    </button>
  ));
  return screen.getByRole("button", { name: "Editar DNI" });
}

describe("Icon", () => {
  it.each([
    {
      name: "the icon is hovered",
      input: () => userEvent.hover(screen.getByRole("img", { name: "Editar" })),
    },
    {
      name: "its button has focus",
      input: async () => screen.getByRole("button").focus(),
    },
  ])("shows its title as a tooltip while $name", async ({ input }) => {
    renderButton();

    await input();

    expect(await screen.findByRole("tooltip")).toHaveTextContent("Editar");
  });

  it("hides the tooltip on blur and with Escape", async () => {
    const button = renderButton();

    button.focus();
    expect(await screen.findByRole("tooltip")).toBeInTheDocument();
    await userEvent.keyboard("{Escape}");
    expect(screen.queryByRole("tooltip")).not.toBeInTheDocument();

    button.blur();
    button.focus();
    expect(await screen.findByRole("tooltip")).toBeInTheDocument();
    button.blur();
    flush();
    expect(screen.queryByRole("tooltip")).not.toBeInTheDocument();
  });
});
