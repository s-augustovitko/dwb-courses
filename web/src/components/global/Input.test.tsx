import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { createSignal } from "solid-js";
import { describe, expect, it, vi } from "vitest";
import { Input } from "./Input";

describe("Input", () => {
  it("renders the label, the required mark and the hint", () => {
    render(() => <Input name="label" label="Nombre" hint="Ej. DNI" required />);

    const input = screen.getByRole("textbox", { name: "Nombre *" });
    expect(input).toHaveAttribute("id", "label");
    expect(input).toHaveAccessibleDescription("Ej. DNI");
  });

  it("uses a dotted id for a Formisch name", () => {
    render(() => <Input name='["person","email"]' label="Correo" />);

    expect(screen.getByRole("textbox", { name: "Correo" })).toHaveAttribute(
      "id",
      "person.email",
    );
  });

  it("hides the error until the field is edited or the form submitted", () => {
    render(() => (
      <Input name="label" label="Nombre" error="Este campo es requerido" />
    ));

    expect(screen.getByRole("textbox", { name: "Nombre" })).toHaveAttribute(
      "aria-invalid",
      "false",
    );
    expect(
      screen.queryByText("Este campo es requerido"),
    ).not.toBeInTheDocument();
  });

  it.each([
    { name: "the field is edited", edited: true, submitted: false },
    { name: "the form is submitted", edited: false, submitted: true },
  ])("shows the error once $name", ({ edited, submitted }) => {
    render(() => (
      <Input
        name="label"
        label="Nombre"
        error="Máximo 32"
        edited={edited}
        submitted={submitted}
      />
    ));
    const input = screen.getByRole("textbox", { name: "Nombre" });

    expect(input).toHaveAttribute("aria-invalid", "true");
    expect(input).toHaveAccessibleErrorMessage("Máximo 32");
    // Screen readers without aria-errormessage support read the description.
    expect(input).toHaveAccessibleDescription("Máximo 32");
  });

  it("binds the value and reports input and change", async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    const [value, setValue] = createSignal("DNI");
    render(() => (
      <Input
        name="label"
        label="Nombre"
        value={value()}
        onInput={(event) => setValue(event.currentTarget.value)}
        onChange={onChange}
      />
    ));
    const input = screen.getByRole("textbox", { name: "Nombre" });
    expect(input).toHaveValue("DNI");

    await user.type(input, "e");
    await user.tab();

    expect(input).toHaveValue("DNIe");
    expect(onChange).toHaveBeenCalledOnce();
  });
});
