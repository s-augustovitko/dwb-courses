import { createForm, Field, Form } from "@formisch/solid/v2";
import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { createSignal, flush } from "solid-js";
import * as v from "valibot";
import { describe, expect, it, vi } from "vitest";
import { captureArtifact } from "~/test/diagnostics";
import { MultiSelect } from "./MultiSelect";

const OPTIONS = [
  { value: "a", label: "Almuerzo" },
  { value: "c", label: "Cena" },
];

describe("MultiSelect", () => {
  it("binds the checked options as an array", async () => {
    const onSubmit = vi.fn();
    render(() => {
      const form = createForm({
        schema: v.object({ meals: v.array(v.string()) }),
        initialInput: { meals: ["a"] },
      });
      return (
        <Form of={form} onSubmit={onSubmit}>
          <Field of={form} path={["meals"]}>
            {(field) => (
              <MultiSelect
                {...field.props}
                value={field.input}
                error={field.errors?.[0]}
                submitted={form.isSubmitted}
                options={OPTIONS}
                label="Comidas"
              />
            )}
          </Field>
          <button type="submit">Enviar</button>
        </Form>
      );
    });
    expect(screen.getByRole("checkbox", { name: "Almuerzo" })).toBeChecked();

    await userEvent.click(screen.getByRole("checkbox", { name: "Cena" }));
    await userEvent.click(screen.getByRole("checkbox", { name: "Almuerzo" }));
    await userEvent.click(screen.getByRole("button", { name: "Enviar" }));

    expect(onSubmit).toHaveBeenCalledWith({ meals: ["c"] }, expect.anything());
  });

  it("keeps its rows when the options are rebuilt with the same values", async () => {
    const [options, setOptions] = createSignal(OPTIONS);
    const { artifact } = await captureArtifact(
      () => {
        render(() => (
          <MultiSelect
            name="meals"
            label="Comidas"
            options={options()}
            value={["a", "c"]}
          />
        ));
        setOptions(structuredClone(OPTIONS));
        flush();
      },
      { scenario: "multiselect-rebuilt-options" },
    );

    expect(artifact).toHaveNoDiagnostics();
  });

  it("shows the placeholder when nothing is selected", () => {
    render(() => (
      <MultiSelect name="meals" label="Comidas" options={OPTIONS} value={[]} />
    ));

    expect(screen.getByText("Seleccionar")).toBeInTheDocument();
  });

  it.each([
    { name: "no limit", value: ["a"], max: undefined, want: [false, false] },
    { name: "under the limit", value: [], max: 1, want: [false, false] },
    {
      name: "at the limit, only the chosen stay enabled",
      value: ["a"],
      max: 1,
      want: [false, true],
    },
  ])("$name", ({ value, max, want }) => {
    render(() => (
      <MultiSelect
        name="meals"
        label="Comidas"
        options={OPTIONS}
        value={value}
        max={max}
      />
    ));

    const disabled = OPTIONS.map((option) =>
      screen
        .getByRole("checkbox", { name: option.label })
        .hasAttribute("disabled"),
    );
    expect(disabled).toEqual(want);
  });

  it("closes with Escape and returns focus to its button", async () => {
    render(() => (
      <MultiSelect name="meals" label="Comidas" options={OPTIONS} value={[]} />
    ));
    const trigger = screen.getByRole("button", { name: /^Comidas/ });

    await userEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    await userEvent.tab();
    expect(screen.getByRole("checkbox", { name: "Almuerzo" })).toHaveFocus();
    await userEvent.keyboard("{Escape}");

    expect(trigger).toHaveAttribute("aria-expanded", "false");
    expect(trigger).toHaveFocus();
  });

  it.each([
    { name: "the selected options", value: ["c"], want: "Comidas Cena" },
    { name: "the placeholder", value: [], want: "Comidas Seleccionar" },
  ])("names its button after the label and $name", ({ value, want }) => {
    render(() => (
      <MultiSelect
        name="meals"
        label="Comidas"
        options={OPTIONS}
        value={value}
      />
    ));

    expect(screen.getByRole("button", { name: want })).toBeInTheDocument();
  });

  it("closes when the focus leaves it", async () => {
    render(() => (
      <>
        <MultiSelect
          name="meals"
          label="Comidas"
          options={OPTIONS}
          value={[]}
        />
        <button type="button">Siguiente</button>
      </>
    ));
    const trigger = screen.getByRole("button", { name: /^Comidas/ });
    await userEvent.click(trigger);

    await userEvent.tab();
    await userEvent.tab();
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    await userEvent.tab();

    expect(screen.getByRole("button", { name: "Siguiente" })).toHaveFocus();
    expect(trigger).toHaveAttribute("aria-expanded", "false");
  });

  it("stays open while options are clicked inside a focusable page", async () => {
    render(() => (
      <main tabindex="-1">
        <MultiSelect
          name="meals"
          label="Comidas"
          options={OPTIONS}
          value={[]}
        />
      </main>
    ));
    const trigger = screen.getByRole("button", { name: /^Comidas/ });
    await userEvent.click(trigger);

    await userEvent.click(screen.getByText("Almuerzo"));

    expect(trigger).toHaveAttribute("aria-expanded", "true");
  });
});
