import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { HintIcon } from "./HintIcon";

describe("HintIcon", () => {
  it("is reached with the keyboard and shows its hint", async () => {
    render(() => <HintIcon hint="Válido hasta el 1 de marzo" />);

    await userEvent.tab();

    expect(
      screen.getByRole("button", { name: "Válido hasta el 1 de marzo" }),
    ).toHaveFocus();
    expect(await screen.findByRole("tooltip")).toHaveTextContent(
      "Válido hasta el 1 de marzo",
    );
  });

  it("renders nothing without a hint", () => {
    render(() => <HintIcon />);

    expect(screen.queryByRole("button")).not.toBeInTheDocument();
  });
});
