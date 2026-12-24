import { render, screen } from "@solidjs/testing-library";
import { describe, expect, it } from "vitest";
import { TextArea } from "./TextArea";

describe("TextArea", () => {
  it("renders the label, value and error once submitted", () => {
    render(() => (
      <TextArea
        name="notes"
        label="Notas"
        value="Hola"
        error="Máximo 5 caracteres"
        submitted
      />
    ));

    const area = screen.getByRole("textbox", { name: "Notas" });
    expect(area).toHaveValue("Hola");
    expect(area).toHaveAccessibleErrorMessage("Máximo 5 caracteres");
  });
});
