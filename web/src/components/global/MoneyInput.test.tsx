import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { MoneyInput } from "./MoneyInput";

describe("MoneyInput", () => {
  it.each([
    { name: "letters", input: "12abc", want: "12" },
    { name: "comma", input: "3,5", want: "3.5" },
    { name: "extra decimals", input: "1.999", want: "1.99" },
  ])(
    "drops what can't be money as it is typed: $name",
    async ({ input, want }) => {
      const onInput = vi.fn();
      render(() => (
        <MoneyInput name="price" label="Precio" onInput={onInput} />
      ));
      const field = screen.getByRole("textbox", { name: "Precio" });

      await userEvent.type(field, input);

      expect(field).toHaveValue(want);
      expect(field).toHaveAttribute("inputmode", "decimal");
      expect(onInput).toHaveBeenCalled();
    },
  );
});
