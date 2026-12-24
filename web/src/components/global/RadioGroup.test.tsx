import { createForm, Field, Form } from "@formisch/solid/v2";
import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import * as v from "valibot";
import { describe, expect, it, vi } from "vitest";
import { RadioGroup } from "./RadioGroup";

describe("RadioGroup", () => {
  it("binds the picked option", async () => {
    const onSubmit = vi.fn();
    render(() => {
      const form = createForm({
        schema: v.object({ audience: v.string() }),
        initialInput: { audience: "adult" },
      });
      return (
        <Form of={form} onSubmit={onSubmit}>
          <Field of={form} path={["audience"]}>
            {(field) => (
              <RadioGroup
                {...field.props}
                value={field.input}
                error={field.errors?.[0]}
                submitted={form.isSubmitted}
                label="Público"
                options={[
                  { value: "adult", label: "Adulto" },
                  { value: "child", label: "Niño" },
                ]}
              />
            )}
          </Field>
          <button type="submit">Enviar</button>
        </Form>
      );
    });
    expect(screen.getByRole("radio", { name: "Adulto" })).toBeChecked();

    await userEvent.click(screen.getByRole("radio", { name: "Niño" }));
    await userEvent.click(screen.getByRole("button", { name: "Enviar" }));

    expect(onSubmit).toHaveBeenCalledWith(
      { audience: "child" },
      expect.anything(),
    );
  });
});
