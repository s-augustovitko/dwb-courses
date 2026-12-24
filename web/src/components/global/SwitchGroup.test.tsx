import { createForm, Field, Form } from "@formisch/solid/v2";
import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import * as v from "valibot";
import { describe, expect, it, vi } from "vitest";
import { SwitchGroup } from "./SwitchGroup";

describe("SwitchGroup", () => {
  it("binds the switched on options as an array", async () => {
    const onSubmit = vi.fn();
    render(() => {
      const form = createForm({
        schema: v.object({ sessions: v.array(v.string()) }),
        initialInput: { sessions: [] },
      });
      return (
        <Form of={form} onSubmit={onSubmit}>
          <Field of={form} path={["sessions"]}>
            {(field) => (
              <SwitchGroup
                {...field.props}
                value={field.input}
                error={field.errors?.[0]}
                submitted={form.isSubmitted}
                label="Sesiones"
                options={[
                  { value: "s1", label: "Mañana" },
                  { value: "s2", label: "Tarde" },
                ]}
              />
            )}
          </Field>
          <button type="submit">Enviar</button>
        </Form>
      );
    });

    await userEvent.click(screen.getByRole("checkbox", { name: "Tarde" }));
    await userEvent.click(screen.getByRole("button", { name: "Enviar" }));

    expect(onSubmit).toHaveBeenCalledWith(
      { sessions: ["s2"] },
      expect.anything(),
    );
  });

  it("names each option by its label and describes it with its subtitle", () => {
    render(() => (
      <SwitchGroup
        name="sessions"
        label="Sesiones"
        options={[{ value: "s1", label: "Mañana", subtitle: "9:00 a 12:00" }]}
      />
    ));

    expect(
      screen.getByRole("checkbox", { name: "Mañana" }),
    ).toHaveAccessibleDescription("9:00 a 12:00");
  });
});
