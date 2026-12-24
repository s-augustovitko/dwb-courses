import { createForm, Field, Form } from "@formisch/solid/v2";
import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import * as v from "valibot";
import { describe, expect, it, vi } from "vitest";
import { Select } from "./Select";

const OPTIONS = [
  { value: "", label: "Elige uno", disabled: true },
  { value: "PEN", label: "Soles" },
  { value: "USD", label: "Dólares" },
];

function renderForm(initial: string, onSubmit = vi.fn()) {
  render(() => {
    const form = createForm({
      schema: v.object({
        currency: v.pipe(v.string(), v.nonEmpty("Elige una moneda")),
      }),
      initialInput: { currency: initial },
    });
    return (
      <Form of={form} onSubmit={onSubmit}>
        <Field of={form} path={["currency"]}>
          {(field) => (
            <Select
              {...field.props}
              value={field.input}
              error={field.errors?.[0]}
              submitted={form.isSubmitted}
              options={OPTIONS}
              label="Moneda"
              required
            />
          )}
        </Field>
        <button type="submit">Enviar</button>
      </Form>
    );
  });
  return onSubmit;
}

describe("Select", () => {
  it("shows the initial value and submits the chosen one", async () => {
    const onSubmit = renderForm("PEN");
    const select = screen.getByRole("combobox", { name: "Moneda *" });
    expect(select).toHaveValue("PEN");

    await userEvent.selectOptions(select, "USD");
    await userEvent.click(screen.getByRole("button", { name: "Enviar" }));

    expect(onSubmit).toHaveBeenCalledWith(
      { currency: "USD" },
      expect.anything(),
    );
  });

  it("shows the validation error after submitting", async () => {
    const onSubmit = renderForm("");

    await userEvent.click(screen.getByRole("button", { name: "Enviar" }));

    expect(
      screen.getByRole("combobox", { name: "Moneda *" }),
    ).toHaveAccessibleErrorMessage("Elige una moneda");
    expect(onSubmit).not.toHaveBeenCalled();
  });
});
