import { createForm, Field, Form } from "@formisch/solid/v2";
import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import * as v from "valibot";
import { describe, expect, it, vi } from "vitest";
import { Switch } from "./Switch";

describe("Switch", () => {
  it("binds a boolean field", async () => {
    const onSubmit = vi.fn();
    render(() => {
      const form = createForm({
        schema: v.object({ allowLetters: v.boolean() }),
        initialInput: { allowLetters: false },
      });
      return (
        <Form of={form} onSubmit={onSubmit}>
          <Field of={form} path={["allowLetters"]}>
            {(field) => (
              <Switch
                {...field.props}
                checked={field.input}
                error={field.errors?.[0]}
                submitted={form.isSubmitted}
                label="Permite letras"
                hint="Además de números"
              />
            )}
          </Field>
          <button type="submit">Enviar</button>
        </Form>
      );
    });
    const toggle = screen.getByRole("checkbox", { name: "Permite letras" });
    expect(toggle).not.toBeChecked();
    expect(toggle).toHaveAccessibleDescription("Además de números");

    await userEvent.click(toggle);
    await userEvent.click(screen.getByRole("button", { name: "Enviar" }));

    expect(toggle).toBeChecked();
    expect(onSubmit).toHaveBeenCalledWith(
      { allowLetters: true },
      expect.anything(),
    );
  });

  it("renders a JSX label once", () => {
    render(() => (
      <Switch
        name="privacy"
        label={
          <>
            Acepto la <a href="/privacidad">política</a>
          </>
        }
      />
    ));

    expect(screen.getAllByRole("link", { name: "política" })).toHaveLength(1);
  });
});
